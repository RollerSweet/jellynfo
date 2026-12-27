package report

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"math"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"jellynfo/internal/core"
	"jellynfo/internal/store"
)

const (
	ink   rgb = 0x10201a
	muted rgb = 0x4f6359
	hair  rgb = 0xd3dfd8
	soft  rgb = 0xeaf0ec
	mark  rgb = 0x0f9384
)

var Formats = map[string]string{"pdf": "application/pdf", "png": "image/png", "html": "text/html; charset=utf-8", "csv": "text/csv; charset=utf-8", "json": "application/json"}

var drawing sync.Mutex

// Export writes a finished report in one of the formats.
func (e *Engine) Export(ctx context.Context, r *Result, format string) ([]byte, error) {
	switch format {
	case "json":
		return json.MarshalIndent(r, "", "  ")
	case "csv":
		return e.csv(r)
	case "html":
		return e.html(r), nil
	case "pdf":
		c := newPDF(r.Title)
		e.lay(ctx, c, r, 595, 842)
		return c.bytes()
	case "png":
		drawing.Lock() // one large picture in memory at a time
		defer drawing.Unlock()
		tall := e.lay(ctx, blank{}, r, 595, 0) // first find out how tall it is
		c := newShot()
		e.lay(ctx, c, r, 595, tall)
		return c.bytes()
	}
	return nil, errors.New("choose pdf, png, html, csv or json")
}

var unsafeName = regexp.MustCompile(`[^a-zA-Z0-9]+`)

func FileName(title, format string) string {
	n := strings.ToLower(strings.Trim(unsafeName.ReplaceAllString(title, "-"), "-"))
	if n == "" {
		n = "report"
	}
	return n + "-" + time.Now().Format("2006-01-02") + "." + format
}

type blank struct{}

func (blank) page(w, h float64)                                           {}
func (blank) text(x, y float64, s string, size float64, bold bool, c rgb) {}
func (blank) rect(x, y, w, h, r float64, c rgb)                           {}
func (blank) poly(pts [][2]float64, width float64, c rgb)                 {}
func (blank) picture(x, y, w, h float64, jpg []byte)                      {}
func (blank) bytes() ([]byte, error)                                      { return nil, nil }

