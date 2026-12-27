package core

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"jellynfo/internal/jelly"
	"jellynfo/internal/store"
)

func TestJellystatFiles(t *testing.T) {
	old := `[{"jf_libraries":[{"Id":"l1"}]},{"jf_playback_activity":[{"Id":"1"},{"Id":"2"}]},{"jf_users":[]}]`
	lines := `{"type":"table","table":"jf_libraries"}
{"type":"row","table":"jf_libraries","data":{"Id":"l1"}}
{"type":"table","table":"jf_playback_activity"}
{"type":"row","table":"jf_playback_activity","data":{"Id":"1"}}
{"type":"row","table":"jf_playback_activity","data":{"Id":"2"}}
`
	for name, s := range map[string]string{"json": old, "jsonl": lines} {
		got := map[string]int{}
		if err := readTables(json.NewDecoder(strings.NewReader(s)), func(tb string, _ json.RawMessage) error { got[tb]++; return nil }); err != nil {
			t.Fatal(name, err)
		}
		if got["jf_libraries"] != 1 || got["jf_playback_activity"] != 2 {
			t.Errorf("%s: %v", name, got)
		}
	}
	for _, s := range []string{"", "hello", `{"a":1}`, `[1,2]`, old[:60], lines[:len(lines)-20]} {
		if readTables(json.NewDecoder(strings.NewReader(s)), func(string, json.RawMessage) error { return nil }) == nil {
			t.Errorf("%q was accepted", s)
		}
	}
}

func TestJellystatPlay(t *testing.T) {
	row := func(s string) oldPlay {
		var j jsRow
		if err := lenient(json.Unmarshal([]byte(s), &j)); err != nil {
			t.Fatal(err)
		}
		return j.play(map[string]string{"song": "track"})
	}
	at := func(s string) time.Time { x, _ := time.Parse(time.RFC3339, s); return x }
	p := row(`{"Id":"1","NowPlayingItemId":"AB-CD","NowPlayingItemName":"Film","PlaybackDuration":"3600","ActivityDateInserted":"2026-01-02T22:00:00.000Z","PlayMethod":"Transcode (v:h264 a:aac)"}`)
	if !p.Started.Equal(at("2026-01-02T21:00:00Z")) || !p.Ended.Equal(at("2026-01-02T22:00:00Z")) || p.Item != "abcd" || p.Type != "movie" || p.Method != "transcode" {
		t.Errorf("%+v", p)
	}
	// rows from the plugin note when a play started
	p = row(`{"Id":"2","NowPlayingItemId":"x","PlaybackDuration":60,"ActivityDateInserted":"2026-01-02T22:00:00Z","imported":true}`)
	if !p.Started.Equal(at("2026-01-02T22:00:00Z")) || !p.Ended.Equal(at("2026-01-02T22:01:00Z")) {
		t.Errorf("%+v", p)
	}
	p = row(`{"Id":"3","NowPlayingItemId":"show","EpisodeId":"ep-1","SeriesName":"Show","NowPlayingItemName":"Pilot","PlaybackDuration":1500,"ActivityDateInserted":"2026-01-02 22:00:00+00"}`)
	if p.Item != "ep1" || p.Top != "show" || p.TopName != "Show" || p.ItemName != "Pilot" || p.Type != "episode" {
		t.Errorf("%+v", p)
	}
	// the API sends some texts as numbers, and now and then something odd
	p = row(`{"Id":"5","NowPlayingItemId":"x","NowPlayingItemName":1917,"ApplicationVersion":1.0,"PlaybackDuration":1500,"MediaStreams":[{"Type":"Video","Codec":"h264","Title":1080,"Height":1080,"Width":1920}]}`)
	if p.ItemName != "1917" || p.Version != "1.0" || !strings.HasPrefix(p.Stream.Video, "1080p") {
		t.Errorf("%+v", p)
	}
	if p = row(`{"Id":"4","NowPlayingItemId":"song","EpisodeId":"1","PlaybackDuration":200}`); p.Type != "track" || p.Item != "song" {
		t.Errorf("%+v", p)
	}
	// a title that is gone: with a picture it was a film, however short the play
	if p = row(`{"Id":"6","NowPlayingItemId":"gone","PlaybackDuration":69,"MediaStreams":[{"Type":"Audio","Codec":"aac"},{"Type":"Video","Codec":"hevc"}]}`); p.Type != "movie" {
		t.Errorf("%+v", p)
	}
	if p = row(`{"Id":"7","NowPlayingItemId":"gone","PlaybackDuration":5400,"MediaStreams":[{"Type":"Audio","Codec":"flac"},{"Type":"Video","Codec":"mjpeg"}]}`); p.Type != "track" {
		t.Errorf("%+v", p)
	}
}

