package db

import "myfitnessgoals-api/internal/domain/entities"

func toDbMessage(message *entities.Message) Message {
	dbMessage := Message{
		Id:         message.Id,
		ChatId:     message.ChatId,
		SenderId:   message.SenderId,
		CreatedAt:  message.CreatedAt,
		UpdatedAt:  message.UpdatedAt,
		DeletedAt:  message.DeletedAt,
		Text:       message.Text,
		ReceiverId: message.ReceiverId,
		Seen:       message.Seen,

		ReplyToMessageId: message.ReplyToMessageId,

		MessageAssets: make([]MessageAsset, 0, len(message.MessageAssets)),
	}

	return dbMessage
}

func toMessages(dbMessages []Message) []entities.Message {
	messages := make([]entities.Message, 0, len(dbMessages))
	for i := range dbMessages {
		messages = append(messages, toMessage(&dbMessages[i]))
	}

	return messages
}

func toMessage(dbMessage *Message) entities.Message {
	msg := entities.Message{
		Id:         dbMessage.Id,
		ChatId:     dbMessage.ChatId,
		SenderId:   dbMessage.SenderId,
		CreatedAt:  dbMessage.CreatedAt,
		UpdatedAt:  dbMessage.UpdatedAt,
		DeletedAt:  dbMessage.DeletedAt,
		Text:       dbMessage.Text,
		ReceiverId: dbMessage.ReceiverId,
		Seen:       dbMessage.Seen,

		ReplyToMessageId: dbMessage.ReplyToMessageId,

		MessageAssets: toMessageAssets(dbMessage.MessageAssets),
	}
	if dbMessage.ReplyTo != nil {
		original := toMessage(dbMessage.ReplyTo)
		msg.ReplyTo = &original
	}

	return msg
}

func toDbMessageAsset(messageAsset *entities.MessageAsset) MessageAsset {
	dbMessageAsset := MessageAsset{
		Id:        messageAsset.Id,
		MessageId: messageAsset.MessageId,
		Url:       messageAsset.Url,
		CreatedAt: messageAsset.CreatedAt,
	}

	return dbMessageAsset
}

func toMessageAssets(dbMessageImages []MessageAsset) []entities.MessageAsset {
	msgImages := make([]entities.MessageAsset, 0, len(dbMessageImages))
	for i := range dbMessageImages {
		msgImages = append(msgImages, toMessageAsset(&dbMessageImages[i]))
	}

	return msgImages
}

func toMessageAsset(dbMessageAsset *MessageAsset) entities.MessageAsset {
	msgImage := entities.MessageAsset{
		Id:        dbMessageAsset.Id,
		MessageId: dbMessageAsset.MessageId,
		Url:       dbMessageAsset.Url,
		CreatedAt: dbMessageAsset.CreatedAt,
	}

	return msgImage
}
