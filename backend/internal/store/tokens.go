package store

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

type AccessToken struct {
	ID        int64     `json:"id"`
	Label     string    `json:"label"`
	CreatedAt time.Time `json:"createdAt"`
	ExpiresAt *time.Time `json:"expiresAt,omitempty"`
}

func (s *Store) ListAccessTokens() ([]AccessToken, error) {
	rows, err := s.DB.Query(`
		SELECT id, label, created_at, expires_at FROM access_tokens ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AccessToken
	for rows.Next() {
		var t AccessToken
		var c, ex sql.NullString
		if err := rows.Scan(&t.ID, &t.Label, &c, &ex); err != nil {
			return nil, err
		}
		t.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", c.String, time.UTC)
		if ex.Valid && ex.String != "" {
			et, err := time.ParseInLocation("2006-01-02 15:04:05", ex.String, time.UTC)
			if err == nil {
				t.ExpiresAt = &et
			}
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) CreateAccessToken(label string, expiresAt *time.Time) (rawToken string, id int64, err error) {
	buf := make([]byte, 32)
	if _, e := rand.Read(buf); e != nil {
		return "", 0, e
	}
	raw := "san_" + hex.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	var exArg any
	if expiresAt != nil {
		exArg = expiresAt.UTC().Format("2006-01-02 15:04:05")
	}
	res, err := s.DB.Exec(`
		INSERT INTO access_tokens (token_hash, label, expires_at)
		VALUES (?, ?, ?)`,
		sum[:], label, exArg)
	if err != nil {
		return "", 0, err
	}
	id, err = res.LastInsertId()
	if err != nil {
		return "", 0, err
	}
	return raw, id, nil
}

func (s *Store) DeleteAccessToken(id int64) error {
	r, err := s.DB.Exec(`DELETE FROM access_tokens WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (s *Store) ValidateAccessToken(raw string) (bool, error) {
	if raw == "" {
		return false, errors.New("missing token")
	}
	sum := sha256.Sum256([]byte(raw))
	var id int64
	err := s.DB.QueryRow(`
		SELECT id FROM access_tokens
		WHERE token_hash = ? AND (expires_at IS NULL OR datetime(expires_at) > datetime('now'))`,
		sum[:]).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
