package store

import (
	"database/sql"
	"errors"
	"time"
)

type Issue struct {
	ID        int64     `json:"id"`
	RepoID    int64     `json:"repoId"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func (s *Store) ListIssues(repoID int64) ([]Issue, error) {
	var rows *sql.Rows
	var err error
	if repoID > 0 {
		rows, err = s.DB.Query(`
			SELECT id, repo_id, title, body, status, created_at, updated_at
			FROM issues WHERE repo_id = ? ORDER BY updated_at DESC`, repoID)
	} else {
		rows, err = s.DB.Query(`
			SELECT id, repo_id, title, body, status, created_at, updated_at
			FROM issues ORDER BY updated_at DESC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanIssues(rows)
}

func scanIssues(rows *sql.Rows) ([]Issue, error) {
	var out []Issue
	for rows.Next() {
		var i Issue
		var c, u string
		if err := rows.Scan(&i.ID, &i.RepoID, &i.Title, &i.Body, &i.Status, &c, &u); err != nil {
			return nil, err
		}
		i.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", c, time.UTC)
		i.UpdatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", u, time.UTC)
		out = append(out, i)
	}
	return out, rows.Err()
}

func (s *Store) CreateIssue(repoID int64, title, body string) (int64, error) {
	res, err := s.DB.Exec(`
		INSERT INTO issues (repo_id, title, body) VALUES (?, ?, ?)`,
		repoID, title, body)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateIssue(id int64, title, body, status string) error {
	r, err := s.DB.Exec(`
		UPDATE issues SET title = COALESCE(NULLIF(?, ''), title),
			body = COALESCE(NULLIF(?, ''), body),
			status = COALESCE(NULLIF(?, ''), status),
			updated_at = datetime('now')
		WHERE id = ?`,
		title, body, status, id)
	if err != nil {
		return err
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) GetIssue(id int64) (Issue, error) {
	var i Issue
	var c, u string
	err := s.DB.QueryRow(`
		SELECT id, repo_id, title, body, status, created_at, updated_at
		FROM issues WHERE id = ?`, id).Scan(
		&i.ID, &i.RepoID, &i.Title, &i.Body, &i.Status, &c, &u)
	if errors.Is(err, sql.ErrNoRows) {
		return i, err
	}
	if err != nil {
		return i, err
	}
	i.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", c, time.UTC)
	i.UpdatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", u, time.UTC)
	return i, nil
}
