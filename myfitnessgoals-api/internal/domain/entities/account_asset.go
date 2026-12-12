package entities

import (
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"

	"github.com/google/uuid"
)

type AccountAsset struct {
	Id        uuid.UUID
	AccountId uuid.UUID
	Url       string
	Type      valueobjects.AccountAssetType

	CreatedAt time.Time
}

func NewAccountAsset(accountId uuid.UUID, url, assetType, assetExt string) (*AccountAsset, error) {
	convertedAssetType, err := valueobjects.NewAccountAssetType(assetType, assetExt)
	if err != nil {
		return nil, err
	}

	return &AccountAsset{
		Id:        uuid.New(),
		AccountId: accountId,
		Url:       url,
		Type:      convertedAssetType,

		CreatedAt: time.Now().UTC(),
	}, nil
}
