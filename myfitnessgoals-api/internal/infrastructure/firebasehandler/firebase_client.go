package firebasehandler

import (
	"context"
	"fmt"
	"os"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

type Firebase interface {
	SendNotification(context.Context, *messaging.Message) error
	SendEach(context.Context, []*messaging.Message) (*messaging.BatchResponse, error)
	SendEachForMulticast(context.Context, *messaging.MulticastMessage) (*messaging.BatchResponse, error)
}

type firebaseClient struct {
	app *firebase.App
	msg *messaging.Client
}

func NewFirebaseClient(ctx context.Context) (Firebase, error) {
	credentialsJson := os.Getenv("FIREBASE_CREDENTIALS")
	if credentialsJson == "" {
		return nil, fmt.Errorf("FIREBASE_CREDENTIALS environment variable not set")
	}

	credentialsBytes := []byte(credentialsJson)

	opt := option.WithAuthCredentialsJSON(option.ServiceAccount, credentialsBytes)
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		return nil, err
	}

	msg, err := app.Messaging(ctx)
	if err != nil {
		return nil, err
	}

	return &firebaseClient{app: app, msg: msg}, nil
}

func (fc *firebaseClient) SendNotification(ctx context.Context, message *messaging.Message) error {
	_, err := fc.msg.Send(ctx, message)
	if err != nil {
		return err
	}

	return nil
}

func (fc *firebaseClient) SendEach(ctx context.Context, messages []*messaging.Message) (*messaging.BatchResponse, error) {
	response, err := fc.msg.SendEach(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("error sending each message: %w", err)
	}

	return response, nil
}

func (fc *firebaseClient) SendEachForMulticast(ctx context.Context, message *messaging.MulticastMessage) (*messaging.BatchResponse, error) {
	response, err := fc.msg.SendEachForMulticast(ctx, message)
	if err != nil {
		return nil, fmt.Errorf("error sending multicast message: %w", err)
	}

	return response, nil
}
