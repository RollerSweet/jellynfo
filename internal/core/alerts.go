package core

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"regexp"
	"strings"
	"time"

	"jellynfo/internal/config"
	"jellynfo/internal/jelly"
)

// AlertEvents are the moments a webhook can listen to.
var AlertEvents = []map[string]string{
	{"key": "playback.started", "name": "Someone starts watching"},
	{"key": "playback.ended", "name": "Someone stops watching"},
	{"key": "playback.unfinished", "name": "Someone stops before the end"},
	{"key": "playback.transcoding", "name": "A stream has to be transcoded"},
	{"key": "media.added", "name": "A new title arrives"},
	{"key": "summary.week", "name": "Weekly summary"},
	{"key": "summary.month", "name": "Monthly summary"},
	{"key": "server.offline", "name": "The server stops answering"},
	{"key": "server.online", "name": "The server is back"},
	{"key": "sync.completed", "name": "A full sync is done"},
	{"key": "task.failed", "name": "A task fails"},
	{"key": "account.signin", "name": "Someone signs in to Jellynfo from a new address"},
}

// Alert is one message, in words and as data.
type Alert struct {
	Event  string
	Server int
	Title  string
	Text   string
	Link   string
	Image  int64
	Data   map[string]any
}

type alert struct {
	Alert
	at   time.Time
	only int // one webhook, for a test or a report
	file *File
	done chan error
}

// File is something that goes along with a message, such as a report.
type File struct {
	Name, Type string
	Data       []byte
}

// Alert puts a message in the queue. It never blocks the tracker.
func (a *App) Alert(x Alert) {
	select {
	case a.alerts <- alert{Alert: x, at: time.Now()}:
	default:
		slog.Warn("Too many alerts at once, one was dropped", "event", x.Event)
	}
}

// AlertTo sends one message to one webhook and waits for the answer.
func (a *App) AlertTo(ctx context.Context, hook int, x Alert, f *File) error {
	c := make(chan error, 1)
	go a.deliver(ctx, alert{Alert: x, at: time.Now(), only: hook, file: f, done: c})
	select {
	case err := <-c:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (a *App) sendAlerts(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case x := <-a.alerts:
			a.deliver(ctx, x)
		}
	}
}

// HookSecret holds the parts of a webhook that are stored encrypted.
type HookSecret struct {
	URL     string            `json:"url"`
	Token   string            `json:"token,omitempty"`
	Chat    string            `json:"chat,omitempty"`
	Secret  string            `json:"secret,omitempty"`
	Headers map[string]string `json:"headers,omitempty"`
}

type hook struct {
	id       int
	name     string
	kind     string
	template string
	options  map[string]any
	HookSecret
}

const hookPurpose = "webhook"

func (a *App) SealHook(s HookSecret) []byte { return a.Vault.Seal(hookPurpose, mustJSON(s)) }

func (a *App) OpenHook(b []byte) (s HookSecret, err error) {
	t, err := a.Vault.Open(hookPurpose, b)
	if err != nil {
		return s, err
	}
	return s, json.Unmarshal([]byte(t), &s)
}

func (a *App) deliver(ctx context.Context, x alert) {
	q := `SELECT id, name, kind, template, options, secret_enc FROM webhooks WHERE enabled AND $1 = ANY(events) AND (server_id IS NULL OR server_id = $2 OR $2 = 0)`
	args := []any{x.Event, x.Server}
	if x.only != 0 {
		q, args = `SELECT id, name, kind, template, options, secret_enc FROM webhooks WHERE id = $1`, []any{x.only}
	}
	rows, err := a.DB.Query(ctx, q, args...)
	if err != nil {
		if x.done != nil {
			x.done <- err
		}
		return
	}
	var list []hook
	for rows.Next() {
		var h hook
		var opt, enc []byte
		if err = rows.Scan(&h.id, &h.name, &h.kind, &h.template, &opt, &enc); err != nil {
			break
		}
		json.Unmarshal(opt, &h.options)
		if h.HookSecret, err = a.OpenHook(enc); err != nil {
			err = errors.New("the stored address can't be read, because SECRET_KEY has changed. Enter it again")
			a.noteHook(h.id, 0, err)
			continue
		}
		list = append(list, h)
	}
	rows.Close()
	for _, h := range list {
		status := 0
		for try := range 3 {
			if try > 0 {
				select {
				case <-ctx.Done():
					return
				case <-time.After(time.Duration(try*try*4) * time.Second):
				}
			}
			status, err = h.send(ctx, x)
			// Only try again when the other side might recover.
			if err == nil || (status >= 400 && status < 500 && status != 429) || x.only != 0 {
				break
			}
		}
		a.noteHook(h.id, status, err)
		if err != nil {
			slog.Warn("Alert not delivered", "webhook", h.name, "error", err)
		}
	}
	if x.done != nil {
		if err == nil && len(list) == 0 {
			err = errors.New("there is no such webhook")
		}
		x.done <- err
	}
}