// jellystat answers like version 1.1.12: its list of everything has all plays of
// an episode, but only the newest one of a film.
func jellystat(t *testing.T, size int, rows []map[string]any) *httptest.Server {
	newest := func(l []map[string]any) []map[string]any {
		l = slices.Clone(l)
		slices.SortStableFunc(l, func(a, b map[string]any) int {
			return strings.Compare(b["ActivityDateInserted"].(string), a["ActivityDateInserted"].(string))
		})
		return l
	}
	answer := func(w http.ResponseWriter, r *http.Request, l []map[string]any) {
		page, _ := strconv.Atoi(r.URL.Query().Get("page"))
		from := min(len(l), (page-1)*size)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(map[string]any{"current_page": page, "pages": (len(l) + size - 1) / size, "results": l[from:min(len(l), from+size)]})
	}
	m := http.NewServeMux()
	m.HandleFunc("GET /api/getHistory", func(w http.ResponseWriter, r *http.Request) {
		groups := map[string][]map[string]any{}
		for _, x := range newest(rows) {
			k := fmt.Sprint(x["UserId"], x["NowPlayingItemId"], x["EpisodeId"])
			groups[k] = append(groups[k], x)
		}
		var l []map[string]any
		for _, g := range groups {
			x := maps.Clone(g[0])
			if x["results"] = nil; x["EpisodeId"] != nil {
				x["results"] = g
			}
			l = append(l, x)
		}
		answer(w, r, newest(l))
	})
	m.HandleFunc("POST /api/getUserHistory", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ UserID string }
		json.NewDecoder(r.Body).Decode(&in)
		var l []map[string]any
		for _, x := range rows {
			if x["UserId"] == in.UserID {
				l = append(l, x)
			}
		}
		answer(w, r, newest(l))
	})
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-token") != "right" {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		m.ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func TestReadJellystat(t *testing.T) {
	var rows []map[string]any
	want := map[string]bool{}
	for i := range 60 {
		id := fmt.Sprintf("play-%02d", i)
		x := map[string]any{"Id": id, "UserId": []string{"maya", "theo", "gone"}[i%3], "NowPlayingItemId": "film-" + strconv.Itoa(i%4), "EpisodeId": nil, "PlaybackDuration": 60 * i,
			"ActivityDateInserted": time.Date(2026, 1, 1, i, 0, 0, 0, time.UTC).Format(time.RFC3339)}
		if i%5 == 0 {
			x["NowPlayingItemId"], x["EpisodeId"] = "show", "episode"
		}
		rows, want[id] = append(rows, x), true
	}
	s := jellystat(t, 7, rows)
	got, far := map[string]int{}, 0.0
	err := readJellystat(t.Context(), s.URL+"/", "right", func(p float64) {
		if p < far || p > 1 {
			t.Errorf("progress went from %v to %v", far, p)
		}
		far = p
	}, func(x jsRow) error { got[string(x.ID)]++; return nil })
	if err != nil || far < .99 {
		t.Fatal(err, far)
	}
	for id := range want {
		if got[id] != 1 {
			t.Errorf("%s came %d times", id, got[id])
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d plays, not %d", len(got), len(want))
	}

	none := func(jsRow) error { return nil }
	quiet := func(float64) {}
	if err := readJellystat(t.Context(), s.URL, "wrong", quiet, none); err == nil || !strings.Contains(err.Error(), "refused") {
		t.Error(err)
	}
	if err := readJellystat(t.Context(), jellystat(t, 7, nil).URL, "right", quiet, none); err != nil {
		t.Error("an empty Jellystat:", err)
	}
	old := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"pages":1,"results":[{"UserId":"maya"}]}`)
	}))
	defer old.Close()
	if err := readJellystat(t.Context(), old.URL, "right", quiet, none); err == nil || !strings.Contains(err.Error(), "backup") {
		t.Error("a loss has to be told:", err)
	}
}

func TestSittings(t *testing.T) {
	for _, c := range []struct {
		name       string
		watched    []int
		seen, gone bool
		want       string // F finished, a number how far
	}{
		{"in one go", []int{950}, false, false, "F"},
		{"stopped", []int{400}, false, false, "400"},
		{"in two parts", []int{500, 450}, true, false, "500 F"},
		{"without intro and credits", []int{820}, true, false, "F"},
		{"the server says no", []int{500, 480}, false, false, "500 480"},
		{"seen somewhere else", []int{100, 200}, true, false, "100 200"},
		{"once is enough", []int{950, 750}, true, false, "F 750"},
		{"only the part that ends it", []int{400, 400, 300}, true, false, "400 F 300"},
		{"gone, in parts", []int{500, 450}, false, true, "500 F"},
		{"gone, not to the end", []int{500, 300}, false, true, "500 300"},
	} {
		var l []part
		for _, w := range c.watched {
			l = append(l, part{watched: w})
		}
		sittings(l, 1000, 90, c.seen, c.gone)
		var got []string
		for _, p := range l {
			if s := strconv.Itoa(p.at); p.done {
				got = append(got, "F")
				if p.at < 900 {
					t.Errorf("%s: finished at %d", c.name, p.at)
				}
			} else {
				got = append(got, s)
			}
		}
		if s := strings.Join(got, " "); s != c.want {
			t.Errorf("%s: %s, not %s", c.name, s, c.want)
		}
	}
}

// Some players say for hours that they play, although the picture stands still.
func TestHung(t *testing.T) {
	now := time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)
	p := &play{start: now, seen: now, moved: now}
	pos := 0
	look := func(times int, moves bool) {
		for range times {
			now = now.Add(10 * time.Second)
			p.count(now, 10)
			p.seen = now
			if moves {
				pos += 10
				p.move(pos, now)
			}
		}
	}
	look(60, true) // ten minutes
	if p.watched != 600 || p.far != 600 || !p.end().Equal(now) {
		t.Fatalf("%+v", p)
	}
	over := now
	look(6*60*18, false) // eighteen hours
	if p.watched != 600 || p.paused != 0 || !p.end().Equal(over) {
		t.Errorf("watched %v, paused %v, ended %v", p.watched, p.paused, p.end())
	}
	look(6, true) // it goes on after all, so that was a break
	if p.watched != 650 || p.paused != 18*3600+10 || !p.end().Equal(now) {
		t.Errorf("watched %v, paused %v, ended %v", p.watched, p.paused, p.end())
	}
	// an app that only tells now and then where it is
	look(20, false)
	look(1, true)
	if p.watched != 860 || p.idle != 0 {
		t.Errorf("%+v", p)
	}
	// an app that never tells where it is
	p, now = &play{start: now, seen: now, moved: now}, now.Add(time.Hour)
	if p.count(now, 3600); p.watched != 3600 {
		t.Errorf("%+v", p)
	}
}

func TestDue(t *testing.T) {
	s := store.Settings{TimeZone: "Europe/Paris", SyncAt: "04:10", BackupAt: "", SyncEvery: 15}
	paris := s.Location()
	now := time.Date(2026, 3, 10, 12, 0, 0, 0, paris)
	for _, c := range []struct {
		key        string
		last, want time.Time
	}{
		{"sync", now.Add(-time.Hour), time.Date(2026, 3, 11, 4, 10, 0, 0, paris)},                        // done today
		{"sync", time.Date(2026, 3, 9, 4, 10, 0, 0, paris), time.Date(2026, 3, 10, 4, 10, 0, 0, paris)},  // missed this morning
		{"quick", now.Add(-10 * time.Minute), now.Add(5 * time.Minute)},                                  //
		{"backup", now.Add(-time.Hour), time.Time{}},                                                     // off
		{"plugin", now.Add(-time.Hour), time.Time{}},                                                     // off
		{"sync", time.Date(2026, 3, 28, 4, 10, 0, 0, paris), time.Date(2026, 3, 29, 4, 10, 0, 0, paris)}, // the clock changes that night
		{"sync", time.Date(2026, 3, 1, 4, 10, 0, 0, paris), time.Date(2026, 3, 9, 4, 10, 0, 0, paris)},   // off for days: due at once
	} {
		at := now
		if c.last.After(now) {
			at = c.last.Add(time.Hour)
		}
		if got := due(c.key, c.last, at, s); !got.Equal(c.want) {
			t.Errorf("%s after %v: %v, want %v", c.key, c.last, got, c.want)
		}
	}
}

func TestDescribe(t *testing.T) {
	two := 2
	x := jelly.Session{NowPlayingItem: &jelly.Item{Container: "mkv,webm", MediaStreams: []jelly.Stream{
		{Type: "Video", Codec: "hevc", Width: 3840, Height: 1600, VideoRangeType: "HDR10", BitRate: 40e6}, {Type: "Audio", Index: 1, Codec: "truehd", Channels: 8, IsDefault: true}, {Type: "Audio", Index: 2, Codec: "aac", Channels: 2}}}}
	x.PlayState.PlayMethod = "DirectPlay"
	if m, r, st := describe(x); m != "direct" || len(r) != 0 || st.To != nil || st.Container != "mkv" || !strings.HasPrefix(st.Video, "4K") || st.Channels != 8 {
		t.Errorf("%s %v %+v", m, r, st)
	}
	x.PlayState.PlayMethod, x.PlayState.AudioStreamIndex = "Transcode", &two
	x.TranscodingInfo = &jelly.Transcoding{VideoCodec: "hevc", AudioCodec: "aac", IsVideoDirect: true, IsAudioDirect: true}
	if m, _, st := describe(x); m != "remux" || st.Channels != 2 {
		t.Errorf("a repackaged stream counts as %s", m)
	}
	x.TranscodingInfo = &jelly.Transcoding{VideoCodec: "h264", AudioCodec: "aac", IsAudioDirect: true, Width: 1920, Height: 800, TranscodeReasons: []string{"VideoCodecNotSupported"}}
	if m, r, st := describe(x); m != "transcode" || len(r) != 1 || st.To == nil || !strings.HasPrefix(st.To.Video, "1080p") {
		t.Errorf("%s %v %+v", m, r, st)
	}
}

func TestFill(t *testing.T) {
	x := alert{Alert: Alert{Event: "playback.started", Title: `Say "hi"`, Text: "line\nbreak", Data: map[string]any{"person": `A"B`, "minutes": 5}}}
	out := fill(`{"t":"{{title}}","p":"{{person}}","m":{{minutes}},"none":"{{nothing}}"}`, x, true)
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON any more: %s", out)
	}
	if got["t"] != `Say "hi"` || got["p"] != `A"B` || got["m"] != 5.0 || got["none"] != "" {
		t.Error(got)
	}
}

