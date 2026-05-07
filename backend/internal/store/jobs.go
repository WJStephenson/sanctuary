package store

import (
	"database/sql"
	"time"
)

type BackupJob struct {
	ID           int64      `json:"id"`
	ProviderID   *int64     `json:"providerId,omitempty"`
	ObjectKey    string     `json:"objectKey,omitempty"`
	Status       string     `json:"status"`
	ErrorMessage string     `json:"errorMessage,omitempty"`
	StartedAt    *time.Time `json:"startedAt,omitempty"`
	FinishedAt   *time.Time `json:"finishedAt,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
}

func (s *Store) CreateBackupJob(providerID int64) (int64, error) {
	res, err := s.DB.Exec(`
		INSERT INTO backup_jobs (provider_id, status) VALUES (?, 'pending')`, providerID)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateBackupJob(id int64, status, objectKey, errMsg string) error {
	now := time.Now().UTC().Format("2006-01-02 15:04:05")
	switch status {
	case "running":
		_, err := s.DB.Exec(`
			UPDATE backup_jobs SET status = ?, error_message = NULL, started_at = ? WHERE id = ?`,
			status, now, id)
		return err
	case "failed":
		_, err := s.DB.Exec(`
			UPDATE backup_jobs SET status = ?, error_message = ?, finished_at = ? WHERE id = ?`,
			status, errMsg, now, id)
		return err
	case "done":
		_, err := s.DB.Exec(`
			UPDATE backup_jobs SET status = ?, object_key = COALESCE(NULLIF(?, ''), object_key),
			error_message = NULL, finished_at = ? WHERE id = ?`,
			status, objectKey, now, id)
		return err
	default:
		_, err := s.DB.Exec(`UPDATE backup_jobs SET status = ? WHERE id = ?`, status, id)
		return err
	}
}

func (s *Store) ListBackupJobs(limit int) ([]BackupJob, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.DB.Query(`
		SELECT id, provider_id, object_key, status, error_message, started_at, finished_at, created_at
		FROM backup_jobs ORDER BY id DESC LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanJobs(rows)
}

func scanJobs(rows *sql.Rows) ([]BackupJob, error) {
	var out []BackupJob
	for rows.Next() {
		var j BackupJob
		var pid sql.NullInt64
		var key, emsg, st, fin sql.NullString
		var cr string
		if err := rows.Scan(&j.ID, &pid, &key, &j.Status, &emsg, &st, &fin, &cr); err != nil {
			return nil, err
		}
		if pid.Valid {
			v := pid.Int64
			j.ProviderID = &v
		}
		if key.Valid {
			j.ObjectKey = key.String
		}
		if emsg.Valid {
			j.ErrorMessage = emsg.String
		}
		if st.Valid {
			t, _ := time.ParseInLocation("2006-01-02 15:04:05", st.String, time.UTC)
			j.StartedAt = &t
		}
		if fin.Valid {
			t, _ := time.ParseInLocation("2006-01-02 15:04:05", fin.String, time.UTC)
			j.FinishedAt = &t
		}
		j.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", cr, time.UTC)
		out = append(out, j)
	}
	return out, rows.Err()
}
