package web

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Pictures come from the media server through Jellynfo, so the browser never
// sees the server's key. Only known titles, a few kinds and a few sizes work.
var imageTypes = map[string]string{"poster": "Primary", "backdrop": "Backdrop/0", "thumb": "Thumb"}

func (s *Server) image(w http.ResponseWriter, r *http.Request) {
	kind := imageTypes[r.PathValue("type")]
	width, _ := strconv.Atoi(r.URL.Query().Get("w"))
	if kind == "" {
		http.NotFound(w, r)
		return
	}
	for _, x := range []int{120, 240, 360, 480, 960, 1600} { // the nearest size that is large enough
		if width <= x {
			width = x
			break
		}
	}
	width = min(width, 1600)
	var server int
	var remote, tag string
	col := "image_tag"
	if kind == "Backdrop/0" {
		col = "backdrop_tag"
	}
	if err := s.DB.QueryRow(r.Context(), `SELECT i.server_id, i.remote_id, i.`+col+` FROM items i LEFT JOIN libraries l ON l.id = i.library_id WHERE i.id = $1 AND ($2 OR coalesce(l.tracked, true))`, id(r, "id"), who(r).Admin()).Scan(&server, &remote, &tag); err != nil || (tag == "" && kind != "Thumb") {
		http.NotFound(w, r)
		return
	}
	q := url.Values{"maxWidth": {itoa(width)}, "quality": {"88"}}
	if tag != "" {
		q.Set("tag", tag)
	}
	s.picture(w, r, server, "/Items/"+url.PathEscape(remote)+"/Images/"+kind, q)
}

func (s *Server) face(w http.ResponseWriter, r *http.Request) {
	var server int
	var remote, tag string
	x := who(r)
	if err := s.DB.QueryRow(r.Context(), `SELECT server_id, remote_id, image_tag FROM people WHERE id = $1 AND ($2 = 0 OR id = $2) AND ($3 OR tracked)`, id(r, "id"), x.Scope(), x.Admin()).Scan(&server, &remote, &tag); err != nil || tag == "" {
		http.NotFound(w, r)
		return
	}
	s.picture(w, r, server, "/Users/"+url.PathEscape(remote)+"/Images/Primary", url.Values{"tag": {tag}, "maxWidth": {"160"}, "quality": {"90"}})
}

func (s *Server) picture(w http.ResponseWriter, r *http.Request, server int, path string, q url.Values) {
	v := s.App.Server(server)
	if v == nil {
		http.NotFound(w, r)
		return
	}
	select { // a page full of posters must not keep the media server from playing
	case s.photos <- struct{}{}:
		defer func() { <-s.photos }()
	case <-r.Context().Done():
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	res, err := v.Client.Image(ctx, path, q)
	if err != nil {
		w.Header().Set("Cache-Control", "private, max-age=300")
		http.NotFound(w, r)
		return
	}
	defer res.Body.Close()
	ct := res.Header.Get("Content-Type")
	// An SVG could carry a script, so only plain pictures pass.
	switch strings.TrimSpace(strings.Split(ct, ";")[0]) {
	case "image/jpeg", "image/png", "image/webp", "image/gif", "image/avif":
	default:
		http.NotFound(w, r)
		return
	}
	h := w.Header()
	h.Set("Content-Type", ct)
	if n := res.Header.Get("Content-Length"); n != "" {
		h.Set("Content-Length", n)
	}
	h.Set("Cache-Control", "private, max-age=2592000, immutable")
	h.Set("Content-Security-Policy", "default-src 'none'")
	io.Copy(w, io.LimitReader(res.Body, 30<<20))
}
