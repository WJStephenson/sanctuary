package store

import (
	"database/sql"
	"errors"
	"os"
	"time"

	"github.com/sanctuary/sanctuary/backend/internal/cryptoenc"
)

type StorageProvider struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	ProviderType string   `json:"providerType"`
	Endpoint    string    `json:"endpoint"`
	Bucket      string    `json:"bucket"`
	Region      string    `json:"region"`
	AccessKeyID string    `json:"accessKeyId"`
	UseSSL      bool      `json:"useSsl"`
	CreatedAt   time.Time `json:"createdAt"`
}

func masterKey() ([]byte, error) {
	m := os.Getenv("SANCTUARY_MASTER_KEY")
	if m != "" {
		s := cryptoenc.KeyFromPassphrase(m)
		return s, nil
	}
	f := os.Getenv("SANCTUARY_MASTER_KEY_FILE")
	if f != "" {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		s := cryptoenc.KeyFromPassphrase(string(b))
		return s, nil
	}
	pass := os.Getenv("SANCTUARY_SECRET")
	if pass == "" {
		return nil, errors.New("SANCTUARY_MASTER_KEY, SANCTUARY_MASTER_KEY_FILE, or SANCTUARY_SECRET must be set to store cloud credentials")
	}
	s := cryptoenc.KeyFromPassphrase(pass)
	return s, nil
}

func (s *Store) CreateStorageProvider(name, providerType, endpoint, bucket, region, accessKeyID, secretAccessKey string, useSSL bool) (int64, error) {
	key, err := masterKey()
	if err != nil {
		return 0, err
	}
	sec, err := cryptoenc.Encrypt(key, []byte(secretAccessKey))
	if err != nil {
		return 0, err
	}
	res, err := s.DB.Exec(`
		INSERT INTO storage_providers (name, provider_type, endpoint, bucket, region, access_key_id, secret_cipher, use_ssl)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		name, providerType, endpoint, bucket, region, accessKeyID, sec, boolInt(useSSL))
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) ListStorageProviders() ([]StorageProvider, error) {
	rows, err := s.DB.Query(`
		SELECT id, name, provider_type, endpoint, bucket, region, access_key_id, use_ssl, created_at
		FROM storage_providers ORDER BY name COLLATE NOCASE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []StorageProvider
	for rows.Next() {
		var p StorageProvider
		var ssl int
		var c string
		if err := rows.Scan(&p.ID, &p.Name, &p.ProviderType, &p.Endpoint, &p.Bucket, &p.Region, &p.AccessKeyID, &ssl, &c); err != nil {
			return nil, err
		}
		p.UseSSL = ssl != 0
		p.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", c, time.UTC)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetStorageProvider(id int64) (StorageProvider, []byte, error) {
	var p StorageProvider
	var sec []byte
	var ssl int
	var c string
	err := s.DB.QueryRow(`
		SELECT id, name, provider_type, endpoint, bucket, region, access_key_id, secret_cipher, use_ssl, created_at
		FROM storage_providers WHERE id = ?`, id).Scan(
		&p.ID, &p.Name, &p.ProviderType, &p.Endpoint, &p.Bucket, &p.Region, &p.AccessKeyID, &sec, &ssl, &c)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil, err
	}
	if err != nil {
		return p, nil, err
	}
	p.UseSSL = ssl != 0
	p.CreatedAt, _ = time.ParseInLocation("2006-01-02 15:04:05", c, time.UTC)
	return p, sec, nil
}

func (s *Store) DecryptProviderSecret(cipherBlob []byte) (string, error) {
	key, err := masterKey()
	if err != nil {
		return "", err
	}
	plain, err := cryptoenc.Decrypt(key, cipherBlob)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func (s *Store) DeleteStorageProvider(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM storage_providers WHERE id = ?`, id)
	return err
}
