package common

import (
	"context"

	"firebase.google.com/go/v4/storage"
	"github.com/moneymanager/moneymanager-backend/firebase_utils"
	log "github.com/sirupsen/logrus"
)

var MediaClient *storage.Client

func MediaInit() {
	app, err := firebase_utils.InitFirebase()
	if err != nil {
		log.Fatalln(err)
		panic("Firebase app can NOT initialized")
	}

	client, err := app.Storage(context.Background())
	if err != nil {
		log.Fatalln(err)
	}
	MediaClient = client
}

func DeleteMedia(path string) error {
	log.Debugf("DeleteMedia path: %s", path)
	ctx := context.Background()
	bucket, err := MediaClient.DefaultBucket()
	if err != nil {
		log.Error(err)
		return err
	}
	objectHandle := bucket.Object(path)
	err = objectHandle.Delete(ctx)
	if err != nil {
		log.Error(err)
		return err
	}
	return nil
}
