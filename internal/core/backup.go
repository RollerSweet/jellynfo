package core

import (
	"bufio"
	"compress/gzip"
	"context"
	"crypto/hmac"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"jellynfo/internal/config"
	"jellynfo/internal/store"
)

// A backup is a gzip file with one JSON value per line: first a header, then
// every row of every table, and at the end a signature. Passwords are in it only
// as hashes, and the keys of your servers only in encrypted form.

var backupTables = []string{"settings", "servers", "people", "libraries", "items", "devices", "plays", "item_state", "library_days", "accounts", "api_keys", "webhooks", "reports", "report_schedules", "audit"}

type backupHead struct {
	App     string    `json:"app"`
	Schema  int       `json:"schema"`
	Version string    `json:"version"`
	At      time.Time `json:"at"`
	Key     string    `json:"key"` // tells whether SECRET_KEY is still the same
}

type backupLine struct {
	Table string          `json:"t"`
	Row   json.RawMessage `json:"r"`
	Sign  string          `json:"sign"` // only on the last line, over everything before it
}

const (
	mostBackup = 16 << 30 // unpacked, so that a small file can't keep Jellynfo busy for ever
	mostBatch  = 4 << 20
)

var errDamaged = errors.New("the backup file is damaged")

// lines reads a packed file line by line, without trusting its size.
type lines struct {
	b    *bufio.Reader
	left int64
}

func readLines(f io.Reader) (*lines, error) {
	z, err := gzip.NewReader(bufio.NewReaderSize(f, 1<<16))
	if err != nil {
		return nil, errors.New("this is not a Jellynfo backup")
	}
	return &lines{bufio.NewReaderSize(z, 1<<16), mostBackup}, nil
}

// next returns one line with its end, or io.EOF after the last one.
func (l *lines) next(most int) ([]byte, error) {
	var out []byte
	for {
		b, err := l.b.ReadSlice('\n')
		if l.left -= int64(len(b)); l.left < 0 || len(out)+len(b) > most {
			return nil, errors.New("this file has a part that is far too large")
		}
		out = append(out, b...)
		switch {
		case err == nil:
			return out, nil
		case err == io.EOF && len(out) == 0:
			return nil, io.EOF
		case err != bufio.ErrBufferFull:
			return nil, errDamaged
		}
	}
}

// head reads the first line.
func (l *lines) head() (h backupHead, line []byte, err error) {
	line, err = l.next(4 << 10)
	if err != nil || json.Unmarshal(line, &h) != nil || h.App != "jellynfo" {
		return h, nil, errors.New("this is not a Jellynfo backup")
	}
	return h, line, nil
}

// KeyCheck is a value that only the right SECRET_KEY can produce.
func (a *App) KeyCheck() string { return hex.EncodeToString(a.Vault.MAC("key-check", "jellynfo")[:12]) }

func (a *App) backupDir() string { return filepath.Join(a.Cfg.DataDir, "backups") }

var backupName = regexp.MustCompile(`^jellynfo-[0-9]{8}-[0-9]{6}(-(auto|manual|before|upload))?\.jsonl\.gz$`)

// BackupPath checks a file name that came from a browser.
func (a *App) BackupPath(name string) (string, error) {
	if !backupName.MatchString(name) {
		return "", errors.New("there is no such backup")
	}
	p := filepath.Join(a.backupDir(), name)
	if _, err := os.Stat(p); err != nil {
		return "", errors.New("there is no such backup")
	}
	return p, nil
}

type BackupFile struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	At   int64  `json:"at"`
	Auto bool   `json:"auto"`
}

func (a *App) Backups() []BackupFile {
	out := []BackupFile{}
	l, _ := os.ReadDir(a.backupDir())
	for _, e := range l {
		if i, err := e.Info(); err == nil && backupName.MatchString(e.Name()) {
			out = append(out, BackupFile{e.Name(), i.Size(), i.ModTime().Unix(), strings.Contains(e.Name(), "-auto.")})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].At > out[j].At })
	return out
}

