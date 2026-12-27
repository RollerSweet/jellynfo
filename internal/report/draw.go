package report

import (
	"bytes"
	"compress/zlib"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"

	xdraw "golang.org/x/image/draw"
)

// canvas is what a page is drawn on: a PDF or a picture. Lengths are in points
// and y grows downwards.
type canvas interface {
	page(w, h float64)
	text(x, y float64, s string, size float64, bold bool, c rgb)
	rect(x, y, w, h, r float64, c rgb)
	poly(pts [][2]float64, width float64, c rgb)
	picture(x, y, w, h float64, jpg []byte)
	bytes() ([]byte, error)
}

type rgb uint32

func (c rgb) parts() (r, g, b uint8) { return uint8(c >> 16), uint8(c >> 8), uint8(c) }

/* ---------- letters ---------- */

type face struct {
	ttf   []byte
	f     *sfnt.Font
	upm   int
	mu    sync.Mutex
	buf   sfnt.Buffer
	known map[rune]glyph
}

type glyph struct {
	id    sfnt.GlyphIndex
	width float64 // for a size of 1
}

func load(ttf []byte) *face {
	f, err := opentype.Parse(ttf)
	if err != nil {
		panic(err)
	}
	return &face{ttf: ttf, f: f, upm: int(f.UnitsPerEm()), known: map[rune]glyph{}}
}

var regular, bold = sync.OnceValue(func() *face { return load(goregular.TTF) }), sync.OnceValue(func() *face { return load(gobold.TTF) })

func faceOf(b bool) *face {
	if b {
		return bold()
	}
	return regular()
}

func (f *face) glyph(r rune) glyph {
	f.mu.Lock()
	defer f.mu.Unlock()
	if g, ok := f.known[r]; ok {
		return g
	}
	id, _ := f.f.GlyphIndex(&f.buf, r)
	if id == 0 {
		id, _ = f.f.GlyphIndex(&f.buf, '·') // letters this font does not have
	}
	adv, _ := f.f.GlyphAdvance(&f.buf, id, fixed.I(f.upm), font.HintingNone)
	g := glyph{id, float64(adv) / 64 / float64(f.upm)}
	f.known[r] = g
	return g
}

func width(s string, size float64, b bool) float64 {
	f, w := faceOf(b), 0.0
	for _, r := range s {
		w += f.glyph(r).width
	}
	return w * size
}

// fit shortens a text so that it is narrow enough.
func fit(s string, size, most float64, b bool) string {
	f := faceOf(b)
	w, cut, dots := 0.0, 0, f.glyph('…').width*size
	for i, r := range s {
		if i > 0 && w+dots <= most {
			cut = i // up to here there is room for the dots too
		}
		if w += f.glyph(r).width * size; w > most {
			if cut == 0 { // very narrow: at least the first letter
				_, cut = utf8.DecodeRuneInString(s)
			}
			return strings.TrimRight(s[:cut], " ,") + "…"
		}
	}
	return s
}

func wrap(s string, size, most float64) []string {
	var out []string
	for _, para := range strings.Split(s, "\n") {
		line := ""
		for _, w := range strings.Fields(para) {
			if t := strings.TrimSpace(line + " " + w); line == "" || width(t, size, false) <= most {
				line = t
				continue
			}
			out = append(out, line)
			line = w
		}
		out = append(out, line)
	}
	return out
}

/* ---------- PDF ---------- */

type pdf struct {
	objs   [][]byte // object n is objs[n-1]
	pages  []int
	cur    bytes.Buffer
	w, h   float64
	open   bool
	used   [2]map[rune]glyph
	images []string
	title  string
}

func newPDF(title string) *pdf {
	// the first three objects are written last: catalog, pages, resources
	return &pdf{objs: make([][]byte, 3), used: [2]map[rune]glyph{{}, {}}, title: title}
}

func (p *pdf) add(b []byte) int { p.objs = append(p.objs, b); return len(p.objs) }

func (p *pdf) stream(dict string, data []byte, squeeze bool) int {
	if squeeze {
		var z bytes.Buffer
		w := zlib.NewWriter(&z)
		w.Write(data)
		w.Close()
		data, dict = z.Bytes(), dict+" /Filter /FlateDecode"
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "<<%s /Length %d>>\nstream\n", dict, len(data))
	b.Write(data)
	b.WriteString("\nendstream")
	return p.add(b.Bytes())
}

