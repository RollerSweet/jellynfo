// Package vault holds every secret operation in one place: encrypting stored
// tokens, hashing passwords, making random tokens and checking one-time codes.
package vault

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"math/big"
	"strings"
	"time"

	"golang.org/x/crypto/argon2"
)

// Vault encrypts with AES-256-GCM. The keys are derived from the master key in
// .env, one per purpose, so no key is ever used for two jobs.
type Vault struct {
	aead cipher.AEAD
	mac  []byte
}

func New(master string) (*Vault, error) {
	derive := func(info string) ([]byte, error) {
		return hkdf.Key(sha256.New, []byte(master), []byte("jellynfo/v1"), info, 32)
	}
	ek, err := derive("encrypt")
	if err != nil {
		return nil, err
	}
	mk, err := derive("authenticate")
	if err != nil {
		return nil, err
	}
	b, err := aes.NewCipher(ek)
	if err != nil {
		return nil, err
	}
	g, err := cipher.NewGCM(b)
	if err != nil {
		return nil, err
	}
	return &Vault{aead: g, mac: mk}, nil
}

// ErrKey means the value was encrypted with another key, or was changed.
var ErrKey = errors.New("this value was encrypted with a different SECRET_KEY")

// Seal encrypts a value. The purpose is bound to it: what was sealed as the key
// of one server, or as the second step of one account, opens nowhere else.
func (v *Vault) Seal(purpose, plain string) []byte {
	nonce := make([]byte, v.aead.NonceSize(), v.aead.NonceSize()+len(plain)+v.aead.Overhead())
	rand.Read(nonce)
	return v.aead.Seal(nonce, nonce, []byte(plain), []byte(purpose))
}

func (v *Vault) Open(purpose string, sealed []byte) (string, error) {
	n := v.aead.NonceSize()
	if len(sealed) < n {
		return "", ErrKey
	}
	b, err := v.aead.Open(nil, sealed[:n], sealed[n:], []byte(purpose))
	if err != nil {
		return "", ErrKey
	}
	return string(b), nil
}

// MAC is a keyed hash. Session tokens and API keys are stored only in this form.
func (v *Vault) MAC(purpose, value string) []byte {
	h := hmac.New(sha256.New, v.mac)
	h.Write([]byte(purpose))
	h.Write([]byte{0})
	h.Write([]byte(value))
	return h.Sum(nil)
}

// Signer signs something that is too large to hold in memory, such as a backup.
func (v *Vault) Signer(purpose string) hash.Hash {
	return hmac.New(sha256.New, v.MAC("signer", purpose))
}

// Token returns n random bytes as text that is safe in cookies and URLs.
func Token(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// readable leaves out the characters people mix up: 0 and O, 1, l and I.
const readable = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKMNPQRSTUVWXYZ23456789"

// Readable returns groups of random characters that are easy to copy by hand.
func Readable(groups, size int) string {
	var b strings.Builder
	for g := range groups {
		if g > 0 {
			b.WriteByte('-')
		}
		for range size {
			i, err := rand.Int(rand.Reader, big.NewInt(int64(len(readable))))
			if err != nil {
				panic(err)
			}
			b.WriteByte(readable[i.Int64()])
		}
	}
	return b.String()
}

/* passwords: Argon2id, the settings recommended by OWASP */

const (
	argonMemory  = 46 * 1024 // KiB
	argonTime    = 2
	argonThreads = 1
	saltLen      = 16
	hashLen      = 32
)

// hashing uses real memory, so only a few run at the same time.
var hashing = make(chan struct{}, 2)

func HashPassword(pw string) string {
	hashing <- struct{}{}
	defer func() { <-hashing }()
	salt := make([]byte, saltLen)
	rand.Read(salt)
	h := argon2.IDKey([]byte(pw), salt, argonTime, argonMemory, argonThreads, hashLen)
	e := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version, argonMemory, argonTime, argonThreads, e.EncodeToString(salt), e.EncodeToString(h))
}

