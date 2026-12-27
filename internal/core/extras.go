package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"jellynfo/internal/config"
)

func b64(s string) string { return base64.StdEncoding.EncodeToString([]byte(s)) }

// Release is the newest version that is published.
type Release struct {
	Version string `json:"version"`
	URL     string `json:"url"`
	Notes   string `json:"notes"`
	Newer   bool   `json:"newer"`
	At      int64  `json:"at"`
}

// UpdateRepo can be set at build time. While it is empty there is nowhere to
// look, and the app says so.
var UpdateRepo = ""

func (a *App) Latest() *Release { return a.latest.Load() }

func (a *App) checkUpdate(ctx context.Context, r *Run) error {
	if UpdateRepo == "" {
		return errors.New("this copy was built from source, so there is no release page to check")
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+UpdateRepo+"/releases/latest", nil)
	req.Header.Set("User-Agent", "Jellynfo")
	res, err := hookClient.Do(req)
	if err != nil {
		return errors.New("GitHub does not answer")
	}
	defer res.Body.Close()
	var x struct {
		Tag  string `json:"tag_name"`
		URL  string `json:"html_url"`
		Body string `json:"body"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&x) != nil {
		return fmt.Errorf("GitHub answered with status %d", res.StatusCode)
	}
	v := strings.TrimPrefix(x.Tag, "v")
	rel := &Release{Version: v, URL: x.URL, Notes: cut(x.Body, 2000), Newer: newer(v, config.Version), At: time.Now().Unix()}
	a.latest.Store(rel)
	r.Sum("The newest version is %s", v)
	return nil
}

func newer(a, b string) bool {
	x, y := strings.Split(strings.SplitN(a, "-", 2)[0], "."), strings.Split(strings.SplitN(b, "-", 2)[0], ".")
	for i := range max(len(x), len(y)) {
		var m, n int
		if i < len(x) {
			m, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			n, _ = strconv.Atoi(y[i])
		}
		if m != n {
			return m > n
		}
	}
	return false
}

/* ---------- where an address is (MaxMind GeoLite, optional) ---------- */

type Place struct {
	City    string `json:"city,omitempty"`
	Region  string `json:"region,omitempty"`
	Country string `json:"country,omitempty"`
	Network string `json:"network,omitempty"`
	Home    bool   `json:"home,omitempty"`
}

// GeoKeys returns the MaxMind account, from the settings or from .env.
func (a *App) GeoKeys(ctx context.Context) (account, key string) {
	var enc string
	if ok, _ := a.DB.Get(ctx, "geo", &enc); ok {
		if b, err := base64.StdEncoding.DecodeString(enc); err == nil {
			if k, err := a.Vault.Open("geo", b); err == nil {
				return a.DB.Settings().GeoAccount, k
			}
		}
	}
	return a.Cfg.GeoAccount, a.Cfg.GeoKey
}

func (a *App) SaveGeoKey(ctx context.Context, key string) error {
	if key == "" {
		return a.DB.Drop(ctx, "geo")
	}
	return a.DB.Put(ctx, "geo", base64.StdEncoding.EncodeToString(a.Vault.Seal("geo", key)))
}

var ErrNoGeo = errors.New("enter a free MaxMind GeoLite key in Settings to see where addresses are")

// Locate asks MaxMind for the city of an address. Their terms: name MaxMind next to
// the answer, keep nothing older than 30 days, and never point at one household. So
// answers go after 20 days (backups live 7 more) and coordinates are not kept.
func (a *App) Locate(ctx context.Context, ip string) (Place, error) {
	ad, err := netip.ParseAddr(ip)
	if err != nil {
		return Place{}, errors.New("this is not an address")
	}
	if ad.IsPrivate() || ad.IsLoopback() || ad.IsLinkLocalUnicast() {
		return Place{Home: true, Network: "Your own network"}, nil
	}
	var p Place
	var b []byte
	if a.DB.QueryRow(ctx, `SELECT place FROM places WHERE ip = $1 AND at > now() - interval '20 days'`, ip).Scan(&b) == nil && json.Unmarshal(b, &p) == nil {
		return p, nil
	}
	account, key := a.GeoKeys(ctx)
	if account == "" || key == "" {
		return p, ErrNoGeo
	}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://geolite.info/geoip/v2.1/city/"+ad.String(), nil)
	req.SetBasicAuth(account, key)
	res, err := hookClient.Do(req)
	if err != nil {
		return p, errors.New("MaxMind does not answer")
	}
	defer res.Body.Close()
	type names struct{ Names map[string]string }
	var x struct {
		City, Country names
		Subdivisions  []names
		Traits        struct {
			Org string `json:"autonomous_system_organization"`
		}
		Error string
	}
	err = json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&x)
	switch {
	case res.StatusCode == 401 || res.StatusCode == 402 || res.StatusCode == 403:
		return p, errors.New("MaxMind refused the account number or the key")
	case res.StatusCode != 200 || err != nil:
		return p, errors.New("MaxMind does not know this address")
	}
	p = Place{City: x.City.Names["en"], Country: x.Country.Names["en"], Network: x.Traits.Org}
	if len(x.Subdivisions) > 0 {
		p.Region = x.Subdivisions[0].Names["en"]
	}
	a.DB.Exec(ctx, `INSERT INTO places (ip, place) VALUES ($1, $2) ON CONFLICT (ip) DO UPDATE SET place = excluded.place, at = now()`, ip, mustJSON(p))
	return p, nil
}

// SafeCell keeps a spreadsheet from running a title that looks like a formula.
func SafeCell(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		if _, err := strconv.ParseFloat(s, 64); err != nil {
			return "'" + s
		}
	}
	return s
}
