package db

import (
	"myfitnessgoals-api/internal/domain/entities"
	"myfitnessgoals-api/internal/domain/valueobjects"
	"time"
)

func toDbClient(client *entities.Client) *Client {
	c := &Client{
		Id:                  client.Id,
		FirstName:           client.FirstName,
		LastName:            client.LastName,
		WeightInGrams:       intPtrOrNil(int(client.WeightInGrams)),
		HeightInMillimeters: intPtrOrNil(int(client.HeightInMillimeters)),
		Sex:                 string(client.Sex),
		DateOfBirth:         time.Time(client.DateOfBirth),
		CreatedAt:           client.CreatedAt,
		UpdatedAt:           client.UpdatedAt,
		DeletedAt:           client.DeletedAt,
	}

	return c
}

// intPtrOrNil returns nil when v is 0, otherwise a pointer to v.
// Used so that "unset" body measurements persist as NULL instead of 0.
func intPtrOrNil(v int) *int {
	if v == 0 {
		return nil
	}
	return &v
}

func derefIntOrZero(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func toClients(dbClients []Client) []entities.Client {
	clients := make([]entities.Client, 0, len(dbClients))

	for i := range dbClients {
		client := toClient(&dbClients[i])
		clients = append(clients, *client)
	}

	return clients
}

func toClient(client *Client) *entities.Client {
	c := &entities.Client{
		Id:                  client.Id,
		FirstName:           client.FirstName,
		LastName:            client.LastName,
		Sex:                 valueobjects.Sex(client.Sex),
		WeightInGrams:       valueobjects.WeightInGrams(derefIntOrZero(client.WeightInGrams)),
		HeightInMillimeters: valueobjects.HeightInMillimeters(derefIntOrZero(client.HeightInMillimeters)),
		DateOfBirth:         valueobjects.DateOfBirth(client.DateOfBirth),
		CreatedAt:           client.CreatedAt,
		UpdatedAt:           client.UpdatedAt,
		DeletedAt:           client.DeletedAt,
		Account:             toAccount(client.Account),
	}

	return c
}
