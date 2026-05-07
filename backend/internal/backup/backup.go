package backup

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/sanctuary/sanctuary/backend/internal/cryptoenc"
	"github.com/sanctuary/sanctuary/backend/internal/store"
)

func RunBackup(ctx context.Context, st *store.Store, dataDir string, jobID, providerID int64, passphrase string) {
	go func() {
		if err := runBackup(ctx, st, dataDir, jobID, providerID, passphrase); err != nil {
			_ = st.UpdateBackupJob(jobID, "failed", "", err.Error())
		}
	}()
}

func runBackup(ctx context.Context, st *store.Store, dataDir string, jobID, providerID int64, passphrase string) error {
	if err := st.UpdateBackupJob(jobID, "running", "", ""); err != nil {
		return err
	}
	p, blob, err := st.GetStorageProvider(providerID)
	if err != nil {
		return err
	}
	secret, err := st.DecryptProviderSecret(blob)
	if err != nil {
		return err
	}
	sec := p.UseSSL
	ep := strings.TrimPrefix(strings.TrimPrefix(p.Endpoint, "https://"), "http://")
	cli, err := minio.New(ep, &minio.Options{
		Creds:  credentials.NewStaticV4(p.AccessKeyID, secret, ""),
		Secure: sec,
		Region: p.Region,
	})
	if err != nil {
		return err
	}
	var gzBuf bytes.Buffer
	gz := gzip.NewWriter(&gzBuf)
	tw := tar.NewWriter(gz)
	base := filepath.Clean(dataDir)
	err = filepath.Walk(base, func(path string, info os.FileInfo, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if info.IsDir() {
			return nil
		}
		if strings.Contains(path, "/.git/") && strings.HasSuffix(info.Name(), ".lock") {
			return nil
		}
		rel, err := filepath.Rel(base, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		hdr, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		hdr.Name = filepath.ToSlash(rel)
		if err := tw.WriteHeader(hdr); err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		if _, err := io.Copy(tw, f); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	})
	if err != nil {
		tw.Close()
		gz.Close()
		return err
	}
	if err := tw.Close(); err != nil {
		gz.Close()
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	key := cryptoenc.KeyFromPassphrase(passphrase)
	enc, err := cryptoenc.Encrypt(key, gzBuf.Bytes())
	if err != nil {
		return err
	}
	objectKey := fmt.Sprintf("sanctuary/backups/%s.enc", time.Now().UTC().Format("20060102-150405"))
	_, err = cli.PutObject(ctx, p.Bucket, objectKey, bytes.NewReader(enc), int64(len(enc)), minio.PutObjectOptions{ContentType: "application/octet-stream"})
	if err != nil {
		return err
	}
	return st.UpdateBackupJob(jobID, "done", objectKey, "")
}

func RunRestore(ctx context.Context, st *store.Store, dataDir string, providerID int64, objectKey, passphrase string, extractDir string) error {
	p, blob, err := st.GetStorageProvider(providerID)
	if err != nil {
		return err
	}
	secret, err := st.DecryptProviderSecret(blob)
	if err != nil {
		return err
	}
	sec := p.UseSSL
	ep := strings.TrimPrefix(strings.TrimPrefix(p.Endpoint, "https://"), "http://")
	cli, err := minio.New(ep, &minio.Options{
		Creds:  credentials.NewStaticV4(p.AccessKeyID, secret, ""),
		Secure: sec,
		Region: p.Region,
	})
	if err != nil {
		return err
	}
	obj, err := cli.GetObject(ctx, p.Bucket, objectKey, minio.GetObjectOptions{})
	if err != nil {
		return err
	}
	defer obj.Close()
	cipherData, err := io.ReadAll(obj)
	if err != nil {
		return err
	}
	plain, err := cryptoenc.Decrypt(cryptoenc.KeyFromPassphrase(passphrase), cipherData)
	if err != nil {
		return err
	}
	gzr, err := gzip.NewReader(bytes.NewReader(plain))
	if err != nil {
		return err
	}
	defer gzr.Close()
	tr := tar.NewReader(gzr)
	if extractDir == "" {
		extractDir = filepath.Join(dataDir, "restore", time.Now().UTC().Format("20060102-150405"))
	}
	if err := os.MkdirAll(extractDir, 0o755); err != nil {
		return err
	}
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		target := filepath.Join(extractDir, filepath.FromSlash(hdr.Name))
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, os.FileMode(hdr.Mode)); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			f, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, os.FileMode(hdr.Mode))
			if err != nil {
				return err
			}
			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				return err
			}
			if err := f.Close(); err != nil {
				return err
			}
		}
	}
	return nil
}