func (p *pdf) page(w, h float64) {
	p.flush()
	p.w, p.h, p.open = w, h, true
}

func (p *pdf) flush() {
	if !p.open {
		return
	}
	c := p.stream("", p.cur.Bytes(), true)
	p.cur.Reset()
	p.pages = append(p.pages, p.add([]byte(fmt.Sprintf("<</Type /Page /Parent 2 0 R /MediaBox [0 0 %.2f %.2f] /Contents %d 0 R /Resources 3 0 R>>", p.w, p.h, c))))
	p.open = false
}

func (p *pdf) ink(c rgb, op string) {
	r, g, b := c.parts()
	fmt.Fprintf(&p.cur, "%.3f %.3f %.3f %s\n", float64(r)/255, float64(g)/255, float64(b)/255, op)
}

func (p *pdf) text(x, y float64, s string, size float64, b bool, c rgb) {
	if s == "" {
		return
	}
	n, f := 0, faceOf(b)
	if b {
		n = 1
	}
	p.ink(c, "rg")
	fmt.Fprintf(&p.cur, "BT /F%d %.2f Tf %.2f %.2f Td <", n+1, size, x, p.h-y)
	for _, r := range s {
		g := f.glyph(r)
		p.used[n][r] = g
		fmt.Fprintf(&p.cur, "%04X", g.id)
	}
	p.cur.WriteString("> Tj ET\n")
}

func (p *pdf) rect(x, y, w, h, r float64, c rgb) {
	if w <= 0 || h <= 0 {
		return
	}
	p.ink(c, "rg")
	Y := p.h - y
	if r = min(r, w/2, h/2); r <= 0 {
		fmt.Fprintf(&p.cur, "%.2f %.2f %.2f %.2f re f\n", x, Y-h, w, h)
		return
	}
	k := r * .5523
	fmt.Fprintf(&p.cur, "%.2f %.2f m %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c %.2f %.2f l %.2f %.2f %.2f %.2f %.2f %.2f c f\n",
		x+r, Y, x+w-r, Y, x+w-r+k, Y, x+w, Y-r+k, x+w, Y-r, x+w, Y-h+r, x+w, Y-h+r-k, x+w-r+k, Y-h, x+w-r, Y-h, x+r, Y-h, x+r-k, Y-h, x, Y-h+r-k, x, Y-h+r, x, Y-r, x, Y-r+k, x+r-k, Y, x+r, Y)
}

func (p *pdf) poly(pts [][2]float64, width float64, c rgb) {
	if len(pts) < 2 {
		return
	}
	p.ink(c, "RG")
	fmt.Fprintf(&p.cur, "%.2f w 1 J 1 j ", width)
	for i, q := range pts {
		fmt.Fprintf(&p.cur, "%.2f %.2f %s ", q[0], p.h-q[1], map[bool]string{true: "m", false: "l"}[i == 0])
	}
	p.cur.WriteString("S\n")
}

func (p *pdf) picture(x, y, w, h float64, jpg []byte) {
	i, err := jpeg.DecodeConfig(bytes.NewReader(jpg))
	if err != nil {
		return
	}
	cs := map[bool]string{true: "/DeviceGray", false: "/DeviceRGB"}[i.ColorModel == color.GrayModel]
	n := p.stream(fmt.Sprintf(" /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace %s /BitsPerComponent 8 /Filter /DCTDecode", i.Width, i.Height, cs), jpg, false)
	p.images = append(p.images, fmt.Sprintf("/I%d %d 0 R", n, n))
	fmt.Fprintf(&p.cur, "q %.2f 0 0 %.2f %.2f %.2f cm /I%d Do Q\n", w, h, x, p.h-y-h, n)
}

