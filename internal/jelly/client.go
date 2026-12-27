// Package jelly talks to a Jellyfin or Emby server. Jellynfo only reads from
// it, with one exception: it can create its own API key when you connect.
package jelly

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	Jellyfin = "jellyfin"
	Emby     = "emby"
)

type Client struct {
	Kind    string
	Base    string // without a trailing slash
	Token   string
	Version string // of Jellynfo, shown in the server's device list
	http    *http.Client
}

func New(kind, base, token string, insecure bool, version string) *Client {
	tr := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 6 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   8 * time.Second,
		ResponseHeaderTimeout: 90 * time.Second,
		MaxIdleConnsPerHost:   6,
		IdleConnTimeout:       90 * time.Second,
	}
	if insecure {
		// Only when the owner ticked "self-signed certificate" for this server.
		tr.TLSClientConfig = &tls.Config{InsecureSkipVerify: true, MinVersion: tls.VersionTLS12}
	}
	return &Client{Kind: kind, Base: strings.TrimRight(base, "/"), Token: token, Version: version, http: &http.Client{
		Transport: tr,
		// The token travels in a header, so it must not follow a redirect to another
		// host, or from an encrypted connection to an open one.
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) > 5 {
				return errors.New("too many redirects")
			}
			from := via[0].URL
			if r.URL.Host != from.Host || (from.Scheme == "https" && r.URL.Scheme != "https") {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}}
}

// CleanURL turns what a person types into an address that can be used.
func CleanURL(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", errors.New("enter the address of your server, for example http://10.0.0.10:8096")
	}
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return "", errors.New("this is not a web address. Use something like http://10.0.0.10:8096")
	}
	u.RawQuery, u.Fragment = "", ""
	p := strings.TrimRight(u.Path, "/")
	for _, end := range []string{"/web/index.html", "/web"} { // people often paste the address of the page
		p = strings.TrimSuffix(p, end)
	}
	u.Path = p
	return strings.TrimRight(u.String(), "/"), nil
}

/* ---------- requests ---------- */

// Error is an answer from the server that is not a success.
type Error struct {
	Status int
	Text   string
}

func (e *Error) Error() string {
	switch e.Status {
	case 401, 403:
		return "the server refused the key"
	case 404:
		return "the server does not know this address"
	case 503:
		return "the server is still starting"
	}
	return fmt.Sprintf("the server answered with status %d", e.Status)
}

// Refused tells whether the server rejected the key or the password.
func Refused(err error) bool {
	var e *Error
	return errors.As(err, &e) && (e.Status == 401 || e.Status == 403)
}

// Plain turns a network error into words for the person at the screen.
func Plain(err error) string {
	var dns *net.DNSError
	var op *net.OpError
	var cert *tls.CertificateVerificationError
	switch {
	case err == nil:
		return ""
	case errors.As(err, &dns):
		return "There is no server called " + dns.Name + ". Check the name, or use its IP address."
	case errors.As(err, &cert):
		return "The certificate of this server is not trusted. If it is self-signed, tick that option."
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &op) && op.Timeout()):
		return "The server did not answer in time. Check the address and the port."
	case errors.As(err, &op):
		return "Nothing answers at this address. From inside a container, use the IP address of the machine instead of localhost."
	}
	s := err.Error()
	return strings.ToUpper(s[:1]) + s[1:] + "."
}

func (c *Client) path(p string) string {
	if c.Kind == Emby && !strings.HasPrefix(p, "/emby") {
		return c.Base + "/emby" + p
	}
	return c.Base + p
}

func (c *Client) request(ctx context.Context, method, p string, q url.Values, body any) (*http.Response, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		rd = bytes.NewReader(b)
	}
	u := c.path(p)
	if len(q) > 0 {
		u += "?" + q.Encode()
	}
	r, err := http.NewRequestWithContext(ctx, method, u, rd)
	if err != nil {
		return nil, err
	}
	auth := fmt.Sprintf(`MediaBrowser Client="Jellynfo", Device="Jellynfo", DeviceId="jellynfo-server", Version="%s"`, c.Version)
	if c.Token != "" {
		auth += fmt.Sprintf(`, Token="%s"`, url.QueryEscape(c.Token))
		if c.Kind == Emby {
			r.Header.Set("X-Emby-Token", c.Token)
		}
	}
	if c.Kind == Emby {
		r.Header.Set("X-Emby-Authorization", auth)
	} else {
		r.Header.Set("Authorization", auth)
	}
	r.Header.Set("Accept", "application/json")
	r.Header.Set("User-Agent", "Jellynfo/"+c.Version)
	if body != nil {
		r.Header.Set("Content-Type", "application/json")
	}
	return c.http.Do(r)
}