// lay puts the parts on paper and returns the height that was needed.
func (e *Engine) lay(ctx context.Context, c canvas, r *Result, W, H float64) float64 {
	const M = 44.0
	s := e.DB.Settings()
	_, dry := c.(blank)
	paged := H == 842
	y, in := M, W-2*M
	c.page(W, H)
	room := func(h float64) {
		if paged && y+h > H-M {
			c.page(W, H)
			y = M
		}
	}
	y += 14
	for _, l := range wrap(r.Title, 24, in) {
		c.text(M, y+6, l, 24, true, ink)
		y += 28
	}
	c.text(M, y+2, r.Period, 11, false, muted)
	made := "Made by Jellynfo on " + r.Made.In(s.Location()).Format("2 January 2006")
	c.text(W-M-width(made, 9, false), y+2, made, 9, false, muted)
	y += 16
	c.rect(M, y, in, .8, 0, hair)
	y += 20

	head := func(t string, more float64) {
		if t != "" {
			room(24 + more)
			c.text(M, y+10, fit(t, 13, in, true), 13, true, ink)
			y += 24
		}
	}
	for i := 0; i < len(r.Blocks); i++ {
		b := r.Blocks[i]
		switch b.Type {
		case "heading":
			y += 8
			room(60)
			c.text(M, y+14, fit(b.Text, 17, in, true), 17, true, ink)
			y += 30
			continue
		case "text":
			for _, l := range wrap(b.Text, 10.5, in) {
				room(16)
				c.text(M, y+9, l, 10.5, false, ink)
				y += 15
			}
			y += 12
			continue
		case "number": // up to four next to each other
			n := 1
			for n < 4 && i+n < len(r.Blocks) && r.Blocks[i+n].Type == "number" {
				n++
			}
			room(66)
			w := (in - float64(n-1)*10) / float64(n)
			for k := range n {
				q := r.Blocks[i+k]
				x := M + float64(k)*(w+10)
				c.rect(x, y, w, 58, 8, soft)
				c.text(x+12, y+28, fit(q.Shown, 20, w-24, true), 20, true, ink)
				c.text(x+12, y+45, fit(first(q.Title, q.Name), 9, w-24, false), 9, false, muted)
			}
			y += 74
			i += n - 1
			continue
		case "posters":
			head(b.Title, 150)
			const per = 6
			w := (in - 5*10) / per
			for k, p := range b.Posters {
				if k%per == 0 && k > 0 {
					y += w*1.5 + 34
				}
				if k%per == 0 {
					room(w*1.5 + 30)
				}
				x := M + float64(k%per)*(w+10)
				c.rect(x, y, w, w*1.5, 5, soft)
				if !dry {
					if jpg := e.poster(ctx, p.ID); jpg != nil {
						c.picture(x, y, w, w*1.5, jpg)
					}
				}
				c.text(x, y+w*1.5+11, fit(p.Name, 8.5, w, true), 8.5, true, ink)
				c.text(x, y+w*1.5+21, Write("hours", p.Hours, s), 8, false, muted)
			}
			if len(b.Posters) == 0 {
				c.text(M, y+9, "Nothing was played", 10, false, muted)
				y += 24
			} else {
				y += w*1.5 + 40
			}
			continue
		}
		if b.Problem != "" || len(b.Rows) == 0 {
			head(first(b.Title, b.Name), 20)
			c.text(M, y+9, first(sentence(b.Problem), "Nothing to show for this period"), 10, false, muted)
			y += 28
			continue
		}
		most := 0.0
		if b.Type == "chart" {
			for _, q := range b.Rows {
				most = max(most, q[1].(float64))
			}
			if most == 0 {
				most = 1
			}
			head(first(b.Title, b.Name), 60)
		}
		switch {
		case b.Type == "chart" && b.Shape == "bars":
			lab := 0.0
			for _, q := range b.Rows {
				lab = max(lab, width(Label(b.By, q[0].(string), s), 9.5, false))
			}
			lab = min(lab, 170) + 10
			for _, q := range b.Rows {
				room(18)
				v := q[1].(float64)
				c.text(M, y+11, fit(Label(b.By, q[0].(string), s), 9.5, lab-8, false), 9.5, false, ink)
				bw := (in - lab - 70) * v / most
				c.rect(M+lab, y+3.5, max(1.5, bw), 9, 2.5, mark)
				c.text(M+lab+max(1.5, bw)+6, y+11, Write(b.Kind, v, s), 9, false, muted)
				y += 17
			}
			y += 16
		case b.Type == "chart":
			room(160)
			const h = 120.0
			left := 44.0
			every1, lines := axis(b.Kind, most)
			most = every1 * float64(lines)
			for k := range lines + 1 {
				gy := y + h - h*float64(k)/float64(lines)
				c.rect(M+left, gy, in-left, .5, 0, hair)
				t := Write(b.Kind, every1*float64(k), s)
				if k == 0 {
					t = "0"
				}
				c.text(M+left-6-width(t, 8, false), gy+3, t, 8, false, muted)
			}
			n := float64(len(b.Rows))
			step := (in - left) / n
			var pts [][2]float64
			every := max(1, int(n*34/(in-left))+1)
			for k, q := range b.Rows {
				v := q[1].(float64)
				x := M + left + step*float64(k)
				if b.Shape == "line" {
					pts = append(pts, [2]float64{x + step/2, y + h - h*v/most})
				} else if v > 0 {
					bw := min(step*.76, 22)
					c.rect(x+(step-bw)/2, y+h-h*v/most, bw, h*v/most, min(2.5, bw/3), mark)
				}
				if k%every == 0 {
					t := Label(b.By, q[0].(string), s)
					c.text(x+step/2-width(t, 8, false)/2, y+h+13, t, 8, false, muted)
				}
			}
			c.poly(pts, 1.6, mark)
			y += h + 34
		case b.Type == "table":
			head(b.Title, 60)
			size, pad := 8.8, 8.0
			ws := make([]float64, len(b.Columns))
			total := 0.0
			for k, f := range b.Columns {
				ws[k] = width(f.Name, size, true)
				for _, q := range b.Rows {
					ws[k] = max(ws[k], width(Write(f.Kind, q[k], s), size, false))
				}
				ws[k] = min(ws[k], 190) + pad
				total += ws[k]
			}
			for k := range ws {
				ws[k] *= in / total
				if total < in {
					ws[k] = max(ws[k], 0)
				}
			}
			top := func() {
				x := M
				for k, f := range b.Columns {
					t := fit(f.Name, size, ws[k]-4, true)
					if number(f.Kind) {
						c.text(x+ws[k]-pad-width(t, size, true), y+9, t, size, true, muted)
					} else {
						c.text(x, y+9, t, size, true, muted)
					}
					x += ws[k]
				}
				y += 15
				c.rect(M, y, in, .8, 0, hair)
				y += 3
			}
			top()
			for _, q := range b.Rows {
				if paged && y+16 > H-M {
					c.page(W, H)
					y = M
					top()
				}
				x := M
				for k, f := range b.Columns {
					t := fit(Write(f.Kind, q[k], s), size, ws[k]-4, false)
					if number(f.Kind) {
						c.text(x+ws[k]-pad-width(t, size, false), y+10, t, size, false, ink)
					} else {
						c.text(x, y+10, t, size, false, ink)
					}
					x += ws[k]
				}
				y += 15
				c.rect(M, y, in, .4, 0, hair)
			}
			y += 22
		}
	}
	return y + M - 10
}