func CheckPassword(stored, pw string) bool {
	var ver int
	var m, t uint32
	var p uint8
	parts := strings.Split(stored, "$")
	if len(parts) != 6 || parts[1] != "argon2id" {
		return false
	}
	if _, err := fmt.Sscanf(parts[2], "v=%d", &ver); err != nil || ver != argon2.Version {
		return false
	}
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &m, &t, &p); err != nil || m > 128<<10 || t > 10 || t < 1 || p > 4 || p < 1 {
		return false
	}
	salt, err1 := base64.RawStdEncoding.DecodeString(parts[4])
	want, err2 := base64.RawStdEncoding.DecodeString(parts[5])
	if err1 != nil || err2 != nil || len(want) == 0 || len(want) > 64 {
		return false
	}
	hashing <- struct{}{}
	defer func() { <-hashing }()
	got := argon2.IDKey([]byte(pw), salt, t, m, p, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

// decoy is checked when a name does not exist, so both cases take the same time.
var decoy = HashPassword(Token(16))

func CheckNobody(pw string) { CheckPassword(decoy, pw) }

/* one-time codes (TOTP, RFC 6238): 6 digits, 30 seconds, SHA-1, as every authenticator app expects */

func NewTOTP() string {
	b := make([]byte, 20)
	rand.Read(b)
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(b)
}

func totpAt(secret string, step int64) (string, error) {
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(secret))
	if err != nil {
		return "", err
	}
	var m [8]byte
	binary.BigEndian.PutUint64(m[:], uint64(step))
	h := hmac.New(sha1.New, key)
	h.Write(m[:])
	s := h.Sum(nil)
	o := s[len(s)-1] & 15
	n := (binary.BigEndian.Uint32(s[o:]) & 0x7fffffff) % 1_000_000
	return fmt.Sprintf("%06d", n), nil
}

// CheckTOTP accepts the current code and one step either side. It returns the
// step that matched; a code from that step or before must not be used again.
func CheckTOTP(secret, code string, last int64, now time.Time) (int64, bool) {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != 6 {
		return 0, false
	}
	cur := now.Unix() / 30
	for _, step := range []int64{cur, cur - 1, cur + 1} {
		if step <= last {
			continue
		}
		want, err := totpAt(secret, step)
		if err == nil && subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

/* what makes a password good enough */

var common = strings.Fields(`password passw0rd password1 password12 password123 password1234 password12345 123456 1234567 12345678 123456789 1234567890 12345678910 0987654321 987654321
	qwerty qwerty123 qwerty1234 qwertyuiop qwertyuiop123 1q2w3e4r5t 1qaz2wsx3edc q1w2e3r4t5 asdfghjkl zxcvbnm123 abc123456 abcd123456 a123456789 iloveyou iloveyou123 letmein letmein123
	welcome welcome123 welcome1234 admin admin123 admin1234 admin12345 administrator changeme changeme123 changethis secret secret123 dragon123 monkey123 football123 baseball123 superman123 batman123
	sunshine123 princess123 trustno1 jellyfin jellyfin1 jellyfin12 jellyfin123 jellynfo jellynfo123 jellystat jellystat123 mediaserver homeserver homelab homelab123 plexserver test123456 testtest123 default123 guest12345 p@ssw0rd p@ssw0rd123 passwort123 motdepasse123 contrasena123`)

// GoodPassword follows the current NIST advice: length matters, not symbols.
func GoodPassword(pw, name string) error {
	n := len([]rune(pw))
	low := strings.ToLower(pw)
	switch {
	case n < 10:
		return errors.New("use at least 10 characters. A few words in a row are fine")
	case n > 500:
		return errors.New("this password is too long")
	}
	for _, c := range common {
		if low == c {
			return errors.New("this password is on every list of common passwords. Choose another one")
		}
	}
	if len(name) > 2 && strings.Trim(strings.ReplaceAll(low, strings.ToLower(name), ""), "0123456789!?.-_") == "" {
		return errors.New("don't use your name as the password")
	}
	kinds, seq := map[rune]bool{}, 0
	r := []rune(low)
	for i, c := range r {
		kinds[c] = true
		if i > 0 && (c == r[i-1]+1 || c == r[i-1]-1 || c == r[i-1]) {
			seq++
		}
	}
	if len(kinds) < 5 || seq > n*2/3 {
		return errors.New("this password is too easy to guess. Mix a few words")
	}
	return nil
}
