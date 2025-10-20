package firebase_utils

import (
	"context"

	firebase "firebase.google.com/go/v4"
	firebase_auth "firebase.google.com/go/v4/auth"
	"github.com/moneymanager/moneymanager-backend/utils"
	log "github.com/sirupsen/logrus"

	"google.golang.org/api/option"
)

func InitFirebase() (*firebase.App, error) {
	ctx := context.Background()
	err, path := utils.GetFirebaseCredFilePath()
	if err != nil {
		log.Error(err)
		panic("Can not get Firebase Credential File Path")
	}

	log.Info("Firebase conf file path is " + path)

	utils.GetFirebaseCredentialFile(path)

	sa := option.WithCredentialsFile(path)
	var projectId string = utils.GetFirebaseProjectId()
	config := &firebase.Config{
		ProjectID:     projectId,
		StorageBucket: utils.GetDefaultBucketName(),
	}
	app, err := firebase.NewApp(ctx, config, sa)
	if err != nil {
		log.Fatalln(err)
		return nil, err
	}
	log.Infof("Firebase app initialized!. projectId: %s, StorageBucket: %s", projectId, utils.GetDefaultBucketName())
	return app, nil
}

func UpdateFirebaseUserEmail(uId string, newEmail string) error {
	log.Debugf("UpdateFirebaseUserEmail")

	app, err := InitFirebase()
	if err != nil {
		log.Errorf("Error initializing Firebase app: %v", err)
		return err
	}

	client, err := app.Auth(context.Background())
	if err != nil {
		log.Errorf("Error getting Firebase Auth client: %v", err)
		return err
	}

	params := (&firebase_auth.UserToUpdate{}).Email(newEmail)
	_, err = client.UpdateUser(context.Background(), uId, params)
	if err != nil {
		log.Errorf("Error updating Firebase user: %v", err)
		return err
	}

	log.Debugf("Firebase user email updated: %s", newEmail)

	return nil
}