func (p *pdf) bytes() ([]byte, error) {
	p.flush()
	fonts := ""
	for n, used := range p.used {
		f := faceOf(n == 1)
		var ids []int
		back := map[int]rune{}
		wd := map[int]float64{}
		for r, g := range used {
			if _, ok := back[int(g.id)]; !ok {
				ids = append(ids, int(g.id))
			}
			back[int(g.id)], wd[int(g.id)] = r, g.width
		}
		sort.Ints(ids)
		var w, m strings.Builder
		for _, id := range ids {
			fmt.Fprintf(&w, "%d [%.0f] ", id, wd[id]*1000)
		}
		// This table is what makes it possible to search and copy the text.
		m.WriteString("/CIDInit /ProcSet findresource begin 12 dict begin begincmap /CMapName /X def /CMapType 2 def 1 begincodespacerange <0000> <FFFF> endcodespacerange\n")
		for i := 0; i < len(ids); i += 100 {
			part := ids[i:min(i+100, len(ids))]
			fmt.Fprintf(&m, "%d beginbfchar\n", len(part))
			for _, id := range part {
				fmt.Fprintf(&m, "<%04X> <%04X>\n", id, back[id])
			}
			m.WriteString("endbfchar\n")
		}
		m.WriteString("endcmap end end")
		name := map[bool]string{true: "Go-Bold", false: "Go-Regular"}[n == 1]
		file := p.stream(fmt.Sprintf(" /Length1 %d", len(f.ttf)), f.ttf, true)
		desc := p.add([]byte(fmt.Sprintf("<</Type /FontDescriptor /FontName /%s /Flags 32 /FontBBox [-200 -300 1200 1000] /ItalicAngle 0 /Ascent 950 /Descent -220 /CapHeight 720 /StemV %d /FontFile2 %d 0 R>>", name, 80+n*60, file)))
		cid := p.add([]byte(fmt.Sprintf("<</Type /Font /Subtype /CIDFontType2 /BaseFont /%s /CIDSystemInfo <</Registry (Adobe) /Ordering (Identity) /Supplement 0>> /FontDescriptor %d 0 R /CIDToGIDMap /Identity /DW 600 /W [%s]>>", name, desc, w.String())))
		uni := p.stream("", []byte(m.String()), true)
		fonts += fmt.Sprintf("/F%d %d 0 R ", n+1, p.add([]byte(fmt.Sprintf("<</Type /Font /Subtype /Type0 /BaseFont /%s /Encoding /Identity-H /DescendantFonts [%d 0 R] /ToUnicode %d 0 R>>", name, cid, uni))))
	}
	kids := ""
	for _, n := range p.pages {
		kids += fmt.Sprintf("%d 0 R ", n)
	}
	p.objs[0] = []byte("<</Type /Catalog /Pages 2 0 R /Lang (en)>>")
	p.objs[1] = []byte(fmt.Sprintf("<</Type /Pages /Kids [%s] /Count %d>>", kids, len(p.pages)))
	p.objs[2] = []byte(fmt.Sprintf("<</Font <<%s>> /XObject <<%s>>>>", fonts, strings.Join(p.images, " ")))
	info := p.add([]byte(fmt.Sprintf("<</Producer (Jellynfo) /Title <FEFF%s>>>", utf16hex(p.title))))

	var b bytes.Buffer
	b.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	at := make([]int, len(p.objs))
	for i, o := range p.objs {
		at[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n", i+1)
		b.Write(o)
		b.WriteString("\nendobj\n")
	}
	x := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(at)+1)
	for _, n := range at {
		fmt.Fprintf(&b, "%010d 00000 n \n", n)
	}
	fmt.Fprintf(&b, "trailer\n<</Size %d /Root 1 0 R /Info %d 0 R>>\nstartxref\n%d\n%%%%EOF\n", len(at)+1, info, x)
	return b.Bytes(), nil
}

func utf16hex(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r < 0x10000 {
			fmt.Fprintf(&b, "%04X", r)
		}
	}
	return b.String()
}

/* ---------- PNG ---------- */

type shot struct {
	img   *image.RGBA
	k     float64 // pixels per point
	faces map[[2]int]font.Face
}

func newShot() *shot { return &shot{k: 2, faces: map[[2]int]font.Face{}} }

const mostPixels = 16e6 // 64 MB of memory while it is drawn

func (s *shot) page(w, h float64) {
	h = min(h, 12000)
	s.k = min(2, math.Sqrt(mostPixels/(w*h))) // a very long page gets a little less sharp
	s.img = image.NewRGBA(image.Rect(0, 0, int(w*s.k), int(h*s.k)))
	draw.Draw(s.img, s.img.Bounds(), image.White, image.Point{}, draw.Src)
}