func (a *App) noteHook(id, status int, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	msg := ""
	if err != nil {
		msg = err.Error()
	}
	a.DB.Exec(ctx, `UPDATE webhooks SET sent_at = now(), status = $2, error = $3, failures = CASE WHEN $3 = '' THEN 0 ELSE failures + 1 END WHERE id = $1`, id, status, msg)
}

var hookClient = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

var slot = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.]+)\s*\}\}`)

// fill puts values into the {{places}} of a template. In JSON the values are
// escaped, so a title with a quote can't break the message.
func fill(tpl string, x alert, asJSON bool) string {
	v := map[string]any{"event": x.Event, "title": x.Title, "text": x.Text, "link": x.Link, "time": x.at.Format(time.RFC3339)}
	for k, d := range x.Data {
		if _, ok := v[k]; !ok || k == "title" {
			if k == "title" {
				k = "name"
			}
			v[k] = d
		}
	}
	return slot.ReplaceAllStringFunc(tpl, func(m string) string {
		d, ok := v[slot.FindStringSubmatch(m)[1]]
		if !ok || d == nil {
			return ""
		}
		s, isText := d.(string)
		if !isText {
			if p, ok := d.(*int); ok {
				if p == nil {
					return ""
				}
				return fmt.Sprint(*p)
			}
			b, _ := json.Marshal(d)
			return string(b)
		}
		if asJSON {
			b, _ := json.Marshal(s)
			return string(b[1 : len(b)-1])
		}
		return s
	})
}

func (h hook) send(ctx context.Context, x alert) (int, error) {
	text := x.Text
	if h.template != "" && h.kind != "generic" {
		text = fill(h.template, x, false)
	}
	head := map[string]string{}
	target := h.URL
	var body any
	switch h.kind {
	case "discord":
		e := map[string]any{"title": cut(x.Title, 250), "description": cut(text, 3900), "color": 0x1fb8a6, "timestamp": x.at.UTC().Format(time.RFC3339)}
		if x.Link != "" {
			e["url"] = x.Link
		}
		body = map[string]any{"username": "Jellynfo", "embeds": []any{e}, "allowed_mentions": map[string]any{"parse": []string{}}}
	case "slack":
		t := "*" + slackText(x.Title) + "*\n" + slackText(text)
		if x.Link != "" {
			t = "*<" + x.Link + "|" + slackText(x.Title) + ">*\n" + slackText(text)
		}
		body = map[string]any{"text": x.Title, "blocks": []any{map[string]any{"type": "section", "text": map[string]any{"type": "mrkdwn", "text": cut(t, 2900)}}}}
	case "telegram":
		target = strings.TrimRight(first(h.URL, "https://api.telegram.org"), "/") + "/bot" + h.Token + "/sendMessage"
		t := x.Title + "\n" + text
		if x.Link != "" {
			t += "\n" + x.Link
		}
		body = map[string]any{"chat_id": h.Chat, "text": cut(t, 4000), "link_preview_options": map[string]bool{"is_disabled": true}}
		if x.file != nil {
			target = strings.TrimSuffix(target, "sendMessage") + "sendDocument"
		}
	case "ntfy":
		u, err := url.Parse(h.URL)
		if err != nil || strings.Trim(u.Path, "/") == "" {
			return 0, errors.New("the ntfy address needs a topic, for example https://ntfy.sh/my-topic")
		}
		topic := u.Path[strings.LastIndexByte(strings.TrimRight(u.Path, "/"), '/')+1:]
		u.Path = strings.TrimSuffix(strings.TrimRight(u.Path, "/"), topic)
		target = u.String()
		m := map[string]any{"topic": strings.Trim(topic, "/"), "title": x.Title, "message": first(cut(text, 3500), x.Title), "tags": []string{"clapper"}}
		if x.Link != "" {
			m["click"] = x.Link
		}
		if p, ok := h.options["priority"].(float64); ok && p > 0 {
			m["priority"] = int(p)
		}
		body = m
		if h.Token != "" {
			head["Authorization"] = "Bearer " + h.Token
		}
	case "gotify":
		target = strings.TrimSuffix(strings.TrimRight(h.URL, "/"), "/message") + "/message"
		p := 5
		if f, ok := h.options["priority"].(float64); ok && f > 0 {
			p = int(f)
		}
		m := map[string]any{"title": x.Title, "message": first(text, x.Title), "priority": p}
		if x.Link != "" {
			m["extras"] = map[string]any{"client::notification": map[string]any{"click": map[string]string{"url": x.Link}}}
		}
		body = m
		head["X-Gotify-Key"] = h.Token
	case "pushover":
		target = first(h.URL, "https://api.pushover.net/1/messages.json")
		body = map[string]any{"token": h.Token, "user": h.Chat, "title": cut(x.Title, 240), "message": first(cut(text, 1000), x.Title), "url": x.Link}
	default:
		d := x.Data
		if d == nil {
			d = map[string]any{}
		}
		body = map[string]any{"event": x.Event, "time": x.at.UTC().Format(time.RFC3339), "title": x.Title, "text": x.Text, "link": x.Link, "data": d, "app": "Jellynfo", "version": config.Version}
	}

	var raw []byte
	ct := "application/json"
	if h.kind == "generic" && h.template != "" {
		isJSON := strings.HasPrefix(strings.TrimSpace(h.template), "{") || strings.HasPrefix(strings.TrimSpace(h.template), "[")
		raw = []byte(fill(h.template, x, isJSON))
		if !isJSON {
			ct = "text/plain; charset=utf-8"
		} else if !json.Valid(raw) {
			return 0, errors.New("the template does not make valid JSON")
		}
	} else {
		raw, _ = json.Marshal(body)
	}
	method := http.MethodPost
	if x.file != nil {
		var err error
		if raw, ct, method, target, err = h.attach(x, body, target, head); err != nil {
			return 0, err
		}
	}
	r, err := http.NewRequestWithContext(ctx, method, target, bytes.NewReader(raw))
	if err != nil {
		return 0, errors.New("the address is not valid")
	}
	r.Header.Set("Content-Type", ct)
	r.Header.Set("User-Agent", "Jellynfo/"+config.Version)
	for k, v := range head {
		r.Header.Set(k, v)
	}
	for k, v := range h.Headers {
		r.Header.Set(k, v)
	}
	if h.Secret != "" {
		// The receiver can check that the message came from here and is recent.
		ts := fmt.Sprint(x.at.Unix())
		m := hmac.New(sha256.New, []byte(h.Secret))
		m.Write([]byte(ts + "."))
		m.Write(raw)
		r.Header.Set("X-Jellynfo-Timestamp", ts)
		r.Header.Set("X-Jellynfo-Signature", "sha256="+hex.EncodeToString(m.Sum(nil)))
	}
	res, err := hookClient.Do(r)
	if err != nil {
		// The address can hold a token, so it must not end up in a message.
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err
		}
		return 0, errors.New(strings.TrimSuffix(jelly.Plain(err), "."))
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 300))
	if res.StatusCode >= 300 {
		return res.StatusCode, fmt.Errorf("the other side answered with status %d %s", res.StatusCode, strings.TrimSpace(string(b)))
	}
	return res.StatusCode, nil
}

// attach sends a file the way each service expects it.
func (h hook) attach(x alert, body any, target string, head map[string]string) ([]byte, string, string, string, error) {
	f := x.file
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part := func(field string) error {
		m := textproto.MIMEHeader{}
		m.Set("Content-Disposition", fmt.Sprintf(`form-data; name="%s"; filename="%s"`, field, strings.NewReplacer(`"`, "", "\r", "", "\n", "").Replace(f.Name)))
		m.Set("Content-Type", f.Type)
		p, err := w.CreatePart(m)
		if err == nil {
			_, err = p.Write(f.Data)
		}
		return err
	}
	switch h.kind {
	case "discord":
		w.WriteField("payload_json", mustJSON(body))
		if err := part("files[0]"); err != nil {
			return nil, "", "", "", err
		}
	case "telegram":
		w.WriteField("chat_id", h.Chat)
		w.WriteField("caption", cut(x.Title+"\n"+x.Text, 1000))
		if err := part("document"); err != nil {
			return nil, "", "", "", err
		}
	case "ntfy":
		// ntfy takes the file as the body and everything else in headers.
		head["Filename"], head["Title"], head["Message"] = f.Name, encodeHead(x.Title), encodeHead(cut(strings.ReplaceAll(x.Text, "\n", " "), 500))
		return f.Data, f.Type, http.MethodPut, h.URL, nil
	case "generic":
		w.WriteField("message", mustJSON(body))
		if err := part("file"); err != nil {
			return nil, "", "", "", err
		}
	default:
		return nil, "", "", "", errors.New("this service can't receive files. Use Discord, Telegram, ntfy or a plain webhook")
	}
	w.Close()
	return buf.Bytes(), w.FormDataContentType(), http.MethodPost, target, nil
}

