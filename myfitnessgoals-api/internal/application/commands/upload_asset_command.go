package commands

import (
	"mime/multipart"

	"github.com/google/uuid"
)

type UploadAssetCommand struct {
	File *multipart.FileHeader
	Id   uuid.UUID
	Type string
}
