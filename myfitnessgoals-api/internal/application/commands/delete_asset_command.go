package commands

import "github.com/google/uuid"

type DeleteAssetCommand struct {
	AssetId uuid.UUID
}
