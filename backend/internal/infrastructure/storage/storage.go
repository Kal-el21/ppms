// Package storage menyimpan berkas di layanan yang kompatibel dengan S3.
package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/Kal-el21/backend/configs"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type Client struct {
	client     *minio.Client
	bucketName string
	// buatBucket hanya aktif di development. Di production bucket dibuat manual supaya
	// kunci aplikasi cukup punya izin baca, tulis, dan hapus.
	buatBucket bool
}

// ErrNotFound berarti berkas tidak ada di penyimpanan.
var ErrNotFound = errors.New("file not found in storage")

func NewClient(cfg *configs.Config) (*Client, error) {
	client, err := minio.New(cfg.S3Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.S3AccessKey, cfg.S3SecretKey, ""),
		Secure: cfg.S3UseSSL,
		Region: cfg.S3Region,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create storage client: %w", err)
	}

	return &Client{client: client, bucketName: cfg.S3Bucket, buatBucket: cfg.Lokal()}, nil
}

func (c *Client) Upload(ctx context.Context, objectName string, reader io.Reader, size int64, contentType string) error {
	if c.buatBucket {
		if err := c.ensureBucket(ctx); err != nil {
			return err
		}
	}

	_, err := c.client.PutObject(ctx, c.bucketName, objectName, reader, size, minio.PutObjectOptions{
		ContentType: contentType,
	})
	return err
}

func (c *Client) ensureBucket(ctx context.Context) error {
	exists, err := c.client.BucketExists(ctx, c.bucketName)
	if err != nil {
		return fmt.Errorf("failed to check bucket %q: %w", c.bucketName, err)
	}
	if exists {
		return nil
	}

	if err := c.client.MakeBucket(ctx, c.bucketName, minio.MakeBucketOptions{}); err != nil {
		// Another request/process may have created it between BucketExists and MakeBucket.
		exists, checkErr := c.client.BucketExists(ctx, c.bucketName)
		if checkErr == nil && exists {
			return nil
		}
		return fmt.Errorf("failed to create bucket %q: %w", c.bucketName, err)
	}

	return nil
}

// Open membuka berkas untuk dibaca dan mengembalikan ukurannya. Pemanggil wajib menutupnya.
func (c *Client) Open(ctx context.Context, objectName string) (io.ReadCloser, int64, error) {
	obj, err := c.client.GetObject(ctx, c.bucketName, objectName, minio.GetObjectOptions{})
	if err != nil {
		return nil, 0, err
	}
	// GetObject belum menghubungi server; Stat memastikan berkasnya ada sebelum respons dikirim.
	info, err := obj.Stat()
	if err != nil {
		obj.Close()
		if minio.ToErrorResponse(err).Code == "NoSuchKey" {
			return nil, 0, ErrNotFound
		}
		return nil, 0, err
	}
	return obj, info.Size, nil
}

// GetPresignedDownloadURL menghasilkan URL sementara (default 15 menit) untuk download
// langsung dari penyimpanan, menghindari proxy file besar lewat backend Go.
func (c *Client) GetPresignedDownloadURL(ctx context.Context, objectName string) (string, error) {
	url, err := c.client.PresignedGetObject(ctx, c.bucketName, objectName, 15*time.Minute, nil)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}

func (c *Client) Delete(ctx context.Context, objectName string) error {
	return c.client.RemoveObject(ctx, c.bucketName, objectName, minio.RemoveObjectOptions{})
}
