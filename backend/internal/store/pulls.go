package store

import (
	"database/sql"
	"errors"
	"time"
)

type PullRequest struct {
	ID            int64     `json:"id"`
	RepoID        int64     `json:"repoId"`
	Title         string    `json:"title"`
	Body          string    `json:"body"`
	Status        string    `json:"status"`
	SourceBranch  string    `json:"sourceBranch"`
	TargetBranch  string    `json:"targetBranch"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func (s *Store) ListPullRequests(repoID int64) ([]PullRequest, error) {
	var rows *sql.Rows
	var err error
	if repoID > 0 {
		rows, err = s.DB.Query(`
			SELECT id, repo_id, title, body, status, source_branch, target_branch, created_at, updated_at
			FROM pull_requests WHERE repo_id = ? ORDER BY updated_at DESC`, repoID)
	} else {
		rows, err = s.DB.Query(`
			SELECT id, repo_id, title, body, status, source_branch, target_branch, created_at, updated_at
			FROM pull_requests ORDER BY updated_at DESC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PullRequest
	for rows.Next() {
		var p PullRequest
		var c, u string
		if err := rows.Scan(&p.ID, &p.RepoID, &p.Title, &p.Body, &p.Status, &p.SourceBranch, &p.TargetBranch, &c, &u); err != nil {
			return nil, err
		}
		p.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", c, time.UTC)
		p.UpdatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", u, time.UTC)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) CreatePullRequest(repoID int64, title, body, sourceBranch, targetBranch string) (int64, error) {
	if targetBranch == "" {
		targetBranch = "main"
	}
	res, err := s.DB.Exec(`
		INSERT INTO pull_requests (repo_id, title, body, source_branch, target_branch)
		VALUES (?, ?, ?, ?, ?)`,
		repoID, title, body, sourceBranch, targetBranch)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdatePullRequest(id int64, title, body, status string) error {
	r, err := s.DB.Exec(`
		UPDATE pull_requests SET title = COALESCE(NULLIF(?, ''), title),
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

func (s *Store) GetPullRequest(id int64) (PullRequest, error) {
	var p PullRequest
	var c, u string
	err := s.DB.QueryRow(`
		SELECT id, repo_id, title, body, status, source_branch, target_branch, created_at, updated_at
		FROM pull_requests WHERE id = ?`, id).Scan(
		&p.ID, &p.RepoID, &p.Title, &p.Body, &p.Status, &p.SourceBranch, &p.TargetBranch, &c, &u)
	if errors.Is(err, sql.ErrNoRows) {
		return p, err
	}
	if err != nil {
		return p, err
	}
	p.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", c, time.UTC)
	p.UpdatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", u, time.UTC)
	return p, nil
}
