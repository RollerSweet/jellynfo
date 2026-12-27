// Package config reads the settings Jellynfo needs before it can open its
// database. Everything comes from one .env file, which Docker Compose mounts as
// a secret. Every value has a default, so an empty file works too.
package config

import (
	"bufio"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/netip"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Version is set at build time.
var Version = "1.0.1"

// DefaultPort is the port the app listens on inside and outside the container.
const DefaultPort = "5359"

type Config struct {
	Listen    string
	BasePath  string // "" or "/something", never a trailing slash
	DataDir   string
	AdminName string
	TimeZone  string // "" means: ask the first person who signs in
	LogLevel  string
	Proxies   []netip.Prefix
	SecretKey string // master key for everything that is encrypted
	KeySource string // where SecretKey came from, for the log
	DBURL     string
	DBHost    string

	// Optional: connect a server on the first start.
	JellyfinURL       string
	JellyfinPublicURL string
	JellyfinAPIKey    string

	GeoAccount string
	GeoKey     string

	Notes []string // things worth telling the owner in the log
}

// EnvFiles are tried in this order.
var EnvFiles = []string{"/run/secrets/jellynfo.env", "/run/secrets/jellynfo_env", ".env"}

// lookup returns a function that finds a value: first in the environment, then
// in the .env file. An empty value counts as not set.
func lookup() (func(key, def string) string, error) {
	file := map[string]string{}
	files := EnvFiles
	if p := os.Getenv("JELLYNFO_ENV_FILE"); p != "" {
		files = []string{p}
	}
	for _, p := range files {
		f, err := os.Open(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("can't read %s: %w", p, err)
		}
		file, err = ParseEnv(f)
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		break
	}
	return func(key, def string) string {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
		if p := os.Getenv(key + "_FILE"); p != "" {
			if b, err := os.ReadFile(p); err == nil && strings.TrimSpace(string(b)) != "" {
				return strings.TrimSpace(string(b))
			}
		}
		if v := file[key]; v != "" {
			return v
		}
		return def
	}, nil
}

// Port is where the app listens, for the health check.
func Port() string {
	get, err := lookup()
	if err != nil {
		return DefaultPort
	}
	return PortOf(get("JELLYNFO_LISTEN", ":"+DefaultPort))
}

// Load reads the settings. Everything that may need root is read first; then
// ready is called, which gives those rights up, and only after that the data
// folder is used.
func Load(ready func(dataDir string) error) (*Config, error) {
	get, err := lookup()
	if err != nil {
		return nil, err
	}

	c := &Config{
		Listen:            get("JELLYNFO_LISTEN", ":"+DefaultPort),
		DataDir:           get("JELLYNFO_DATA_DIR", "/data"),
		AdminName:         get("ADMIN_USERNAME", "admin"),
		TimeZone:          get("TZ", ""),
		LogLevel:          strings.ToLower(get("LOG_LEVEL", "info")),
		JellyfinURL:       get("JELLYFIN_URL", ""),
		JellyfinPublicURL: get("JELLYFIN_PUBLIC_URL", ""),
		JellyfinAPIKey:    get("JELLYFIN_API_KEY", ""),
		GeoAccount:        get("GEOLITE_ACCOUNT_ID", ""),
		GeoKey:            get("GEOLITE_LICENSE_KEY", ""),
	}
	if c.TimeZone != "" {
		if _, err := time.LoadLocation(c.TimeZone); err != nil {
			return nil, fmt.Errorf("TZ=%q is not a time zone. Use a name such as Europe/Paris", c.TimeZone)
		}
	}
	if b := strings.Trim(path.Clean("/"+get("BASE_PATH", "/")), "/"); b != "" {
		c.BasePath = "/" + b
	}
	for _, s := range strings.FieldsFunc(get("TRUSTED_PROXIES", ""), func(r rune) bool { return r == ',' || r == ' ' }) {
		p, err := ParsePrefix(s)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: %q is not an address or a range such as 172.18.0.0/16", s)
		}
		c.Proxies = append(c.Proxies, p)
	}

	host, user, name := get("POSTGRES_HOST", "db"), get("POSTGRES_USER", "jellynfo"), get("POSTGRES_DB", "jellynfo")
	pass := get("POSTGRES_PASSWORD", "")
	if pass == "" {
		// Not in .env: the database container made one up and left it here.
		b, err := os.ReadFile(get("POSTGRES_PASSWORD_SHARED", "/run/jellynfo-db/password"))
		if err == nil {
			pass = strings.TrimSpace(string(b))
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("can't read the generated database password: %w", err)
		}
	}
	u := url.URL{Scheme: "postgres", User: url.UserPassword(user, pass), Host: host + ":" + get("POSTGRES_PORT", "5432"), Path: "/" + name}
	u.RawQuery = url.Values{"sslmode": {get("POSTGRES_SSLMODE", "disable")}}.Encode()
	c.DBURL, c.DBHost = u.String(), host
	key := get("SECRET_KEY", "")

	if ready != nil {
		if err := ready(c.DataDir); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(c.DataDir, 0o700); err != nil {
		return nil, fmt.Errorf("can't use the data folder: %w", err)
	}
	return c, c.loadKey(key)
}

// loadKey takes the master key from .env, or makes one and keeps it in the data folder.
func (c *Config) loadKey(fromEnv string) error {
	if fromEnv != "" {
		if len(fromEnv) < 32 {
			return errors.New("SECRET_KEY is too short. Use at least 32 characters, for example the output of: openssl rand -base64 48")
		}
		c.SecretKey, c.KeySource = fromEnv, ".env"
		return nil
	}
	p := filepath.Join(c.DataDir, "secret.key")
	b, err := os.ReadFile(p)
	if err == nil && len(strings.TrimSpace(string(b))) >= 32 {
		c.SecretKey, c.KeySource = strings.TrimSpace(string(b)), p
		return nil
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("can't read the encryption key: %w", err)
	}
	raw := make([]byte, 48)
	if _, err := rand.Read(raw); err != nil {
		return err
	}
	c.SecretKey, c.KeySource = base64.RawURLEncoding.EncodeToString(raw), p
	if err := os.WriteFile(p, []byte(c.SecretKey+"\n"), 0o600); err != nil {
		return fmt.Errorf("can't save the encryption key: %w", err)
	}
	c.Notes = append(c.Notes, "SECRET_KEY is not set in .env, so a random one was made and saved in "+p+". Keep it with your backups.")
	return nil
}

// ParseEnv reads KEY=VALUE lines. Quotes only mark where a value starts and
// ends; without quotes, " #" starts a comment. The last line for a key wins.
func ParseEnv(r io.Reader) (map[string]string, error) {
	out := map[string]string{}
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 1<<20)
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(strings.TrimPrefix(sc.Text(), "\ufeff"))
		if line == "" || line[0] == '#' {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(strings.TrimPrefix(k, "export "))
		if !ok || k == "" || strings.ContainsAny(k, " \t\"'") {
			return nil, fmt.Errorf("line %d is not KEY=VALUE", n)
		}
		v = strings.TrimSpace(v)
		if v != "" && (v[0] == '"' || v[0] == '\'') {
			q := v[0]
			end := strings.IndexByte(v[1:], q)
			if end < 0 {
				return nil, fmt.Errorf("line %d: the closing %c is missing", n, q)
			}
			v = v[1 : 1+end]
		} else if v != "" {
			if v[0] == '#' {
				v = ""
			} else if i := strings.Index(v, " #"); i >= 0 {
				v = strings.TrimSpace(v[:i])
			} else if i := strings.Index(v, "\t#"); i >= 0 {
				v = strings.TrimSpace(v[:i])
			}
		}
		out[k] = v
	}
	return out, sc.Err()
}

// ParsePrefix accepts a range or a single address.
func ParsePrefix(s string) (netip.Prefix, error) {
	s = strings.TrimSpace(s)
	if strings.Contains(s, "/") {
		p, err := netip.ParsePrefix(s)
		return p.Masked(), err
	}
	a, err := netip.ParseAddr(s)
	if err != nil {
		return netip.Prefix{}, err
	}
	return netip.PrefixFrom(a, a.BitLen()), nil
}

// PortOf returns the port of a listen address, for the health check.
func PortOf(listen string) string {
	if i := strings.LastIndexByte(listen, ':'); i >= 0 {
		if _, err := strconv.Atoi(listen[i+1:]); err == nil {
			return listen[i+1:]
		}
	}
	return DefaultPort
}
