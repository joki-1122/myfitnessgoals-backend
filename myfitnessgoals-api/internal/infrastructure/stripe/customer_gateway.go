package stripe

import (
	"context"

	"myfitnessgoals-api/internal/domain/gateway"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/customer"
)

type CustomerGateway struct{}

func NewCustomerGateway() gateway.CustomerGateway {
	return &CustomerGateway{}
}

func (g *CustomerGateway) Create(ctx context.Context, email, name, userID, country string) (string, error) {
	params := &stripe.CustomerParams{
		Email: stripe.String(email),
		Name:  stripe.String(name),
		Metadata: map[string]string{
			"user_id": userID,
		},
	}
	params.Context = ctx

	if country != "" {
		params.Address = &stripe.AddressParams{
			Country: stripe.String(country),
		}
	}

	cust, err := customer.New(params)
	if err != nil {
		return "", MapStripeError(err, "create customer")
	}

	return cust.ID, nil
}