const (
	maxBody = 256 << 20
	webPage = "a web page"
)

func (c *Client) call(ctx context.Context, method, p string, q url.Values, body, into any) error {
	res, err := c.request(ctx, method, p, q, body)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode >= 300 {
		b, _ := io.ReadAll(io.LimitReader(res.Body, 400))
		return &Error{res.StatusCode, string(b)}
	}
	if into == nil {
		io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
		return nil
	}
	// While Jellyfin starts it answers every address with a web page.
	if ct := res.Header.Get("Content-Type"); strings.HasPrefix(ct, "text/html") {
		return &Error{503, webPage}
	}
	return json.NewDecoder(io.LimitReader(res.Body, maxBody)).Decode(into)
}

func (c *Client) get(ctx context.Context, p string, q url.Values, into any) error {
	return c.call(ctx, http.MethodGet, p, q, nil, into)
}

/* ---------- what the server says ---------- */

type Info struct {
	ID         string `json:"Id"`
	ServerName string
	Version    string
	Product    string `json:"ProductName"`
}

// Public reads the name and version. It works without a key.
func (c *Client) Public(ctx context.Context) (Info, error) {
	var i Info
	err := c.get(ctx, "/System/Info/Public", nil, &i)
	if e := (*Error)(nil); errors.As(err, &e) && e.Text == webPage {
		err = errors.New("a web page answers at this address, not Jellyfin. It may still be starting, or another program uses this port")
	}
	if err == nil && i.ID == "" {
		err = errors.New("this address answers, but it is not a Jellyfin or Emby server")
	}
	return i, err
}

// Detect finds out which of the two servers answers at an address.
func Detect(ctx context.Context, base string, insecure bool, version string) (*Client, Info, error) {
	c := New(Jellyfin, base, "", insecure, version)
	i, err := c.Public(ctx)
	if err == nil && strings.Contains(strings.ToLower(i.Product), "jellyfin") {
		return c, i, nil
	}
	e := New(Emby, base, "", insecure, version)
	if j, err2 := e.Public(ctx); err2 == nil {
		return e, j, nil
	}
	if err == nil {
		return c, i, nil
	}
	return nil, i, err
}

// Admin reads the parts of the system information that need an administrator's key.
func (c *Client) Admin(ctx context.Context) (Info, error) {
	var i Info
	return i, c.get(ctx, "/System/Info", nil, &i)
}

type User struct {
	ID              string `json:"Id"`
	Name            string
	PrimaryImageTag string
	LastActivity    time.Time `json:"LastActivityDate"`
	Policy          struct {
		IsAdministrator, IsDisabled, IsHidden bool
	}
}

func (c *Client) Users(ctx context.Context) ([]User, error) {
	var u []User
	return u, c.get(ctx, "/Users", nil, &u)
}

type Folder struct {
	Name           string
	CollectionType string
	ItemID         string `json:"ItemId"`
	Locations      []string
	PrimaryImage   string `json:"PrimaryImageItemId"`
}

func (c *Client) Libraries(ctx context.Context) ([]Folder, error) {
	var f []Folder
	return f, c.get(ctx, "/Library/VirtualFolders", nil, &f)
}

type Stream struct {
	Type           string  `json:",omitempty"`
	Codec          string  `json:",omitempty"`
	Language       string  `json:",omitempty"`
	DisplayTitle   string  `json:",omitempty"`
	Title          string  `json:",omitempty"`
	Profile        string  `json:",omitempty"`
	VideoRange     string  `json:",omitempty"`
	VideoRangeType string  `json:",omitempty"`
	ChannelLayout  string  `json:",omitempty"`
	BitRate        int64   `json:",omitempty"`
	Width, Height  int     `json:",omitempty"`
	Channels       int     `json:",omitempty"`
	BitDepth       int     `json:",omitempty"`
	AverageRate    float64 `json:"AverageFrameRate,omitempty"`
	Index          int
	IsDefault      bool `json:",omitempty"`
	IsForced       bool `json:",omitempty"`
	IsExternal     bool `json:",omitempty"`
}

type Source struct {
	ID, Name, Path, Container string
	Size, Bitrate             int64
	MediaStreams              []Stream
}

