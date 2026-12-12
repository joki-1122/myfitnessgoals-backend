package firebasehandler

import (
	"context"
	"fmt"
	"os"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go/v4"
	"google.golang.org/api/option"
)

type Firestore interface {
	Log(ctx context.Context, logEntry map[string]any) error
}

type firestoreClient struct {
	Client *firestore.Client
}

func NewFirestoreClient(ctx context.Context) (Firestore, error) {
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

	client, err := app.Firestore(ctx)
	if err != nil {
		return nil, err
	}

	return &firestoreClient{Client: client}, nil
}

func (fc *firestoreClient) Log(ctx context.Context, logEntry map[string]any) error {
	env := os.Getenv("APP_ENV")
	logsCollection := fc.Client.Collection(env + "_error_logs")

	_, _, err := logsCollection.Add(ctx, logEntry)

	return err
}