func paint(c rgb) *image.Uniform {
	r, g, b := c.parts()
	return image.NewUniform(color.RGBA{r, g, b, 255})
}

func (s *shot) text(x, y float64, t string, size float64, b bool, c rgb) {
	key := [2]int{int(size * 100), map[bool]int{true: 1}[b]}
	f := s.faces[key]
	if f == nil {
		f, _ = opentype.NewFace(faceOf(b).f, &opentype.FaceOptions{Size: size * s.k, DPI: 72, Hinting: font.HintingNone})
		s.faces[key] = f
	}
	d := font.Drawer{Dst: s.img, Src: paint(c), Face: f, Dot: fixed.Point26_6{X: fixed.Int26_6(x * s.k * 64), Y: fixed.Int26_6(y * s.k * 64)}}
	d.DrawString(t)
}

func (s *shot) fill(c rgb, x, y, w, h float64, path func(z *vector.Rasterizer)) {
	b := image.Rect(int(math.Floor(x*s.k)), int(math.Floor(y*s.k)), int(math.Ceil((x+w)*s.k))+1, int(math.Ceil((y+h)*s.k))+1).Intersect(s.img.Bounds())
	if b.Empty() {
		return
	}
	z := vector.NewRasterizer(b.Dx(), b.Dy())
	path(z)
	z.Draw(s.img, b, paint(c), image.Point{})
}

func (s *shot) rect(x, y, w, h, r float64, c rgb) {
	if w <= 0 || h <= 0 {
		return
	}
	r = min(r, w/2, h/2)
	s.fill(c, x, y, w, h, func(z *vector.Rasterizer) {
		ox, oy := math.Floor(x*s.k), math.Floor(y*s.k)
		p := func(a, b float64) (float32, float32) { return float32(a*s.k - ox), float32(b*s.k - oy) }
		q := func(cx, cy, ex, ey float64) {
			a, b := p(cx, cy)
			e, f := p(ex, ey)
			z.QuadTo(a, b, e, f)
		}
		z.MoveTo(p(x+r, y))
		z.LineTo(p(x+w-r, y))
		q(x+w, y, x+w, y+r)
		z.LineTo(p(x+w, y+h-r))
		q(x+w, y+h, x+w-r, y+h)
		z.LineTo(p(x+r, y+h))
		q(x, y+h, x, y+h-r)
		z.LineTo(p(x, y+r))
		q(x, y, x+r, y)
		z.ClosePath()
	})
}

func (s *shot) poly(pts [][2]float64, width float64, c rgb) {
	for i := 1; i < len(pts); i++ {
		a, b := pts[i-1], pts[i]
		dx, dy := b[0]-a[0], b[1]-a[1]
		l := math.Hypot(dx, dy)
		if l == 0 {
			continue
		}
		nx, ny := -dy/l*width/2, dx/l*width/2
		x0, y0 := min(a[0], b[0])-width, min(a[1], b[1])-width
		s.fill(c, x0, y0, math.Abs(dx)+2*width, math.Abs(dy)+2*width, func(z *vector.Rasterizer) {
			ox, oy := math.Floor(x0*s.k), math.Floor(y0*s.k)
			p := func(x, y float64) (float32, float32) { return float32(x*s.k - ox), float32(y*s.k - oy) }
			z.MoveTo(p(a[0]+nx, a[1]+ny))
			z.LineTo(p(b[0]+nx, b[1]+ny))
			z.LineTo(p(b[0]-nx, b[1]-ny))
			z.LineTo(p(a[0]-nx, a[1]-ny))
			z.ClosePath()
		})
	}
}

func (s *shot) picture(x, y, w, h float64, jpg []byte) {
	im, err := jpeg.Decode(bytes.NewReader(jpg))
	if err != nil {
		return
	}
	xdraw.CatmullRom.Scale(s.img, image.Rect(int(x*s.k), int(y*s.k), int((x+w)*s.k), int((y+h)*s.k)), im, im.Bounds(), draw.Over, nil)
}

func (s *shot) bytes() ([]byte, error) {
	var b bytes.Buffer
	err := png.Encode(&b, s.img)
	return b.Bytes(), err
}
