package db

import (
	"myfitnessgoals-api/internal/domain/entities"
)

func toDbChat(chat *entities.Chat) Chat {
	dbChat := Chat{
		Id:        chat.Id,
		ClientId:  chat.ClientId,
		TrainerId: chat.TrainerId,
		CreatedAt: chat.CreatedAt,
		UpdatedAt: chat.UpdatedAt,
		DeletedAt: chat.DeletedAt,
	}

	return dbChat
}

func toChats(dbChats []Chat) []entities.Chat {
	chats := make([]entities.Chat, 0, len(dbChats))
	for i := range dbChats {
		chats = append(chats, toChat(&dbChats[i]))
	}

	return chats
}

func toChat(dbChat *Chat) entities.Chat {
	cht := entities.Chat{
		Id:        dbChat.Id,
		ClientId:  dbChat.ClientId,
		TrainerId: dbChat.TrainerId,
		CreatedAt: dbChat.CreatedAt,
		UpdatedAt: dbChat.UpdatedAt,
		DeletedAt: dbChat.DeletedAt,
	}

	return cht
}
