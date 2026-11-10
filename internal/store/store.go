package store

import (
	"database/sql"
	"encoding/json"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
)

type Store struct{ DB *sql.DB }

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "devicehub.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, q := range []string{"PRAGMA journal_mode=WAL", "PRAGMA busy_timeout=5000", `CREATE TABLE IF NOT EXISTS records (kind TEXT NOT NULL,id TEXT NOT NULL,payload BLOB NOT NULL,PRIMARY KEY(kind,id))`, `CREATE TABLE IF NOT EXISTS credentials (id TEXT PRIMARY KEY,hash TEXT NOT NULL)`, `CREATE TABLE IF NOT EXISTS logs (task_id TEXT NOT NULL,attempt INTEGER NOT NULL,pos INTEGER NOT NULL,data BLOB NOT NULL,PRIMARY KEY(task_id,attempt,pos))`} {
		if _, err = db.Exec(q); err != nil {
			db.Close()
			return nil, err
		}
	}
	return &Store{db}, nil
}
func (s *Store) Put(kind, id string, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	_, e = s.DB.Exec("INSERT INTO records(kind,id,payload) VALUES(?,?,?) ON CONFLICT(kind,id) DO UPDATE SET payload=excluded.payload", kind, id, b)
	return e
}
func (s *Store) Load(kind string, out any) error {
	rows, e := s.DB.Query("SELECT payload FROM records WHERE kind=? ORDER BY id", kind)
	if e != nil {
		return e
	}
	defer rows.Close()
	all := []json.RawMessage{}
	for rows.Next() {
		var b []byte
		if e = rows.Scan(&b); e != nil {
			return e
		}
		all = append(all, json.RawMessage(b))
	}
	if e = rows.Err(); e != nil {
		return e
	}
	b, e := json.Marshal(all)
	if e != nil {
		return e
	}
	return json.Unmarshal(b, out)
}
func (s *Store) SetCredential(id, hash string) error {
	_, e := s.DB.Exec("INSERT INTO credentials(id,hash) VALUES(?,?) ON CONFLICT(id) DO UPDATE SET hash=excluded.hash", id, hash)
	return e
}
func (s *Store) Credential(id string) string {
	var h string
	_ = s.DB.QueryRow("SELECT hash FROM credentials WHERE id=?", id).Scan(&h)
	return h
}
func (s *Store) AppendLog(id string, attempt int, pos int64, b []byte) error {
	_, e := s.DB.Exec("INSERT INTO logs(task_id,attempt,pos,data) VALUES(?,?,?,?)", id, attempt, pos, b)
	return e
}
func (s *Store) LogSize(id string, attempt int) int64 {
	var n int64
	_ = s.DB.QueryRow("SELECT COALESCE(MAX(pos+length(data)),0) FROM logs WHERE task_id=? AND attempt=?", id, attempt).Scan(&n)
	return n
}
func (s *Store) Logs(id string, attempt int, offset int64) ([]byte, int64, error) {
	rows, e := s.DB.Query("SELECT pos,data FROM logs WHERE task_id=? AND attempt=? AND pos+length(data)>? ORDER BY pos", id, attempt, offset)
	if e != nil {
		return nil, offset, e
	}
	defer rows.Close()
	var out []byte
	next := offset
	for rows.Next() {
		var pos int64
		var b []byte
		if e = rows.Scan(&pos, &b); e != nil {
			return nil, offset, e
		}
		if offset > pos {
			b = b[offset-pos:]
		}
		out = append(out, b...)
		next = pos + int64(len(b))
		if offset > pos {
			next = offset + int64(len(b))
		}
		if len(out) >= 128*1024 {
			break
		}
	}
	return out, next, rows.Err()
}