type Item struct {
	ID                string `json:"Id"`
	Name, SortName    string
	Type              string
	ServerID          string `json:"ServerId"`
	ParentID          string `json:"ParentId"`
	SeriesID          string `json:"SeriesId"`
	SeriesName        string
	SeasonID          string `json:"SeasonId"`
	SeasonName        string
	AlbumID           string `json:"AlbumId"`
	Album             string
	AlbumArtist       string
	Artists           []string
	IndexNumber       *int
	ParentIndexNumber *int
	ProductionYear    *int
	PremiereDate      *time.Time
	DateCreated       *time.Time
	RunTimeTicks      int64
	Overview          string
	Genres            []string
	Tags              []string
	Studios           []struct{ Name string }
	OfficialRating    string
	CommunityRating   *float64
	CriticRating      *float64
	ProviderIDs       map[string]string `json:"ProviderIds"`
	ImageTags         map[string]string
	BackdropImageTags []string
	AlbumPrimaryTag   string `json:"AlbumPrimaryImageTag"`
	SeriesPrimaryTag  string `json:"SeriesPrimaryImageTag"`
	Path              string
	Container         string
	MediaType         string
	LocationType      string
	IsFolder          bool
	MediaSources      []Source
	MediaStreams      []Stream
	UserData          struct {
		Played                bool
		PlayCount             int
		IsFavorite            bool
		LastPlayedDate        *time.Time
		PlaybackPositionTicks int64
	}
}

// Seconds converts the server's unit, a ten-millionth of a second.
func Seconds(ticks int64) int { return int(ticks / 10_000_000) }

type page struct {
	Items            []Item
	TotalRecordCount int
}

// Items reads everything that matches, page by page.
func (c *Client) Items(ctx context.Context, q url.Values, size int, each func([]Item, int) error) error {
	q = clone(q)
	q.Set("limit", strconv.Itoa(size))
	for start := 0; ; {
		q.Set("startIndex", strconv.Itoa(start))
		var p page
		err := c.get(ctx, "/Items", q, &p)
		for try := 0; err != nil && try < 2 && ctx.Err() == nil && !Refused(err); try++ {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(2+3*try) * time.Second):
			}
			err = c.get(ctx, "/Items", q, &p)
		}
		if err != nil {
			return err
		}
		if len(p.Items) == 0 {
			return nil
		}
		if err := each(p.Items, p.TotalRecordCount); err != nil {
			return err
		}
		start += len(p.Items)
		if len(p.Items) < size || (p.TotalRecordCount > 0 && start >= p.TotalRecordCount) {
			return nil
		}
	}
}

func clone(q url.Values) url.Values {
	n := url.Values{}
	for k, v := range q {
		n[k] = append([]string(nil), v...)
	}
	return n
}

type Session struct {
	ID                 string `json:"Id"`
	UserID             string `json:"UserId"`
	UserName           string
	Client             string
	ApplicationVersion string
	DeviceName         string
	DeviceID           string `json:"DeviceId"`
	DeviceType         string
	RemoteEndPoint     string
	LastActivityDate   time.Time
	NowPlayingItem     *Item
	PlayState          struct {
		PositionTicks                         int64
		IsPaused                              bool
		PlayMethod                            string
		AudioStreamIndex, SubtitleStreamIndex *int
	}
	TranscodingInfo *Transcoding
}

type Transcoding struct {
	AudioCodec, VideoCodec, Container string
	IsVideoDirect, IsAudioDirect      bool
	Bitrate                           int64
	Framerate                         float64
	CompletionPercentage              float64
	Width, Height, AudioChannels      int
	HardwareAccelerationType          string
	TranscodeReasons                  Reasons
}

// Reasons comes as a list from Jellyfin and sometimes as one text from Emby.
type Reasons []string

func (r *Reasons) UnmarshalJSON(b []byte) error {
	var l []string
	if json.Unmarshal(b, &l) == nil {
		*r = l
		return nil
	}
	var s string
	if json.Unmarshal(b, &s) == nil && s != "" {
		for _, x := range strings.Split(s, ",") {
			*r = append(*r, strings.TrimSpace(x))
		}
	}
	return nil
}

func (c *Client) Sessions(ctx context.Context) ([]Session, error) {
	var s []Session
	return s, c.get(ctx, "/Sessions", url.Values{"activeWithinSeconds": {"960"}}, &s)
}

/* ---------- connecting and signing in ---------- */

type SignIn struct {
	AccessToken string
	ServerID    string `json:"ServerId"`
	User        User
}

