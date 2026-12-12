package dtos

import (
	"time"

	"github.com/google/uuid"

	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
)

// ChatParticipantDto is the lightweight summary of the *other* party in a chat,
// resolved server-side so the web client never has to join trainers/clients
// itself. ProfileImageUrl is nil when the participant has no profile image.
type ChatParticipantDto struct {
	Id              uuid.UUID `json:"id"`
	FirstName       string    `json:"first_name"`
	LastName        string    `json:"last_name"`
	ProfileImageUrl *string   `json:"profile_image_url"`
}

// ChatListItemDto is a read model for the web chat list. Unlike the mobile
// delta-sync ChatDto, it embeds the resolved participant, the last message
// preview, and the current user's unread count so a single request renders a
// full conversation list.
type ChatListItemDto struct {
	Id          uuid.UUID          `json:"id"`
	ClientId    uuid.UUID          `json:"client_id"`
	TrainerId   uuid.UUID          `json:"trainer_id"`
	CreatedAt   time.Time          `json:"created_at"`
	UpdatedAt   time.Time          `json:"updated_at"`
	Participant ChatParticipantDto `json:"participant"`
	LastMessage *MessageDto        `json:"last_message"`
	UnreadCount int                `json:"unread_count"`
}

// ChatListPageDto is one keyset-paginated page of the web chat list. NextCursor
// is nil when there are no further pages (HasMore == false); pass it back as the
// `cursor` query param to fetch the next page. Items is never nil.
type ChatListPageDto struct {
	Items      []ChatListItemDto `json:"items"`
	NextCursor *string           `json:"next_cursor"`
	HasMore    bool              `json:"has_more"`
}

// ToChatParticipantFromClient maps a client entity to a chat participant
// summary, pulling the profile image from the loaded account assets.
func ToChatParticipantFromClient(c *entities.Client) ChatParticipantDto {
	p := ChatParticipantDto{
		Id:        c.Id,
		FirstName: c.FirstName,
		LastName:  c.LastName,
	}
	if c.Account != nil {
		p.ProfileImageUrl = profileImageURL(c.Account.Assets)
	}
	return p
}

// ToChatParticipantFromTrainer maps a trainer entity to a chat participant
// summary, pulling the profile image from the loaded account assets.
func ToChatParticipantFromTrainer(t *entities.Trainer) ChatParticipantDto {
	p := ChatParticipantDto{
		Id:        t.Id,
		FirstName: t.FirstName,
		LastName:  t.LastName,
	}
	if t.Account != nil {
		p.ProfileImageUrl = profileImageURL(t.Account.Assets)
	}
	return p
}

// profileImageURL returns the URL of the first profile-image asset, or nil when
// none exists.
func profileImageURL(assets []entities.AccountAsset) *string {
	for i := range assets {
		if assets[i].Type == valueobjects.AccountAssetTypeProfileImage {
			url := assets[i].Url
			return &url
		}
	}
	return nil
}