// axis picks round steps for a scale that reaches most, five at the highest.
func axis(kind string, most float64) (step float64, lines int) {
	least, unit := 1.0, 1.0
	switch kind {
	case "hours":
		for _, m := range []float64{1, 2, 5, 10, 15, 30, 60, 120, 180, 240, 300} { // minutes
			if most*60 <= m*5 {
				return m / 60, max(1, int(math.Ceil(most*60/m-1e-9)))
			}
		}
		least = 10
	case "bytes":
		for unit = 1e6; most > unit*1000; {
			unit *= 1000
		}
	}
	for base := least; ; base *= 10 {
		for _, m := range []float64{1, 2, 5} {
			if step = base * m * unit; most <= step*5 {
				return step, max(1, int(math.Ceil(most/step-1e-9)))
			}
		}
	}
}

// digits writes a number for a spreadsheet, with two decimals at the most.
func digits(v any) string {
	f, _ := v.(float64)
	return strconv.FormatFloat(math.Round(f*100)/100, 'f', -1, 64)
}

func number(kind string) bool {
	return kind == "number" || kind == "hours" || kind == "bytes" || kind == "percent" || kind == "plain"
}

func sentence(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (e *Engine) poster(ctx context.Context, id int64) []byte {
	var server int
	var remote, tag string
	if e.DB.QueryRow(ctx, `SELECT server_id, remote_id, image_tag FROM items WHERE id = $1`, id).Scan(&server, &remote, &tag) != nil || tag == "" {
		return nil
	}
	s := e.App.Server(server)
	if s == nil {
		return nil
	}
	c, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	res, err := s.Client.Image(c, "/Items/"+url.PathEscape(remote)+"/Images/Primary", url.Values{"fillWidth": {"240"}, "fillHeight": {"360"}, "quality": {"85"}, "format": {"Jpg"}, "tag": {tag}})
	if err != nil {
		return nil
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 2<<20))
	if len(b) < 3 || b[0] != 0xff || b[1] != 0xd8 {
		return nil
	}
	return b
}

func (e *Engine) csv(r *Result) ([]byte, error) {
	s := e.DB.Settings()
	var b bytes.Buffer
	b.WriteString("\ufeff")
	w := csv.NewWriter(&b)
	w.Write([]string{core.SafeCell(r.Title)})
	w.Write([]string{r.Period})
	for _, o := range r.Blocks {
		switch o.Type {
		case "number":
			w.Write(nil)
			w.Write([]string{core.SafeCell(first(o.Title, o.Name)), digits(o.Value)})
		case "chart":
			w.Write(nil)
			w.Write([]string{core.SafeCell(first(o.Title, o.Name)), o.Name})
			for _, q := range o.Rows {
				w.Write([]string{core.SafeCell(q[0].(string)), digits(q[1])})
			}
		case "table":
			w.Write(nil)
			if o.Title != "" {
				w.Write([]string{core.SafeCell(o.Title)})
			}
			var h []string
			for _, c := range o.Columns {
				h = append(h, c.Name)
			}
			w.Write(h)
			for _, q := range o.Rows {
				var l []string
				for k, c := range o.Columns {
					v := q[k]
					if f, ok := v.(float64); ok && number(c.Kind) {
						l = append(l, digits(f))
					} else if v == nil {
						l = append(l, "")
					} else {
						l = append(l, core.SafeCell(Write(c.Kind, v, s)))
					}
				}
				w.Write(l)
			}
		case "posters":
			w.Write(nil)
			w.Write([]string{core.SafeCell(first(o.Title, "Titles")), "Hours", "Plays"})
			for _, p := range o.Posters {
				w.Write([]string{core.SafeCell(p.Name), digits(p.Hours), fmt.Sprint(p.Plays)})
			}
		}
	}
	w.Flush()
	return b.Bytes(), w.Error()
}

