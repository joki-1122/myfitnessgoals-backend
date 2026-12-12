package gateway

import "context"

type CustomerGateway interface {
	Create(ctx context.Context, email, name, userID, country string) (string, error)
}