func TestSmallThings(t *testing.T) {
	for in, want := range map[string]string{"10.0.0.5:5000": "10.0.0.5", "::ffff:10.0.0.1": "10.0.0.1", "[2001:db8::1]:80": "2001:db8::1", "fe80::1%eth0": "fe80::1", "": "", "nonsense": ""} {
		if got := cleanIP(in); got != want {
			t.Errorf("cleanIP(%q) = %q, want %q", in, got, want)
		}
	}
	for in, bad := range map[string]bool{"=1+1": true, "+A1": true, "@SUM(A1)": true, "-2": false, "\tx": true, "Dune": false, "": false} {
		if got := SafeCell(in); (got != in) != bad {
			t.Errorf("SafeCell(%q) = %q", in, got)
		}
	}
	for _, c := range [][2]string{{"1.0.1", "1.0.0"}, {"1.10.0", "1.9.9"}, {"2.0.0", "1.9"}} {
		if !newer(c[0], c[1]) || newer(c[1], c[0]) {
			t.Errorf("%s should be newer than %s", c[0], c[1])
		}
	}
}

// packed is a gzip file with this content.
func packed(parts ...string) *bytes.Buffer {
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	for _, p := range parts {
		io.WriteString(z, p)
	}
	z.Close()
	return &b
}

