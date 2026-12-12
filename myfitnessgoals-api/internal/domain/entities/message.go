package entities

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	Id         uuid.UUID `json:"id"`
	ChatId     uuid.UUID `json:"chat_id"`
	SenderId   uuid.UUID `json:"sender_id"`
	ReceiverId uuid.UUID `json:"receiver_id"`
	Text       string    `json:"text"`
	Seen       bool      `json:"seen"`

	// ReplyToMessageId is the earlier message in the same chat this one
	// replies to (#307). ReplyTo holds that message when it was loaded.
	ReplyToMessageId *uuid.UUID `json:"reply_to_message_id"`
	ReplyTo          *Message   `json:"-"`

	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at"`

	MessageAssets []MessageAsset `json:"message_assets"`
}

func NewMessage(chatId, senderId, receiverId uuid.UUID, text string) *Message {
	return &Message{
		Id:         uuid.New(),
		ChatId:     chatId,
		SenderId:   senderId,
		ReceiverId: receiverId,
		Text:       text,
		Seen:       false,
		CreatedAt:  time.Now().UTC(),
		UpdatedAt:  time.Now().UTC(),

		MessageAssets: make([]MessageAsset, 0),
	}
}

// SetReplyTo makes the message a reply to original, which must be in the same
// chat. Replying to a deleted message is allowed; apps show it as deleted.
func (m *Message) SetReplyTo(original *Message) bool {
	if original == nil || original.ChatId != m.ChatId || original.Id == m.Id {
		return false
	}
	id := original.Id
	m.ReplyToMessageId = &id
	m.ReplyTo = original
	return true
}

// IsDeleted reports whether the sender deleted the message (#314).
func (m *Message) IsDeleted() bool {
	return m.DeletedAt != nil
}

// CanBeDeletedBy reports whether userId may delete the message: only the
// person who sent it can (#314).
func (m *Message) CanBeDeletedBy(userId uuid.UUID) bool {
	return m.SenderId == userId
}

func (m *Message) MarkAsSeen() {
	m.Seen = true
	m.UpdatedAt = time.Now().UTC()
}