func (e *Engine) html(r *Result) []byte {
	s, x := e.DB.Settings(), html.EscapeString
	var b strings.Builder
	fmt.Fprintf(&b, `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>%s</title><style>
body{font:15px/1.5 system-ui,sans-serif;color:#10201a;background:#eaf0ec;margin:0}main{max-width:820px;margin:0 auto;background:#fff;padding:36px 40px;min-height:100vh;box-sizing:border-box}h1{font-size:30px;line-height:1.15;margin:0 0 4px;letter-spacing:-.02em}h2{font-size:21px;margin:36px 0 8px}h3{font-size:16px;margin:28px 0 10px}
.mu{color:#4f6359}.n{display:inline-block;background:#eaf0ec;border-radius:12px;padding:14px 18px;margin:0 10px 10px 0;min-width:130px}.n b{display:block;font-size:25px;line-height:1.2}.b{display:grid;grid-template-columns:minmax(80px,200px) 1fr;gap:10px;align-items:center;margin:4px 0;font-size:14px}.b i{display:inline-block;height:11px;border-radius:3px;background:#0f9384;margin-right:8px;vertical-align:-1px}.b span{color:#4f6359;font-size:13px;white-space:nowrap}
.c{display:flex;align-items:flex-end;gap:2px;height:150px;border-bottom:1px solid #d3dfd8}.c i{flex:1;background:#0f9384;border-radius:3px 3px 0 0;max-width:26px;margin:0 auto}.x{display:flex;justify-content:space-between;color:#4f6359;font-size:12px}table{border-collapse:collapse;width:100%%;font-size:13.5px}th{text-align:left;color:#4f6359;font-weight:600}td,th{padding:6px 10px 6px 0;border-bottom:1px solid #d3dfd8;vertical-align:top}.r{text-align:right;font-variant-numeric:tabular-nums}
@media(max-width:600px){main{padding:24px 18px}}</style><main><h1>%s</h1><p class="mu">%s</p>`, x(r.Title), x(r.Title), x(r.Period))
	for _, o := range r.Blocks {
		title := func() {
			if t := first(o.Title, o.Name); t != "" {
				fmt.Fprintf(&b, "<h3>%s</h3>", x(t))
			}
		}
		if o.Problem != "" {
			title()
			fmt.Fprintf(&b, `<p class="mu">%s</p>`, x(sentence(o.Problem)))
			continue
		}
		switch o.Type {
		case "heading":
			fmt.Fprintf(&b, "<h2>%s</h2>", x(o.Text))
		case "text":
			fmt.Fprintf(&b, "<p>%s</p>", strings.ReplaceAll(x(o.Text), "\n", "<br>"))
		case "number":
			fmt.Fprintf(&b, `<div class="n"><b>%s</b><span class="mu">%s</span></div>`, x(o.Shown), x(first(o.Title, o.Name)))
		case "posters":
			title()
			b.WriteString("<ol>")
			for _, p := range o.Posters {
				fmt.Fprintf(&b, `<li>%s <span class="mu">%s</span></li>`, x(p.Name), Write("hours", p.Hours, s))
			}
			b.WriteString("</ol>")
		case "chart":
			title()
			most := 1e-9
			for _, q := range o.Rows {
				most = max(most, q[1].(float64))
			}
			if o.Shape == "bars" {
				for _, q := range o.Rows {
					fmt.Fprintf(&b, `<div class="b"><div>%s</div><div><i style="width:%.1f%%"></i><span>%s</span></div></div>`, x(Label(o.By, q[0].(string), s)), q[1].(float64)/most*80, Write(o.Kind, q[1], s))
				}
			} else if len(o.Rows) > 0 {
				b.WriteString(`<div class="c">`)
				for _, q := range o.Rows {
					fmt.Fprintf(&b, `<i style="height:%.1f%%" title="%s: %s"></i>`, q[1].(float64)/most*100, x(Label(o.By, q[0].(string), s)), Write(o.Kind, q[1], s))
				}
				n := len(o.Rows)
				fmt.Fprintf(&b, `</div><div class="x"><span>%s</span><span>Highest: %s</span><span>%s</span></div>`, x(Label(o.By, o.Rows[0][0].(string), s)), Write(o.Kind, most, s), x(Label(o.By, o.Rows[n-1][0].(string), s)))
			}
		case "table":
			title()
			b.WriteString("<table><tr>")
			for _, c := range o.Columns {
				fmt.Fprintf(&b, `<th%s>%s</th>`, map[bool]string{true: ` class="r"`}[number(c.Kind)], x(c.Name))
			}
			b.WriteString("</tr>")
			for _, q := range o.Rows {
				b.WriteString("<tr>")
				for k, c := range o.Columns {
					fmt.Fprintf(&b, `<td%s>%s</td>`, map[bool]string{true: ` class="r"`}[number(c.Kind)], x(Write(c.Kind, q[k], s)))
				}
				b.WriteString("</tr>")
			}
			b.WriteString("</table>")
		}
	}
	fmt.Fprintf(&b, `<p class="mu" style="margin-top:40px;font-size:13px">Made by Jellynfo on %s</p></main></html>`, r.Made.In(s.Location()).Format("2 January 2006"))
	return []byte(b.String())
}