func TestLargeFiles(t *testing.T) {
	// A few kilobytes that unpack to a gigabyte must not fill the memory.
	zeros := strings.Repeat("0", 1<<20)
	many := make([]string, 200)
	for i := range many {
		many[i] = zeros
	}
	l, err := readLines(packed(many...))
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := l.head(); err == nil {
		t.Error("an endless first line was accepted")
	}
	l, _ = readLines(packed(append([]string{`{"app":"jellynfo","schema":1}` + "\n"}, many...)...))
	if h, _, err := l.head(); err != nil || h.Schema != 1 {
		t.Fatal(h, err)
	}
	if _, err := l.next(maxLine); err == nil {
		t.Error("an endless line was accepted")
	}
	in := &meter{r: strings.NewReader(`[{"jf_users":[{"a":"` + strings.Repeat(zeros, 40) + `"}]}]`), left: maxLine}
	if readTables(json.NewDecoder(in), func(string, json.RawMessage) error { in.left = maxLine; return nil }) == nil {
		t.Error("an endless row was accepted")
	}
	// Many normal rows are fine, also when they are more than that together.
	row := `{"a":"` + strings.Repeat("x", 1<<20) + `"}`
	in, n := &meter{r: strings.NewReader(`[{"jf_users":[` + strings.Repeat(row+",", 39) + row + `]}]`), left: maxLine}, 0
	if err := readTables(json.NewDecoder(in), func(string, json.RawMessage) error { n++; in.left = maxLine; return nil }); err != nil || n != 40 {
		t.Errorf("%d rows, %v", n, err)
	}
}

