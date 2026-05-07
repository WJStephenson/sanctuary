package store

import (
	"database/sql"
	"errors"
	"time"
)

type Repository struct {
	ID         int64     `json:"id"`
	Path       string    `json:"path"`
	Name       string    `json:"name"`
	IsManaged  bool      `json:"isManaged"`
	HeadHash   string    `json:"headHash,omitempty"`
	IndexedAt  time.Time `json:"indexedAt,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
}

func (s *Store) UpsertRepository(path, name string, isManaged bool, headHash string) (int64, error) {
	var head sql.NullString
	if headHash != "" {
		head.String = headHash
		head.Valid = true
	}
	res, err := s.DB.Exec(`
		INSERT INTO repositories (path, name, is_managed, head_hash, indexed_at)
		VALUES (?, ?, ?, ?, datetime('now'))
		ON CONFLICT(path) DO UPDATE SET
			name = excluded.name,
			is_managed = excluded.is_managed,
			head_hash = excluded.head_hash,
			indexed_at = datetime('now')
	`, path, name, boolInt(isManaged), head)
	if err != nil {
		return 0, err
	}
	_ = res
	var rid int64
	err = s.DB.QueryRow(`SELECT id FROM repositories WHERE path = ?`, path).Scan(&rid)
	return rid, err
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func (s *Store) ListRepositories() ([]Repository, error) {
	rows, err := s.DB.Query(`
		SELECT id, path, name, is_managed, head_hash, indexed_at, created_at
		FROM repositories ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Repository
	for rows.Next() {
		var r Repository
		var indexed sql.NullString
		var head sql.NullString
		var created string
		var im int
		if err := rows.Scan(&r.ID, &r.Path, &r.Name, &im, &head, &indexed, &created); err != nil {
			return nil, err
		}
		r.IsManaged = im != 0
		if head.Valid {
			r.HeadHash = head.String
		}
		if indexed.Valid {
			r.IndexedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", indexed.String, time.UTC)
		}
		r.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", created, time.UTC)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) GetRepository(id int64) (Repository, error) {
	var r Repository
	var indexed sql.NullString
	var head sql.NullString
	var created string
	var im int
	err := s.DB.QueryRow(`
		SELECT id, path, name, is_managed, head_hash, indexed_at, created_at
		FROM repositories WHERE id = ?`, id).Scan(
		&r.ID, &r.Path, &r.Name, &im, &head, &indexed, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return r, err
	}
	if err != nil {
		return r, err
	}
	r.IsManaged = im != 0
	if head.Valid {
		r.HeadHash = head.String
	}
	if indexed.Valid {
		r.IndexedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", indexed.String, time.UTC)
	}
	r.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", created, time.UTC)
	return r, nil
}

func (s *Store) DeleteRepository(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM repositories WHERE id = ?`, id)
	return err
}
