package media

import (
	"bytes"
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/minio/minio-go/v7/pkg/s3utils"
)

const objectPrefix = "provider/v1/"

var ErrStorage = errors.New("media.storage_unavailable")

type Objects struct {
	client *minio.Core
	bucket string
}

func ObjectsFromEnv() (*Objects, bool, error) {
	endpoint, bucket := os.Getenv("MEDIA_S3_ENDPOINT"), os.Getenv("MEDIA_S3_BUCKET")
	secretFile := os.Getenv("MEDIA_S3_CREDENTIALS_FILE")
	write := os.Getenv("MEDIA_OBJECT_WRITES")
	if write != "" && write != "0" && write != "1" {
		return nil, false, errors.New("MEDIA_OBJECT_WRITES must be 0 or 1")
	}
	if endpoint == "" && bucket == "" && secretFile == "" && write != "1" {
		return nil, false, nil
	}
	u, err := url.Parse(endpoint)
	if err != nil || u.Hostname() == "" || u.Path != "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" ||
		(u.Scheme != "http" && u.Scheme != "https") || s3utils.CheckValidBucketNameStrict(bucket) != nil || secretFile == "" {
		return nil, false, errors.New("invalid media S3 endpoint, bucket or credential file configuration")
	}
	raw, err := os.ReadFile(secretFile)
	if err != nil {
		return nil, false, fmt.Errorf("read media S3 credentials: %w", err)
	}
	access, secret, ok := strings.Cut(strings.TrimSpace(string(raw)), "\n")
	if !ok || len(access) < 3 || len(secret) < 8 || strings.ContainsAny(access+secret, " \t\r\n") {
		return nil, false, errors.New("media S3 credentials must contain an access key and secret on two lines")
	}
	objects, err := NewObjects(u.Host, u.Scheme == "https", bucket, access, secret)
	return objects, write == "1", err
}

func NewObjects(endpoint string, secure bool, bucket, access, secret string) (*Objects, error) {
	transport, err := minio.DefaultTransport(secure)
	if err != nil {
		return nil, err
	}
	transport.Proxy = nil
	transport.DialContext = (&net.Dialer{Timeout: 2 * time.Second, KeepAlive: 30 * time.Second}).DialContext
	transport.ResponseHeaderTimeout = 5 * time.Second
	transport.MaxIdleConnsPerHost = 16
	client, err := minio.NewCore(endpoint, &minio.Options{
		Creds: credentials.NewStaticV4(access, secret, ""), Secure: secure, Region: "us-east-1",
		BucketLookup: minio.BucketLookupPath, Transport: transport, MaxRetries: 2,
	})
	if err != nil {
		return nil, err
	}
	return &Objects{client: client, bucket: bucket}, nil
}

func (o *Objects) put(ctx context.Context, key, mime string, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	rawMD5 := md5.Sum(data) // S3 checks the Content-MD5 header against the received bytes.
	_, err := o.client.PutObject(ctx, o.bucket, key, bytes.NewReader(data), int64(len(data)),
		base64.StdEncoding.EncodeToString(rawMD5[:]), digest(data), minio.PutObjectOptions{ContentType: mime})
	return err
}

// Open starts the S3 GET immediately so missing objects fail before HTTP headers are written.
func (o *Objects) Open(ctx context.Context, key string, start, end int64) (io.ReadCloser, error) {
	options := minio.GetObjectOptions{}
	if start >= 0 {
		if err := options.SetRange(start, end); err != nil {
			return nil, err
		}
	}
	body, _, headers, err := o.client.GetObject(ctx, o.bucket, key, options)
	if err != nil {
		return nil, err
	}
	if start >= 0 && headers.Get("Content-Range") == "" {
		body.Close()
		return nil, errors.New("object store did not honor the byte range")
	}
	return body, nil
}

func (o *Objects) Check(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, o.client.EndpointURL().String()+"/minio/health/ready", nil)
	if err != nil {
		return err
	}
	// The deployment healthcheck uses the same private listener and requires no credentials.
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ErrStorage
	}
	return nil
}

func digest(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