// Text is a short version for services that can't receive a file.
func Text(r *Result, s store.Settings) string {
	var b strings.Builder
	b.WriteString(r.Period)
	for _, o := range r.Blocks {
		switch o.Type {
		case "number":
			fmt.Fprintf(&b, "\n%s: %s", first(o.Title, o.Name), o.Shown)
		case "chart":
			if o.Shape == "bars" && len(o.Rows) > 0 {
				fmt.Fprintf(&b, "\n\n%s", first(o.Title, o.Name))
				for i, q := range o.Rows[:min(5, len(o.Rows))] {
					fmt.Fprintf(&b, "\n%d. %s, %s", i+1, Label(o.By, q[0].(string), s), Write(o.Kind, q[1], s))
				}
			}
		}
	}
	return b.String()
}

/* ---------- sending on a schedule ---------- */

type schedule struct {
	id, hook      int
	every, at     string
	weekday, mday int
	format, name  string
	spec          []byte
	last          *time.Time
}

const scheduleSQL = `SELECT s.id, s.webhook_id, s.every, s.at_time, s.weekday, s.monthday, s.format, r.name, r.spec, s.last_at FROM report_schedules s JOIN reports r ON r.id = s.report_id WHERE `

func (x *schedule) scan(f func(...any) error) error {
	return f(&x.id, &x.hook, &x.every, &x.at, &x.weekday, &x.mday, &x.format, &x.name, &x.spec, &x.last)
}

// moment is the last time at which this schedule should have fired.
func (x schedule) moment(now time.Time) time.Time {
	c, err := time.Parse("15:04", x.at)
	if err != nil {
		return time.Time{}
	}
	d := time.Date(now.Year(), now.Month(), now.Day(), c.Hour(), c.Minute(), 0, 0, now.Location())
	for range 40 {
		ok := !d.After(now)
		switch x.every {
		case "week":
			ok = ok && int(d.Weekday()) == x.weekday%7
		case "month":
			end := time.Date(d.Year(), d.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
			ok = ok && d.Day() == min(x.mday, end)
		}
		if ok {
			return d
		}
		d = d.AddDate(0, 0, -1)
	}
	return time.Time{}
}

// SendDue sends the reports whose time has come.
func (e *Engine) SendDue(ctx context.Context, now time.Time) {
	rows, err := e.DB.Query(ctx, scheduleSQL+`s.enabled`)
	if err != nil {
		return
	}
	var list []schedule
	for rows.Next() {
		var x schedule
		if x.scan(rows.Scan) == nil {
			list = append(list, x)
		}
	}
	rows.Close()
	for _, x := range list {
		m := x.moment(now)
		if m.IsZero() || (x.last != nil && !x.last.Before(m)) || now.Sub(m) > 20*time.Hour {
			continue
		}
		e.DB.Exec(ctx, `UPDATE report_schedules SET last_at = now() WHERE id = $1`, x.id)
		if err := e.send(ctx, x); err != nil {
			slog.Error("Report not sent", "report", x.name, "error", err)
		}
	}
}

// SendNow sends one scheduled report at once, to try it.
func (e *Engine) SendNow(ctx context.Context, id int) error {
	var x schedule
	if err := x.scan(e.DB.QueryRow(ctx, scheduleSQL+`s.id = $1`, id).Scan); err != nil {
		return err
	}
	return e.send(ctx, x)
}

func (e *Engine) send(ctx context.Context, x schedule) error {
	var sp Spec
	if err := json.Unmarshal(x.spec, &sp); err != nil {
		return err
	}
	sp.Title = first(sp.Title, x.name)
	r, err := e.Run(ctx, sp, 0)
	if err != nil {
		return err
	}
	al := core.Alert{Event: "report", Title: sp.Title, Text: Text(r, e.DB.Settings()), Link: e.DB.Settings().PublicURL, Data: map[string]any{"report": x.name}}
	var f *core.File
	if x.format != "text" {
		b, err := e.Export(ctx, r, x.format)
		if err != nil {
			return err
		}
		f = &core.File{Name: FileName(sp.Title, x.format), Type: Formats[x.format], Data: b}
	}
	return e.App.AlertTo(ctx, x.hook, al, f)
}
