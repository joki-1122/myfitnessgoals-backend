package dtos

import "time"

// AttachmentUploadDto is where the app sends one file with a PUT (#325).
// Every header must be sent as is: they are part of the URL's signature.
type AttachmentUploadDto struct {
	Key       string            `json:"key"`
	UploadUrl string            `json:"upload_url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt time.Time         `json:"expires_at"`
}

// AttachmentUploadsDto answers a request for upload URLs. After every upload
// succeeds, the app sends the message with the keys in attachment_keys.
type AttachmentUploadsDto struct {
	MaxFiles          int                   `json:"max_files"`
	MaxTotalSizeBytes int64                 `json:"max_total_size_bytes"`
	Uploads           []AttachmentUploadDto `json:"uploads"`
}
