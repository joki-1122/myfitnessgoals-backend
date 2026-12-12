package services

import (
	"mime/multipart"
	"net/textproto"
	"testing"

	"myfitnessgoals-api/internal/infrastructure/localization"

	"github.com/stretchr/testify/assert"
)

func TestFormatMessagePreview(t *testing.T) {
	tests := []struct {
		name            string
		text            string
		files           []*multipart.FileHeader
		expectedBody    string
		expectedBodyKey string
	}{
		{
			name:            "Text present, text wins",
			text:            "Hello world",
			files:           []*multipart.FileHeader{{Filename: "image.jpg", Header: textproto.MIMEHeader{"Content-Type": []string{"image/jpeg"}}}},
			expectedBody:    "Hello world",
			expectedBodyKey: "",
		},
		{
			name:            "Only image file (by content-type)",
			text:            "",
			files:           []*multipart.FileHeader{{Filename: "file", Header: textproto.MIMEHeader{"Content-Type": []string{"image/png"}}}},
			expectedBody:    "",
			expectedBodyKey: localization.KeyMessageAttachmentPhoto,
		},
		{
			name:            "Only image file (by extension fallback)",
			text:            "",
			files:           []*multipart.FileHeader{{Filename: "photo.jpg", Header: textproto.MIMEHeader{"Content-Type": []string{"application/octet-stream"}}}},
			expectedBody:    "",
			expectedBodyKey: localization.KeyMessageAttachmentPhoto,
		},
		{
			name:            "Only video file",
			text:            "",
			files:           []*multipart.FileHeader{{Filename: "movie.mp4", Header: textproto.MIMEHeader{"Content-Type": []string{"video/mp4"}}}},
			expectedBody:    "",
			expectedBodyKey: localization.KeyMessageAttachmentVideo,
		},
		{
			name:            "Only audio file",
			text:            "",
			files:           []*multipart.FileHeader{{Filename: "audio.m4a", Header: textproto.MIMEHeader{"Content-Type": []string{"audio/mp4"}}}},
			expectedBody:    "",
			expectedBodyKey: localization.KeyMessageAttachmentVoice,
		},
		{
			name:            "Only document file",
			text:            "",
			files:           []*multipart.FileHeader{{Filename: "resume.pdf", Header: textproto.MIMEHeader{"Content-Type": []string{"application/pdf"}}}},
			expectedBody:    "",
			expectedBodyKey: localization.KeyMessageAttachmentDocument,
		},
		{
			name: "Mixed files, generic fallback",
			text: "",
			files: []*multipart.FileHeader{
				{Filename: "p.jpg", Header: textproto.MIMEHeader{"Content-Type": []string{"image/jpeg"}}},
				{Filename: "v.mp4", Header: textproto.MIMEHeader{"Content-Type": []string{"video/mp4"}}},
			},
			expectedBody:    "",
			expectedBodyKey: localization.KeyMessageAttachmentGeneric,
		},
		{
			name:            "Unknown file type, generic fallback",
			text:            "",
			files:           []*multipart.FileHeader{{Filename: "unknown.dat", Header: textproto.MIMEHeader{"Content-Type": []string{"application/octet-stream"}}}},
			expectedBody:    "",
			expectedBodyKey: localization.KeyMessageAttachmentGeneric,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, bodyKey := formatMessagePreview(tt.text, tt.files)
			assert.Equal(t, tt.expectedBody, body)
			assert.Equal(t, tt.expectedBodyKey, bodyKey)
		})
	}
}