func TestLines(t *testing.T) {
	long := strings.Repeat("x", 200_000)
	l, _ := readLines(packed(`{"app":"jellynfo"}`+"\n", long+"\n", "end\n"))
	if _, _, err := l.head(); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{long + "\n", "end\n"} {
		if b, err := l.next(maxLine); err != nil || string(b) != want {
			t.Errorf("%.20q %v", b, err)
		}
	}
	if _, err := l.next(maxLine); err != io.EOF {
		t.Error(err)
	}
	// cut off in the middle
	whole := packed(`{"app":"jellynfo"}`+"\n", "one\n", "two").Bytes()
	l, _ = readLines(bytes.NewReader(whole))
	l.head()
	l.next(maxLine)
	if _, err := l.next(maxLine); err != errDamaged {
		t.Error("a line without an end:", err)
	}
	if l, err := readLines(bytes.NewReader(whole[:len(whole)-9])); err == nil {
		l.head()
		l.next(maxLine)
		if _, err := l.next(maxLine); err != errDamaged {
			t.Error("half a file:", err)
		}
	}
}

func TestTidy(t *testing.T) {
	for in, want := range map[string]string{" TV \n": "TV", "a\x00b\u0007c": "abc", "Müllers Fernseher": "Müllers Fernseher", strings.Repeat("é", 300): strings.Repeat("é", 120)} {
		if got := tidy(in, 120); got != want {
			t.Errorf("%q became %q", in, got)
		}
	}
}
