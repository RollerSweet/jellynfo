package web

import (
	"bytes"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"jellynfo/web"
)

// static serves the app that is built into the program. Files are compressed
// when the image is built, so this costs nothing at run time.
type static struct {
	files fs.FS
	index []byte
	base  string
}

func newStatic(base string) *static {
	f, _ := fs.Sub(web.Dist, "dist")
	s := &static{files: f, base: base}
	b, err := fs.ReadFile(f, "index.html")
	if err != nil {
		b = []byte("<!doctype html><title>Jellynfo</title><p>The web app is not built into this program.")
	}
	s.index = bytes.Replace(b, []byte(`<base href="/">`), []byte(`<base href="`+base+`/">`), 1)
	mime.AddExtensionType(".woff2", "font/woff2")
	mime.AddExtensionType(".webmanifest", "application/manifest+json")
	return s
}

func (s *static) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	p := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	h := w.Header()
	if p == "" || p == "index.html" || !strings.Contains(path.Base(p), ".") {
		h.Set("Content-Type", "text/html; charset=utf-8")
		h.Set("Cache-Control", "no-cache")
		w.Write(s.index)
		return
	}
	if strings.HasSuffix(p, ".br") || strings.HasSuffix(p, ".gz") {
		http.NotFound(w, r)
		return
	}
	name, enc := p, ""
	accept := r.Header.Get("Accept-Encoding")
	for _, x := range [][2]string{{"br", ".br"}, {"gzip", ".gz"}} {
		if strings.Contains(accept, x[0]) {
			if _, err := fs.Stat(s.files, p+x[1]); err == nil {
				name, enc = p+x[1], x[0]
				break
			}
		}
	}
	b, err := fs.ReadFile(s.files, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	ct := mime.TypeByExtension(path.Ext(p))
	if ct == "" {
		ct = "application/octet-stream"
	}
	h.Set("Content-Type", ct)
	if enc != "" {
		h.Set("Content-Encoding", enc)
	}
	h.Set("Vary", "Accept-Encoding")
	h.Set("Content-Length", itoa(len(b)))
	if strings.HasPrefix(p, "assets/") { // these names change with their content
		h.Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		h.Set("Cache-Control", "public, max-age=3600")
	}
	if r.Method == http.MethodHead {
		return
	}
	w.Write(b)
}
