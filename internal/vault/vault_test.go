package vault

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestSeal(t *testing.T) {
	a, _ := New(strings.Repeat("a", 32))
	b, _ := New(strings.Repeat("b", 32))
	x := a.Seal("server:1", "token")
	if bytes.Contains(x, []byte("token")) {
		t.Fatal("not encrypted")
	}
	if got, err := a.Open("server:1", x); err != nil || got != "token" {
		t.Fatal(got, err)
	}
	if bytes.Equal(x, a.Seal("server:1", "token")) {
		t.Error("the same value gives the same result twice")
	}
	if _, err := a.Open("server:2", x); err == nil {
		t.Error("opened for another purpose")
	}
	if _, err := b.Open("server:1", x); err == nil {
		t.Error("opened with another key")
	}
	x[len(x)-1] ^= 1
	if _, err := a.Open("server:1", x); err == nil {
		t.Error("opened after a change")
	}
	if _, err := a.Open("server:1", nil); err == nil {
		t.Error("opened nothing")
	}
	if bytes.Equal(a.MAC("session", "v"), a.MAC("key", "v")) || bytes.Equal(a.MAC("session", "v"), b.MAC("session", "v")) {
		t.Error("the keyed hash ignores its purpose or its key")
	}
}

func TestPassword(t *testing.T) {
	h := HashPassword("four plain words here")
	if !CheckPassword(h, "four plain words here") || CheckPassword(h, "four plain words herE") || CheckPassword("", "") || CheckPassword("$argon2id$v=19$m=1,t=1,p=1$$", "") {
		t.Error("wrong answer")
	}
	for _, s := range []string{"short", "password123", "aaaaaaaaaaaa", "abcdefghijkl", "alexalex2024", "1234567890"} {
		if GoodPassword(s, "Alex") == nil {
			t.Errorf("%q was accepted", s)
		}
	}
	for _, s := range []string{"four plain words here", "Tr4vel-light-9", "שלום עולם טוב מאוד"} {
		if err := GoodPassword(s, "Alex"); err != nil {
			t.Errorf("%q was refused: %v", s, err)
		}
	}
}

// The examples of RFC 6238, cut to six digits.
func TestTOTP(t *testing.T) {
	const secret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	for at, code := range map[int64]string{59: "287082", 1111111109: "081804", 1234567890: "005924", 20000000000: "353130"} {
		step, ok := CheckTOTP(secret, code, 0, time.Unix(at, 0))
		if !ok {
			t.Errorf("%s was refused at %d", code, at)
		}
		if _, ok := CheckTOTP(secret, code, step, time.Unix(at, 0)); ok {
			t.Errorf("%s worked twice", code)
		}
		if _, ok := CheckTOTP(secret, code, 0, time.Unix(at+120, 0)); ok {
			t.Errorf("%s still worked two minutes later", code)
		}
	}
	if _, ok := CheckTOTP(secret, "", 0, time.Now()); ok {
		t.Error("an empty code was accepted")
	}
}
