package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const sample = "\ufeff# a comment\r\n" + `
PLAIN=value
SPACES =   around it
export EXPORTED=yes
DOUBLE="two words # not a comment"
SINGLE='it"s $HOME \n' # but this is one
COMMENT=value # with a comment
HASH=pa#ss
ONLY=#nothing
EMPTY=
EQUALS=a=b==
TWICE=first
TWICE=second
`

var want = map[string]string{
	"PLAIN": "value", "SPACES": "around it", "EXPORTED": "yes", "DOUBLE": "two words # not a comment", "SINGLE": `it"s $HOME \n`,
	"COMMENT": "value", "HASH": "pa#ss", "ONLY": "", "EMPTY": "", "EQUALS": "a=b==", "TWICE": "second",
}

func TestParseEnv(t *testing.T) {
	got, err := ParseEnv(strings.NewReader(sample))
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("%s = %q, want %q", k, got[k], v)
		}
	}
	for _, s := range []string{"no equals sign", "=value", `A="open`, "two words=1"} {
		if _, err := ParseEnv(strings.NewReader(s)); err == nil {
			t.Errorf("%q was accepted", s)
		}
	}
}

// The database container reads the same file with awk. Both must agree, or the
// app and its database would use different passwords.
func TestDatabaseReadsTheSame(t *testing.T) {
	script, err := os.ReadFile("../../docker/db-entrypoint.sh")
	if err != nil {
		t.Skip(err)
	}
	if _, err := exec.LookPath("awk"); err != nil {
		t.Skip("no awk here")
	}
	_, rules, _ := strings.Cut(string(script), "rules='")
	rules, _, ok := strings.Cut(rules, "'\n")
	if !ok {
		t.Fatal("the rules were not found in db-entrypoint.sh")
	}
	p := filepath.Join(t.TempDir(), "env")
	if err := os.WriteFile(p, []byte(sample), 0o600); err != nil {
		t.Fatal(err)
	}
	for k, v := range want {
		out, err := exec.Command("awk", "-v", "key="+k, rules, p).Output()
		if err != nil {
			t.Fatal(k, err)
		}
		if string(out) != v {
			t.Errorf("%s = %q in the database container, want %q", k, out, v)
		}
	}
}

func load(t *testing.T, env string) (*Config, error) {
	t.Helper()
	d := t.TempDir()
	p := filepath.Join(d, "env")
	if err := os.WriteFile(p, []byte(env), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("JELLYNFO_ENV_FILE", p)
	t.Setenv("JELLYNFO_DATA_DIR", filepath.Join(d, "data"))
	t.Setenv("POSTGRES_PASSWORD_SHARED", filepath.Join(d, "password"))
	return Load(nil)
}

func TestEmptyFileWorks(t *testing.T) {
	c, err := load(t, "")
	if err != nil {
		t.Fatal(err)
	}
	if c.Listen != ":5359" || c.AdminName != "admin" || c.BasePath != "" || len(c.SecretKey) < 32 {
		t.Errorf("wrong defaults: %s %s %q", c.Listen, c.AdminName, c.BasePath)
	}
	i, err := os.Stat(filepath.Join(c.DataDir, "secret.key"))
	if err != nil || i.Mode().Perm() != 0o600 {
		t.Errorf("the key file is missing or readable by others: %v", err)
	}
	again, err := Load(nil)
	if err != nil || again.SecretKey != c.SecretKey {
		t.Error("the key changed on the second start")
	}
}

func TestValues(t *testing.T) {
	c, err := load(t, "SECRET_KEY="+strings.Repeat("k", 32)+"\nPOSTGRES_PASSWORD='p@ss/w:rd?'\nBASE_PATH=stats/\nTRUSTED_PROXIES=10.0.0.1, 172.18.0.0/16")
	if err != nil {
		t.Fatal(err)
	}
	if c.BasePath != "/stats" || len(c.Proxies) != 2 || c.KeySource != ".env" {
		t.Errorf("got %q %v %s", c.BasePath, c.Proxies, c.KeySource)
	}
	if !strings.Contains(c.DBURL, "p%40ss%2Fw%3Ard%3F@db:5432/jellynfo") {
		t.Error("the database password is not escaped")
	}
	for _, s := range []string{"SECRET_KEY=short", "TZ=Mars/Base", "TRUSTED_PROXIES=everyone"} {
		if _, err := load(t, s); err == nil {
			t.Errorf("%q was accepted", s)
		}
	}
}
