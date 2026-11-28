package media

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/minio/minio-go/v7"
	"vaghty.com/barbers/internal/identity"
)

func (s Store) CopyLegacy(ctx context.Context) (int64, error) {
	var copied int64
	cursor := ""
	for {
		var id, mime string
		var data []byte
		err := s.DB.QueryRow(ctx, `SELECT id,mime,data FROM shop_media
			WHERE object_key IS NULL AND id>$1 ORDER BY id LIMIT 1`, cursor).Scan(&id, &mime, &data)
		if errors.Is(err, pgx.ErrNoRows) {
			return copied, nil
		}
		if err != nil {
			return copied, err
		}
		cursor = id
		checksum := digest(data)
		key := objectPrefix + strings.ToLower(identity.NewID("copy")) + "/" + checksum
		if err = s.Objects.put(ctx, key, mime, data); err != nil {
			return copied, fmt.Errorf("copy %s: %w", id, err)
		}
		if _, err = s.Objects.verified(ctx, key, checksum, int64(len(data))); err != nil {
			return copied, fmt.Errorf("verify copy %s: %w", id, err)
		}
		tag, err := s.DB.Exec(ctx, `UPDATE shop_media SET object_key=$2,object_size=$3,object_sha256=$4
			WHERE id=$1 AND object_key IS NULL`, id, key, len(data), checksum)
		if err != nil {
			return copied, err
		}
		copied += tag.RowsAffected()
	}
}

type Inventory struct {
	Files       int64 `json:"files"`
	ObjectOnly  int64 `json:"object_only"`
	LegacyOnly  int64 `json:"legacy_only"`
	LegacyBytes int64 `json:"legacy_bytes"`
	ObjectBytes int64 `json:"object_bytes"`
}

func (s Store) Verify(ctx context.Context) (Inventory, error) {
	var result Inventory
	rows, err := s.DB.Query(ctx, `SELECT id,COALESCE(object_key,''),COALESCE(object_sha256,''),
		COALESCE(object_size,0),COALESCE(octet_length(data),-1) FROM shop_media ORDER BY id`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var id, key, checksum string
		var size, legacySize int64
		if err = rows.Scan(&id, &key, &checksum, &size, &legacySize); err != nil {
			return result, err
		}
		result.Files++
		if legacySize >= 0 {
			result.LegacyBytes += legacySize
		}
		if key == "" {
			result.LegacyOnly++
			continue
		}
		if _, err = s.Objects.verified(ctx, key, checksum, size); err != nil {
			return result, fmt.Errorf("verify %s: %w", id, err)
		}
		result.ObjectBytes += size
		if legacySize < 0 {
			result.ObjectOnly++
		}
	}
	return result, rows.Err()
}

func (s Store) PruneLegacy(ctx context.Context) (int64, error) {
	inventory, err := s.Verify(ctx)
	if err != nil {
		return 0, err
	}
	if inventory.LegacyOnly != 0 {
		return 0, errors.New("legacy-only files remain, run media copy first")
	}
	tag, err := s.DB.Exec(ctx, `UPDATE shop_media SET data=NULL WHERE object_key IS NOT NULL AND data IS NOT NULL`)
	return tag.RowsAffected(), err
}

var objectPath = regexp.MustCompile(`^provider/v1/[a-z0-9_-]+/[a-f0-9]{64}$`)

func (o *Objects) verified(ctx context.Context, key, checksum string, size int64) ([]byte, error) {
	if !objectPath.MatchString(key) || path.Base(key) != checksum {
		return nil, errors.New("invalid media object key")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	body, err := o.Open(ctx, key, -1, -1)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, MaxUpload+1))
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || len(data) > MaxUpload || (size >= 0 && int64(len(data)) != size) || digest(data) != checksum {
		return nil, errors.New("media object checksum or size mismatch")
	}
	return data, nil
}

// Export includes retained deletions so a database dump taken just before this
// archive can still be restored if a shop deleted media between the two reads.
func (s Store) Export(ctx context.Context, output io.Writer) error {
	rows, err := s.DB.Query(ctx, `SELECT object_key FROM shop_media WHERE object_key IS NOT NULL
		UNION ALL SELECT object_key FROM shop_media_object_deletions`)
	if err != nil {
		return err
	}
	defer rows.Close()
	tw := tar.NewWriter(output)
	for rows.Next() {
		var key string
		if err = rows.Scan(&key); err != nil {
			return err
		}
		data, err := s.Objects.verified(ctx, key, path.Base(key), -1)
		if err != nil {
			return fmt.Errorf("export %s: %w", key, err)
		}
		if err = tw.WriteHeader(&tar.Header{Name: key, Mode: 0600, Size: int64(len(data))}); err != nil {
			return err
		}
		if _, err = tw.Write(data); err != nil {
			return err
		}
	}
	if err = rows.Err(); err != nil {
		return err
	}
	return tw.Close()
}

func (o *Objects) Import(ctx context.Context, input io.Reader) (int64, error) {
	tr := tar.NewReader(input)
	var restored int64
	for {
		entry, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return restored, nil
		}
		if err != nil {
			return restored, err
		}
		if entry.Typeflag != tar.TypeReg || entry.Size < 1 || entry.Size > MaxUpload || !objectPath.MatchString(entry.Name) {
			return restored, errors.New("invalid media archive entry")
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			return restored, err
		}
		mime := http.DetectContentType(data)
		if mime != "image/jpeg" && mime != "image/png" && mime != "video/mp4" || digest(data) != path.Base(entry.Name) {
			return restored, errors.New("invalid media archive content")
		}
		if err = o.put(ctx, entry.Name, mime, data); err != nil {
			return restored, err
		}
		restored++
	}
}

// Run under the same deploy lock as backups and restores. Keys are immutable
// and unique to each upload attempt. Their minimum age exceeds any upload.
func (s Store) Collect(ctx context.Context) (int64, error) {
	var removed int64
	for {
		var key string
		err := s.DB.QueryRow(ctx, `SELECT object_key FROM shop_media_object_deletions
			WHERE delete_after<=clock_timestamp() ORDER BY delete_after,object_key LIMIT 1`).Scan(&key)
		if errors.Is(err, pgx.ErrNoRows) {
			break
		}
		if err != nil {
			return removed, err
		}
		if err = s.Objects.client.RemoveObject(ctx, s.Objects.bucket, key, minio.RemoveObjectOptions{}); err != nil {
			return removed, err
		}
		if _, err = s.DB.Exec(ctx, `DELETE FROM shop_media_object_deletions WHERE object_key=$1`, key); err != nil {
			return removed, err
		}
		removed++
	}

	cutoff := time.Now().Add(-7 * 24 * time.Hour)
	for obj := range s.Objects.client.Client.ListObjects(ctx, s.Objects.bucket, minio.ListObjectsOptions{Prefix: objectPrefix, Recursive: true}) {
		if obj.Err != nil {
			return removed, obj.Err
		}
		if !objectPath.MatchString(obj.Key) || !obj.LastModified.Before(cutoff) {
			continue
		}
		var keep bool
		err := s.DB.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM shop_media WHERE object_key=$1)
			OR EXISTS(SELECT 1 FROM shop_media_object_deletions WHERE object_key=$1)`, obj.Key).Scan(&keep)
		if err != nil {
			return removed, err
		}
		if keep {
			continue
		}
		if err = s.Objects.client.RemoveObject(ctx, s.Objects.bucket, obj.Key, minio.RemoveObjectOptions{}); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}

func (o *Objects) VerifyBucket(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return o.Check(ctx)
}
