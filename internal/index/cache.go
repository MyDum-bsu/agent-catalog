// Package index ranks public catalog records. SQLite is a disposable accelerator;
// the validated snapshot remains authoritative even when the cache is corrupt.
package index

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json/v2"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/MyDum-bsu/agent-catalog/internal/schema"
	_ "modernc.org/sqlite"
)

const (
	tokenize  = "unicode61 remove_diacritics 0"
	createFTS = "CREATE VIRTUAL TABLE skills USING fts5(id, aliases, tags, summary, body, tokenize='" + tokenize + "')"
)

type Index struct {
	docs     []document
	db       *sql.DB
	revision string
}

type document struct {
	record schema.Record
	fields [5]string
}

// Revision covers the public records and their package digests, including
// listed resources whose contents are intentionally absent from FTS.
func Revision(records []schema.Record) (string, error) {
	raw, err := json.Marshal(records, json.Deterministic(true))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256(raw)), nil
}

func Open(root string, records []schema.Record) (*Index, error) {
	revision, err := Revision(records)
	if err != nil {
		return nil, err
	}
	idx := &Index{revision: revision}
	for _, r := range records {
		idx.docs = append(idx.docs, document{record: r, fields: fields(r)})
	}
	if cache, err := os.UserCacheDir(); err == nil {
		// A read-only checkout and a missing or unwritable cache must work.
		dir := filepath.Join(cache, "agent-catalog", idx.revision)
		if safeCacheDir(root, dir) {
			idx.db = idx.cache(dir)
		}
	}
	return idx, nil
}

// Never create a cache inside the source catalog, including through a
// symlink in an XDG path. A missing directory is safe to create only if
// every existing component is an ordinary directory.
func safeCacheDir(root, dir string) bool {
	rel, err := filepath.Rel(root, dir)
	if err != nil || filepath.IsLocal(rel) {
		return false
	}
	d, err := schema.OpenDir(dir)
	if err != nil {
		return errors.Is(err, os.ErrNotExist)
	}
	d.Close()
	return true
}

func (idx *Index) Close() error {
	if idx.db != nil {
		return idx.db.Close()
	}
	return nil
}

func (idx *Index) cache(dir string) *sql.DB {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil
	}
	key := fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%s:%d:%s:%v", idx.revision, schema.Version, createFTS, phrases)))
	name := filepath.Join(dir, "fts.db")
	if db := idx.validated(name, key); db != nil {
		return db
	}
	file, err := os.CreateTemp(dir, ".fts-*")
	if err != nil {
		return nil
	}
	tmp := file.Name()
	defer os.Remove(tmp)
	if file.Close() != nil || idx.build(tmp, key) != nil {
		return nil
	}
	db := idx.validated(tmp, key)
	if db == nil {
		return nil
	}
	if db.Close() != nil || os.Rename(tmp, name) != nil {
		return nil
	}
	return idx.validated(name, key)
}

func sqlite(name string, readOnly bool) (*sql.DB, error) {
	u := url.URL{Scheme: "file", Path: name}
	if readOnly {
		u.RawQuery = "mode=ro&immutable=1"
	}
	db, err := sql.Open("sqlite", u.String())
	if err == nil {
		db.SetMaxOpenConns(1)
	}
	return db, err
}

func (idx *Index) validated(name, key string) *sql.DB {
	info, err := os.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil
	}
	db, err := sqlite(name, true)
	if err != nil {
		return nil
	}
	var status, got string
	if db.QueryRow("PRAGMA integrity_check").Scan(&status) != nil || status != "ok" ||
		db.QueryRow("SELECT fingerprint FROM metadata").Scan(&got) != nil || got != key ||
		!idx.matches(db) {
		db.Close()
		return nil
	}
	return db
}

// A valid SQLite file can still have a stale or edited FTS row. Check
// the entire projection and row IDs before trusting the MATCH results.
func (idx *Index) matches(db *sql.DB) bool {
	rows, err := db.Query("SELECT rowid,id,aliases,tags,summary,body FROM skills ORDER BY rowid")
	if err != nil {
		return false
	}
	defer rows.Close()
	for i, d := range idx.docs {
		if d.record.Discovery == "explicit" {
			continue
		}
		var id int
		var f [5]string
		if !rows.Next() || rows.Scan(&id, &f[0], &f[1], &f[2], &f[3], &f[4]) != nil ||
			id != i+1 || f != d.fields {
			return false
		}
	}
	return !rows.Next() && rows.Err() == nil
}

func (idx *Index) build(name, key string) (err error) {
	db, err := sqlite(name, false)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, db.Close()) }()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(createFTS); err != nil {
		return err
	}
	if _, err := tx.Exec("CREATE TABLE metadata(fingerprint TEXT NOT NULL)"); err != nil {
		return err
	}
	if _, err := tx.Exec("INSERT INTO metadata VALUES (?)", key); err != nil {
		return err
	}
	for i, d := range idx.docs {
		if d.record.Discovery == "explicit" {
			continue
		}
		f := d.fields
		if _, err := tx.Exec("INSERT INTO skills(rowid,id,aliases,tags,summary,body) VALUES(?,?,?,?,?,?)", i+1, f[0], f[1], f[2], f[3], f[4]); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("INSERT INTO skills(skills) VALUES ('integrity-check')"); err != nil {
		return err
	}
	return tx.Commit()
}
