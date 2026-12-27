package report

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"jellynfo/internal/store"
)

// Every object of a PDF is found through the table at its end, so the two have
// to agree, and nothing may be overwritten.
func TestPDFObjects(t *testing.T) {
	c := newPDF("Größe")
	c.page(595, 842)
	c.text(40, 60, "First page", 20, true, ink)
	c.page(595, 842)
	c.text(40, 60, "Second page", 12, false, ink)
	b, err := c.bytes()
	if err != nil {
		t.Fatal(err)
	}
	start := regexp.MustCompile(`startxref\n(\d+)\n`).FindSubmatch(b)
	x, _ := strconv.Atoi(string(start[1]))
	if !bytes.HasPrefix(b[x:], []byte("xref\n0 ")) {
		t.Fatal("the table is not where the file says")
	}
	at := regexp.MustCompile(`(?m)^(\d{10}) 00000 n `).FindAllSubmatch(b[x:], -1)
	obj := func(n int) []byte {
		o, _ := strconv.Atoi(string(at[n-1][1]))
		head := []byte(fmt.Sprintf("%d 0 obj\n", n))
		if !bytes.HasPrefix(b[o:], head) {
			t.Fatalf("object %d is not where the table says", n)
		}
		o += len(head)
		return b[o : o+bytes.Index(b[o:], []byte("\nendobj"))]
	}
	pages := regexp.MustCompile(`/Contents (\d+) 0 R /Resources (\d+) 0 R`).FindAllSubmatch(b, -1)
	if len(pages) != 2 {
		t.Fatalf("%d pages", len(pages))
	}
	for i, p := range pages {
		text, _ := strconv.Atoi(string(p[1]))
		res, _ := strconv.Atoi(string(p[2]))
		if !bytes.Contains(obj(text), []byte("stream\n")) {
			t.Errorf("page %d has no content: %s", i+1, obj(text)[:40])
		}
		if !bytes.Contains(obj(res), []byte("/F1 ")) || !bytes.Contains(obj(res), []byte("/F2 ")) {
			t.Errorf("page %d has no fonts: %s", i+1, obj(res))
		}
	}
}

func TestAxis(t *testing.T) {
	s := store.Settings{}
	for _, x := range []struct {
		kind string
		most float64
		step string
		n    int
	}{
		{"hours", 16.67, "4 h", 5}, {"hours", 48.3, "10 h", 5}, {"hours", 3.2, "1 h", 4}, {"hours", .5, "10 min", 3}, {"hours", 1, "15 min", 4}, {"hours", 720, "200 h", 4},
		{"number", 1, "1", 1}, {"number", 3, "1", 3}, {"number", 370, "100", 4}, {"number", 1433, "500", 3}, {"bytes", 7.2e11, "200 GB", 4}, {"bytes", 6.4e12, "2.0 TB", 4}, {"percent", 100, "20%", 5},
	} {
		step, n := axis(x.kind, x.most)
		if got := Write(x.kind, step, s); got != x.step || n != x.n || step*float64(n) < x.most-1e-9 {
			t.Errorf("axis(%s, %v) = %s × %d, want %s × %d", x.kind, x.most, got, n, x.step, x.n)
		}
	}
}

func TestDigits(t *testing.T) {
	for in, want := range map[float64]string{370: "370", 241.9312: "241.93", .5: "0.5", 0: "0", 1234567: "1234567"} {
		if got := digits(in); got != want {
			t.Errorf("%v: %s", in, got)
		}
	}
}

func TestFit(t *testing.T) {
	for _, s := range []string{"", "a", "Heat", "The Lord of the Rings: The Fellowship of the Ring", "é, ü, ñ, and so on", strings.Repeat("W", 500)} {
		for _, most := range []float64{12, 40, 90, 400} {
			got := fit(s, 10, most, false)
			if w := width(got, 10, false); w > most && len([]rune(got)) > 2 {
				t.Errorf("%q is %.0f wide, want %.0f", got, w, most)
			}
			if width(s, 10, false) <= most && got != s {
				t.Errorf("%q was shortened to %q", s, got)
			}
			if got != s && !strings.HasSuffix(got, "…") {
				t.Errorf("%q has no dots", got)
			}
		}
	}
	// A device can call itself anything. This took minutes.
	began := time.Now()
	fit(strings.Repeat("long name ", 200_000), 10, 90, false)
	if d := time.Since(began); d > time.Second {
		t.Errorf("a very long name took %v", d)
	}
}
