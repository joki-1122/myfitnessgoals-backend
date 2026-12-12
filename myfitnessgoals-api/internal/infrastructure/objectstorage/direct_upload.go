package objectstorage

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

// ErrObjectNotFound is returned by Stat when nothing was uploaded under the key.
var ErrObjectNotFound = errors.New("object not found")

// PresignedUpload is a short-lived URL the app sends the file to with a PUT,
// straight to storage (#325). Every header in Headers must be sent as is,
// because they are part of the signature.
type PresignedUpload struct {
	URL       string
	Headers   map[string]string
	ExpiresAt time.Time
}

// ObjectInfo is what storage knows about an uploaded file.
type ObjectInfo struct {
	Size        int64
	ContentType string
}

// DirectUploadService lets apps upload large files straight to storage, so they
// never pass through the API or the proxies in front of it (#325).
type DirectUploadService interface {
	PresignPut(ctx context.Context, key, contentType string, expires time.Duration) (PresignedUpload, error)
	Stat(ctx context.Context, key string) (ObjectInfo, error)
	Delete(ctx context.Context, key string) error
	PublicURL(key string) string
}

var _ DirectUploadService = (*spacesUpload)(nil)

func (su *spacesUpload) PresignPut(ctx context.Context, key, contentType string, expires time.Duration) (PresignedUpload, error) {
	presigner := s3.NewPresignClient(su.client)
	req, err := presigner.PresignPutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(su.cfg.Bucket),
		Key:         aws.String(key),
		ContentType: aws.String(contentType),
		// Same as files uploaded through the API: chat attachments are public URLs
		ACL: types.ObjectCannedACLPublicRead,
	}, s3.WithPresignExpires(expires))
	if err != nil {
		return PresignedUpload{}, fmt.Errorf("presign upload: %w", err)
	}

	headers := map[string]string{}
	for name, values := range req.SignedHeader {
		// The HTTP client sets Host itself
		if len(values) == 0 || name == "Host" || name == "host" {
			continue
		}
		headers[name] = values[0]
	}
	// The presigner leaves Content-Type unsigned, but without it Spaces stores the
	// file as binary/octet-stream and Safari won't play videos inline
	headers["Content-Type"] = contentType
	return PresignedUpload{
		URL:       req.URL,
		Headers:   headers,
		ExpiresAt: time.Now().UTC().Add(expires),
	}, nil
}

func (su *spacesUpload) Stat(ctx context.Context, key string) (ObjectInfo, error) {
	out, err := su.client.HeadObject(ctx, &s3.HeadObjectInput{
		Bucket: aws.String(su.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		var notFound *types.NotFound
		var respErr *smithyhttp.ResponseError
		if errors.As(err, &notFound) || (errors.As(err, &respErr) && respErr.HTTPStatusCode() == 404) {
			return ObjectInfo{}, ErrObjectNotFound
		}
		return ObjectInfo{}, fmt.Errorf("stat object: %w", err)
	}
	return ObjectInfo{
		Size:        aws.ToInt64(out.ContentLength),
		ContentType: aws.ToString(out.ContentType),
	}, nil
}

func (su *spacesUpload) Delete(ctx context.Context, key string) error {
	_, err := su.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(su.cfg.Bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return fmt.Errorf("delete object: %w", err)
	}
	return nil
}

func (su *spacesUpload) PublicURL(key string) string {
	return fmt.Sprintf("https://%s.%s.digitaloceanspaces.com/%s", su.cfg.Bucket, su.cfg.Region, key)
}