func (c *Client) SignIn(ctx context.Context, name, password string) (SignIn, error) {
	var s SignIn
	err := c.call(ctx, http.MethodPost, "/Users/AuthenticateByName", nil, map[string]string{"Username": name, "Pw": password}, &s)
	if err == nil && s.AccessToken == "" {
		err = &Error{401, ""}
	}
	return s, err
}

type Quick struct {
	Secret, Code  string
	Authenticated bool
}

func (c *Client) QuickStart(ctx context.Context) (Quick, error) {
	var q Quick
	return q, c.call(ctx, http.MethodPost, "/QuickConnect/Initiate", nil, nil, &q)
}

func (c *Client) QuickState(ctx context.Context, secret string) (Quick, error) {
	var q Quick
	return q, c.get(ctx, "/QuickConnect/Connect", url.Values{"secret": {secret}}, &q)
}

func (c *Client) QuickFinish(ctx context.Context, secret string) (SignIn, error) {
	var s SignIn
	return s, c.call(ctx, http.MethodPost, "/Users/AuthenticateWithQuickConnect", nil, map[string]string{"Secret": secret}, &s)
}

// SignOut ends the session that a sign-in started.
func (c *Client) SignOut(ctx context.Context) {
	c.call(ctx, http.MethodPost, "/Sessions/Logout", nil, nil, nil)
}

type apiKeys struct {
	Items []struct {
		AccessToken, AppName string
		DateCreated          time.Time
	}
}

// OwnKey makes an API key called Jellynfo and returns it. The client must hold
// an administrator's session.
func (c *Client) OwnKey(ctx context.Context) (string, error) {
	const app = "Jellynfo"
	read := func() (string, error) {
		var k apiKeys
		if err := c.get(ctx, "/Auth/Keys", nil, &k); err != nil {
			return "", err
		}
		best, at := "", time.Time{}
		for _, x := range k.Items {
			if x.AppName == app && (best == "" || x.DateCreated.After(at)) {
				best, at = x.AccessToken, x.DateCreated
			}
		}
		return best, nil
	}
	if k, err := read(); err != nil || k != "" {
		return k, err
	}
	if err := c.call(ctx, http.MethodPost, "/Auth/Keys", url.Values{"app": {app}}, nil, nil); err != nil {
		return "", err
	}
	k, err := read()
	if err == nil && k == "" {
		err = errors.New("the server made a key but did not show it")
	}
	return k, err
}

/* ---------- pictures, single titles, plugins ---------- */

// Image opens a picture. The caller closes the body.
func (c *Client) Image(ctx context.Context, p string, q url.Values) (*http.Response, error) {
	res, err := c.request(ctx, http.MethodGet, p, q, nil)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != 200 {
		res.Body.Close()
		return nil, &Error{Status: res.StatusCode}
	}
	return res, nil
}

// One reads a single title again, with its files.
func (c *Client) One(ctx context.Context, id, fields string) (Item, error) {
	var p page
	if err := c.get(ctx, "/Items", url.Values{"ids": {id}, "fields": {fields}}, &p); err != nil {
		return Item{}, err
	}
	if len(p.Items) == 0 {
		return Item{}, &Error{Status: 404}
	}
	return p.Items[0], nil
}

// PluginQuery runs a query in the Playback Reporting plugin.
func (c *Client) PluginQuery(ctx context.Context, sql string) (cols []string, rows [][]any, err error) {
	var r struct {
		Columns []string `json:"colums"` // the plugin spells it this way
		Fixed   []string `json:"columns"`
		Results [][]any  `json:"results"`
		Message string   `json:"message"`
	}
	err = c.call(ctx, http.MethodPost, "/user_usage_stats/submit_custom_query", nil, map[string]any{"CustomQueryString": sql, "ReplaceUserId": false}, &r)
	if err != nil {
		return nil, nil, err
	}
	if len(r.Columns) == 0 {
		r.Columns = r.Fixed
	}
	if len(r.Results) == 0 && r.Message != "" {
		return r.Columns, nil, errors.New(r.Message)
	}
	return r.Columns, r.Results, nil
}

// Link is the address of a title in the server's own web app.
func Link(kind, publicURL, remoteServer, remoteItem string) string {
	if publicURL == "" || remoteItem == "" {
		return ""
	}
	q := "id=" + url.QueryEscape(remoteItem) + "&serverId=" + url.QueryEscape(remoteServer)
	if kind == Emby {
		return strings.TrimRight(publicURL, "/") + "/web/index.html#!/item?" + q
	}
	return strings.TrimRight(publicURL, "/") + "/web/#/details?" + q
}
