package web

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"jellynfo/internal/report"
	"jellynfo/internal/store"
)

// Viewers get the reports that an administrator shared, with numbers from what
// they may see.
func (s *Server) reports(r *http.Request) (any, error) {
	return s.DB.List(r.Context(), `SELECT id, name, spec, shared, extract(epoch FROM updated_at)::bigint AS updated FROM reports WHERE $1 OR shared ORDER BY lower(name)`, who(r).Admin())
}

func (s *Server) reportSave(r *http.Request) (any, error) {
	var in struct {
		Name   string
		Spec   report.Spec
		Shared bool
	}
	if err := body(r, &in); err != nil {
		return nil, err
	}
	if in.Name = clip(strings.TrimSpace(in.Name), 120); in.Name == "" {
		return nil, bad("Give the report a name")
	}
	in.Spec.Title = in.Name
	b, _ := json.Marshal(in.Spec)
	n, err := 0, error(nil)
	if r.Method == http.MethodPut {
		err = s.DB.QueryRow(r.Context(), `UPDATE reports SET name = $2, spec = $3, shared = $4, updated_at = now() WHERE id = $1 RETURNING id`, id(r, "id"), in.Name, string(b), in.Shared).Scan(&n)
	} else {
		err = s.DB.QueryRow(r.Context(), `INSERT INTO reports (name, spec, shared, account_id) VALUES ($1, $2, $3, $4) RETURNING id`, in.Name, string(b), in.Shared, who(r).ID).Scan(&n)
	}
	return map[string]int{"id": n}, err
}

func (s *Server) reportPreview(r *http.Request) (any, error) {
	leave, err := s.heavy.enter(r.Context(), who(r).handle())
	if err != nil {
		return nil, err
	}
	defer leave()
	var in report.Spec
	if err := body(r, &in); err != nil {
		return nil, err
	}
	out, err := s.Reports.Run(r.Context(), in, who(r).Scope())
	if err != nil {
		return nil, bad("%s", err)
	}
	return out, nil
}

func (s *Server) reportExport(w http.ResponseWriter, r *http.Request) {
	f := r.PathValue("format")
	if report.Formats[f] == "" {
		fail(w, http.StatusNotFound, "Choose pdf, png, html, csv or json")
		return
	}
	leave, err := s.heavy.enter(r.Context(), who(r).handle())
	if err != nil {
		s.problem(w, r, err)
		return
	}
	b, name, err := s.reportFile(r, f)
	leave() // sending it can take a while on a slow line
	if err != nil {
		s.problem(w, r, err)
		return
	}
	w.Header().Set("Content-Type", report.Formats[f])
	w.Header().Set("Content-Disposition", `attachment; filename="`+report.FileName(name, f)+`"`)
	w.Write(b)
}

func (s *Server) reportFile(r *http.Request, f string) ([]byte, string, error) {
	var raw []byte
	var name string
	if err := s.DB.QueryRow(r.Context(), `SELECT name, spec FROM reports WHERE id = $1 AND ($2 OR shared)`, id(r, "id"), who(r).Admin()).Scan(&name, &raw); err != nil {
		return nil, "", err
	}
	var sp report.Spec
	if err := json.Unmarshal(raw, &sp); err != nil {
		return nil, "", err
	}
	sp.Title = name
	res, err := s.Reports.Run(r.Context(), sp, who(r).Scope())
	if err != nil {
		return nil, "", bad("%s", err)
	}
	b, err := s.Reports.Export(r.Context(), res, f)
	return b, name, err
}

func (s *Server) schedules(r *http.Request) (any, error) {
	return s.DB.List(r.Context(), `SELECT id, report_id AS report, webhook_id AS webhook, every, weekday, monthday, at_time AS at, format, enabled, extract(epoch FROM last_at)::bigint AS last FROM report_schedules ORDER BY id`)
}

func (s *Server) scheduleSave(r *http.Request) (any, error) {
	var in struct {
		Report, Webhook   int
		Every, At, Format string
		Weekday, Monthday int
		Enabled           bool
	}
	if err := body(r, &in); err != nil {
		return nil, err
	}
	if in.Every != "day" && in.Every != "week" && in.Every != "month" {
		return nil, bad("Choose every day, week or month")
	}
	if _, err := time.Parse("15:04", in.At); err != nil {
		return nil, bad("Use a time such as 08:00")
	}
	var kind string
	if err := s.DB.QueryRow(r.Context(), `SELECT kind FROM webhooks WHERE id = $1`, in.Webhook).Scan(&kind); err != nil {
		return nil, bad("Choose where to send the report")
	}
	if in.Format != "text" && (report.Formats[in.Format] == "" || kind == "slack" || kind == "gotify" || kind == "pushover") {
		return nil, bad("This service can only receive the report as text")
	}
	in.Weekday, in.Monthday = min(max(in.Weekday, 0), 6), min(max(in.Monthday, 1), 31)
	n, err := 0, error(nil)
	if r.Method == http.MethodPut {
		err = s.DB.QueryRow(r.Context(), `UPDATE report_schedules SET report_id = $2, webhook_id = $3, every = $4, weekday = $5, monthday = $6, at_time = $7, format = $8, enabled = $9 WHERE id = $1 RETURNING id`, id(r, "id"), in.Report, in.Webhook, in.Every, in.Weekday, in.Monthday, in.At, in.Format, in.Enabled).Scan(&n)
	} else {
		err = s.DB.QueryRow(r.Context(), `INSERT INTO report_schedules (report_id, webhook_id, every, weekday, monthday, at_time, format, enabled, last_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now()) RETURNING id`, in.Report, in.Webhook, in.Every, in.Weekday, in.Monthday, in.At, in.Format, in.Enabled).Scan(&n)
	}
	if store.SameName(err) {
		return nil, bad("This is scheduled already")
	}
	return map[string]int{"id": n}, err
}

func (s *Server) scheduleSend(r *http.Request) (any, error) {
	if err := s.Reports.SendNow(r.Context(), id(r, "id")); err != nil {
		if isNoRows(err) {
			return nil, errMissing
		}
		return nil, bad("%s", err)
	}
	return nil, nil
}
