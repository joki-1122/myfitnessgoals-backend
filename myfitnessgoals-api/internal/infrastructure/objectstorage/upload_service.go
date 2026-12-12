package objectstorage

import (
	"bytes"
	"context"
	"fmt"
	"mime/multipart"
	"net/url"
	"path/filepath"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/google/uuid"
)

type Config struct {
	AccessKey string
	SecretKey string
	Region    string
	Endpoint  string
	Bucket    string
}

type UploadService interface {
	UploadFile(ctx context.Context, file *multipart.FileHeader, folderName string) (string, error)
	UploadBytes(ctx context.Context, data []byte, folderName, extension, contentType string) (string, error)
	DeleteFileByURL(ctx context.Context, fileURL string) error
}

type spacesUpload struct {
	cfg    Config
	client *s3.Client
}

func NewUploadService(ctx context.Context, cfg *Config) (UploadService, error) {
	creds := aws.NewCredentialsCache(credentials.NewStaticCredentialsProvider(
		cfg.AccessKey,
		cfg.SecretKey,
		"",
	))

	cfgAWS := aws.Config{
		Region:       cfg.Region,
		Credentials:  creds,
		BaseEndpoint: aws.String(cfg.Endpoint),
	}

	client := s3.NewFromConfig(cfgAWS, func(o *s3.Options) {
		o.UsePathStyle = false
	})

	return &spacesUpload{
		cfg:    *cfg,
		client: client,
	}, nil
}

func (su *spacesUpload) UploadFile(ctx context.Context, file *multipart.FileHeader, folderName string) (string, error) {
	srcUpload, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer func() {
		_ = srcUpload.Close()
	}()

	ext := filepath.Ext(file.Filename)
	fileName := fmt.Sprintf("%s%s", uuid.New().String(), ext)
	key := fmt.Sprintf("%s/%s", folderName, fileName)

	contentType := file.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Stream the multipart file straight to Spaces instead of buffering the
	// whole body in memory. Previously io.ReadAll loaded the entire file into
	// RAM before the PUT, so every concurrent upload of a large trainer video
	// spiked resident memory. Passing the reader directly and supplying the
	// known Content-Length lets the SDK do a normal signed PUT (no aws-chunked
	// framing) while never holding more than its read buffer at a time.
	_, err = su.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(su.cfg.Bucket),
		Key:           aws.String(key),
		Body:          srcUpload,
		ContentLength: aws.Int64(file.Size),
		ContentType:   aws.String(contentType),
		ACL:           types.ObjectCannedACLPublicRead,
	})

	if err != nil {
		return "", fmt.Errorf("upload failed: %w", err)
	}

	fileURL := fmt.Sprintf("https://%s.%s.digitaloceanspaces.com/%s", su.cfg.Bucket, su.cfg.Region, key)
	return fileURL, nil
}

func (su *spacesUpload) UploadBytes(ctx context.Context, data []byte, folderName, extension, contentType string) (string, error) {
	if extension == "" {
		extension = ".png"
	}
	if contentType == "" {
		contentType = "image/png"
	}

	fileName := fmt.Sprintf("%s%s", uuid.New().String(), extension)
	key := fmt.Sprintf("%s/%s", folderName, fileName)

	_, err := su.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(su.cfg.Bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
		ACL:         types.ObjectCannedACLPublicRead,
	})
	if err != nil {
		return "", fmt.Errorf("upload failed: %w", err)
	}

	fileURL := fmt.Sprintf("https://%s.%s.digitaloceanspaces.com/%s", su.cfg.Bucket, su.cfg.Region, key)
	return fileURL, nil
}

func (su *spacesUpload) DeleteImage(ctx context.Context, folderName string, id uuid.UUID, extension string) error {
	fileName := fmt.Sprintf("%s%s", id.String(), extension)
	key := fmt.Sprintf("%s/%s", folderName, fileName)

	_, err := su.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(su.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}

	return nil
}

func (su *spacesUpload) DeleteFileByURL(ctx context.Context, fileURL string) error {
	u, err := url.Parse(fileURL)
	if err != nil {
		return fmt.Errorf("invalid file URL: %w", err)
	}

	// The path starts with "/", so remove the leading slash
	key := u.Path
	if key != "" && key[0] == '/' {
		key = key[1:]
	}

	_, err = su.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(su.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}

	return nil
}