// Backup writes a new file. All tables are read in one transaction, so they fit together.
func (a *App) Backup(ctx context.Context, r *Run, why string) (string, error) {
	if err := os.MkdirAll(a.backupDir(), 0o700); err != nil {
		return "", fmt.Errorf("can't write to the data folder: %w", err)
	}
	name := "jellynfo-" + time.Now().In(a.DB.Settings().Location()).Format("20060102-150405") + "-" + why + ".jsonl.gz"
	path := filepath.Join(a.backupDir(), name)
	tmp := path + ".part"
	f, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", fmt.Errorf("can't write to the data folder: %w", err)
	}
	defer os.Remove(tmp)
	defer f.Close()
	rows, err := a.WriteBackup(ctx, f)
	if err != nil {
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	i, _ := os.Stat(path)
	if r != nil {
		r.Logf("Saved %s with %d rows", name, rows)
		r.Sum("%s, %.1f MB", plural(rows, "row", "rows"), float64(i.Size())/1e6)
	}
	if why == "auto" {
		n := 0
		for _, b := range a.Backups() {
			if b.Auto {
				if n++; n > a.DB.Settings().BackupKeep {
					os.Remove(filepath.Join(a.backupDir(), b.Name))
				}
			}
		}
	}
	return name, nil
}

func (a *App) WriteBackup(ctx context.Context, w io.Writer) (int, error) {
	z, _ := gzip.NewWriterLevel(w, gzip.BestSpeed+3)
	sign := a.Vault.Signer("backup")
	b := bufio.NewWriterSize(io.MultiWriter(z, sign), 1<<16)
	total := 0
	err := pgx.BeginTxFunc(ctx, a.DB.Pool, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		// The same data gives the same text everywhere.
		if _, err := tx.Exec(ctx, `SET LOCAL TimeZone = 'UTC'; SET LOCAL statement_timeout = 0`); err != nil {
			return err
		}
		h, _ := json.Marshal(backupHead{"jellynfo", store.SchemaVersion(), config.Version, time.Now().UTC(), a.KeyCheck()})
		b.Write(h)
		b.WriteByte('\n')
		for _, t := range backupTables {
			where := ""
			if t == "plays" {
				where = " WHERE ended_at IS NOT NULL"
			}
			rows, err := tx.Query(ctx, `SELECT row_to_json(one_row)::text FROM `+t+` one_row`+where)
			if err != nil {
				return err
			}
			for rows.Next() {
				var s string
				if err := rows.Scan(&s); err != nil {
					rows.Close()
					return err
				}
				b.WriteString(`{"t":"` + t + `","r":`)
				b.WriteString(s)
				b.WriteString("}\n")
				total++
			}
			rows.Close()
			if err := rows.Err(); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	if err := b.Flush(); err != nil {
		return 0, err
	}
	fmt.Fprintf(z, `{"sign":"%x"}`+"\n", sign.Sum(nil))
	return total, z.Close()
}

// Keeper is the account of the person who restores. It stays as it is, with its
// password and its second step, so an old file can't lock them out.
type Keeper struct {
	Name, Hash, IP string
	Token          []byte // hash of the session
	Expires        time.Time
	TOTP           string // the secret of the second step, "" when it is off
	Step           int64
	Codes          [][]byte
}

// TOTPPurpose ties a second step to one account.
func TOTPPurpose(account int) string { return fmt.Sprintf("totp:%d", account) }

// Restore replaces everything with the content of a backup. It happens in one
// step: when something is wrong with the file, nothing changes.
//
// A backup can be changed by whoever has it. So only one that carries the
// signature of this Jellynfo is taken as it is. From any other one the history
// comes back, but nothing that gives access: see distrust.
func (a *App) Restore(ctx context.Context, r *Run, path string, keep *Keeper) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	in, err := readLines(f)
	if err != nil {
		return err
	}
	h, line, err := in.head()
	if err != nil {
		return err
	}
	sign := a.Vault.Signer("backup")
	sign.Write(line)
	if h.Schema > store.SchemaVersion() {
		return fmt.Errorf("this backup was made by a newer version (%s). Update Jellynfo first", h.Version)
	}
	r.Logf("Backup of %s, version %s", h.At.In(a.DB.Settings().Location()).Format("2 January 2006 15:04"), h.Version)

	for _, s := range a.Servers() {
		a.UnloadServer(s.ID)
	}
	defer func() {
		if a.ctx == nil { // a command, not the running app
			return
		}
		rows, err := a.DB.Query(ctx, `SELECT id FROM servers ORDER BY id`)
		if err != nil {
			return
		}
		ids, _ := pgx.CollectRows(rows, pgx.RowTo[int])
		for _, id := range ids {
			a.LoadServer(ctx, id)
		}
	}()

	known := map[string]bool{}
	for _, t := range backupTables {
		known[t] = true
	}
	total, signed := 0, false
	err = pgx.BeginFunc(ctx, a.DB.Pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL statement_timeout = 0; SET LOCAL TimeZone = 'UTC'; SET CONSTRAINTS ALL DEFERRED;
			TRUNCATE `+strings.Join(backupTables, ", ")+`, sessions RESTART IDENTITY CASCADE`); err != nil {
			return err
		}
		table, batch, size := "", make([]json.RawMessage, 0, 500), 0
		flush := func() error {
			if len(batch) == 0 {
				return nil
			}
			n, err := insertRows(ctx, tx, table, batch)
			total += n
			batch, size = batch[:0], 0
			return err
		}
		for {
			line, err := in.next(maxLine)
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			var l backupLine
			if signed || json.Unmarshal(line, &l) != nil {
				return errDamaged // also when something comes after the signature
			}
			if l.Sign != "" {
				got, _ := hex.DecodeString(l.Sign)
				if signed = hmac.Equal(got, sign.Sum(nil)); !signed {
					break
				}
				continue
			}
			sign.Write(line)
			if !known[l.Table] {
				continue
			}
			if l.Table != table || len(batch) == cap(batch) || size > mostBatch {
				if err := flush(); err != nil {
					return fmt.Errorf("table %s: %w", table, err)
				}
				table = l.Table
			}
			batch, size = append(batch, l.Row), size+len(l.Row)
		}
		if err := flush(); err != nil {
			return fmt.Errorf("table %s: %w", table, err)
		}
		for _, t := range []string{"servers", "people", "libraries", "items", "devices", "plays", "accounts", "api_keys", "webhooks", "reports", "report_schedules", "audit"} {
			if _, err := tx.Exec(ctx, `SELECT setval(pg_get_serial_sequence($1, 'id'), coalesce((SELECT max(id) FROM `+t+`), 0) + 1, false)`, t); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `SELECT setval('rev', greatest((SELECT max(rev) FROM plays), (SELECT max(rev) FROM items), nextval('rev')) + 1)`); err != nil {
			return err
		}
		if !signed {
			if err := a.distrust(ctx, tx, r, h, keep); err != nil {
				return err
			}
		}
		who, ip, id := "server", "", 0
		if keep != nil {
			who, ip = keep.Name, keep.IP
			if err := tx.QueryRow(ctx, `INSERT INTO accounts (name, role, pass_hash) VALUES ($1, 'admin', $2)
				ON CONFLICT (lower(name)) WHERE server_id IS NULL DO UPDATE SET role = 'admin', pass_hash = excluded.pass_hash, temporary = false, disabled = false RETURNING id`, keep.Name, keep.Hash).Scan(&id); err != nil {
				return err
			}
			var enc []byte // sealed again, because the account can have another number now
			if keep.TOTP != "" {
				enc = a.Vault.Seal(TOTPPurpose(id), keep.TOTP)
			}
			if _, err := tx.Exec(ctx, `UPDATE accounts SET totp_enc = $2, totp_step = $3, totp_backup = coalesce($4, '{}'::bytea[]) WHERE id = $1`, id, enc, keep.Step, keep.Codes); err != nil {
				return err
			}
			if len(keep.Token) > 0 {
				if _, err := tx.Exec(ctx, `INSERT INTO sessions (token_hash, account_id, expires_at) VALUES ($1, $2, $3)`, keep.Token, id, keep.Expires); err != nil {
					return err
				}
			}
		}
		// The log came back with the rest, so this line is written at the end.
		if _, err := tx.Exec(ctx, `INSERT INTO audit (account_id, account, action, detail, ip) VALUES (nullif($1, 0), $2, 'restore', $3, $4)`, id, who, filepath.Base(path), ip); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return err
	}
	if err := a.DB.Reload(ctx); err != nil {
		return err
	}
	r.Logf("%d rows restored", total)
	if signed {
		r.Sum("%s restored", plural(total, "row", "rows"))
	} else { // the page looks for these words
		r.Sum("%s restored. Servers, alerts and accounts need a look", plural(total, "row", "rows"))
	}
	a.Changed()
	return nil
}

// distrust takes away what a changed backup could be used for: to get in with
// an extra account, or to have a stored key sent to another address.
func (a *App) distrust(ctx context.Context, tx pgx.Tx, r *Run, h backupHead, keep *Keeper) error {
	if h.Key == a.KeyCheck() {
		r.Logf("The signature of this backup is missing or wrong, so the file was changed after it was made")
	} else {
		r.Logf("This backup was made with another SECRET_KEY")
	}
	r.Logf("The history is back. Servers and alerts have to be connected again, API keys are gone, and two-step sign-in is off for the accounts in it")
	for _, q := range []string{
		`UPDATE accounts SET totp_enc = NULL, totp_backup = '{}'`,
		`UPDATE webhooks SET enabled = false`,
		`UPDATE servers SET token_enc = '', allow_sign_in = false`,
		`DELETE FROM api_keys`,
		`DELETE FROM settings WHERE key IN ('key-check', 'geo')`,
	} {
		if _, err := tx.Exec(ctx, q); err != nil {
			return err
		}
	}
	if keep == nil { // on the server itself: whoever is there decides
		rows, err := tx.Query(ctx, `SELECT name FROM accounts WHERE role = 'admin' AND NOT disabled ORDER BY id`)
		if err != nil {
			return err
		}
		names, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err == nil && len(names) > 0 {
			r.Logf("Administrators in this backup: %s. Check that you know them all", strings.Join(names, ", "))
		}
		return err
	}
	t, err := tx.Exec(ctx, `UPDATE accounts SET disabled = true WHERE NOT disabled AND NOT (server_id IS NULL AND lower(name) = lower($1))`, keep.Name)
	if err == nil && t.RowsAffected() > 0 {
		r.Logf("%s from this backup switched off. You can switch them on under Settings, Accounts", plural(int(t.RowsAffected()), "other account", "other accounts"))
	}
	return err
}

// RestoreOffline is for the command line.
func (a *App) RestoreOffline(ctx context.Context, path string) error {
	return a.Restore(ctx, &Run{task: "restore", t: a.Tasks}, path, nil)
}

// insertRows only fills the columns that the file knows. Columns that were
// added later get their default.
func insertRows(ctx context.Context, tx pgx.Tx, table string, rows []json.RawMessage) (int, error) {
	var one map[string]json.RawMessage
	if err := json.Unmarshal(rows[0], &one); err != nil {
		return 0, errors.New("the backup file is damaged")
	}
	res, err := tx.Query(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema = current_schema() AND table_name = $1 ORDER BY ordinal_position`, table)
	if err != nil {
		return 0, err
	}
	all, err := pgx.CollectRows(res, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	var cols []string
	for _, c := range all {
		if _, ok := one[c]; ok {
			cols = append(cols, `"`+c+`"`)
		}
	}
	b, _ := json.Marshal(rows)
	list := strings.Join(cols, ", ")
	t, err := tx.Exec(ctx, `INSERT INTO `+table+` (`+list+`) SELECT `+list+` FROM json_populate_recordset(null::`+table+`, $1::json) ON CONFLICT DO NOTHING`, string(b))
	return int(t.RowsAffected()), err
}

// ReadHead looks into a backup without changing anything.
func ReadHead(path string) (at time.Time, version string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	l, err := readLines(f)
	if err != nil {
		return
	}
	h, _, err := l.head()
	return h.At, h.Version, err
}