func encodeHead(s string) string {
	for _, r := range s {
		if r > 126 || r < 32 {
			return "=?UTF-8?B?" + b64(s) + "?="
		}
	}
	return s
}

func slackText(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(s)
}

func cut(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

// playAlert describes a play in words.
func (a *App) playAlert(event string, s *Server, p *play) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	var person, device, remote string
	a.DB.QueryRow(ctx, `SELECT u.name, coalesce((SELECT coalesce(nullif(own_name, ''), name) FROM devices WHERE id = $2), ''), coalesce((SELECT remote_id FROM items WHERE id = $3), '') FROM people u WHERE u.id = $1`, p.Person, p.Device, p.Item).Scan(&person, &device, &remote)
	what := p.Name
	if p.Kind == "show" || p.Kind == "music" {
		what = p.Top
		if c := EpisodeCode(p.Season, p.Episode); c != "" {
			what += " " + c
		}
		if p.Name != "" && p.Name != p.Top {
			what += ", " + p.Name
		}
	}
	on := ""
	if device != "" {
		on = " on " + device
	}
	x := Alert{Event: event, Server: s.ID, Link: jelly.Link(s.Kind, s.PublicURL, s.RemoteID, remote), Image: p.Title}
	switch event {
	case "playback.started":
		x.Title, x.Text = person+" started "+what, strings.TrimSpace(map[string]string{"direct": "Direct play", "remux": "Direct stream", "transcode": "Transcoding"}[p.Method]+on)
	case "playback.transcoding":
		x.Title, x.Text = what+" is being transcoded", "For "+person+on+". "+strings.Join(p.Reasons, ", ")
	case "playback.ended":
		x.Title, x.Text = person+" stopped "+what, fmt.Sprintf("Watched for %s%s, %d%% in", hours(int(p.watched)/60), on, int(p.pct()))
	case "playback.unfinished":
		x.Title, x.Text = person+" left "+what+" unfinished", fmt.Sprintf("Stopped at %d%% after %s", int(p.pct()), hours(int(p.watched)/60))
	}
	x.Data = map[string]any{"person": person, "title": p.Top, "episode": p.Name, "code": EpisodeCode(p.Season, p.Episode), "kind": p.Kind, "device": device, "method": p.Method, "reasons": p.Reasons,
		"percent": int(p.pct()), "minutes": int(p.watched) / 60, "away": p.Away, "server": s.Name, "started": p.start.UTC().Format(time.RFC3339)}
	a.Alert(x)
}
