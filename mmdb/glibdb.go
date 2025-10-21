/*
This file handle DB interations in generic way. Serives use this file to avoid DB specific code bleading into them
Avoid writing a collection specific/ usecase specific code in this file.
Motivation behind having this file is to make the underlying database switch easy if needed
*/
package mmdb

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
	log "github.com/sirupsen/logrus"
	"google.golang.org/api/iterator"

	"github.com/moneymanager/moneymanager-backend/conf"
	"github.com/moneymanager/moneymanager-backend/firebase_utils"
	"github.com/moneymanager/moneymanager-backend/models"
	"github.com/moneymanager/moneymanager-backend/utils"
)

var Client *firestore.Client
var collectionPrefix string

// Custom errors
var ErrRecordNotFound = errors.New("record not found")

func Init() {
	ctx := context.Background()
	app, err := firebase_utils.InitFirebase()
	if err != nil {
		log.Fatalln(err)
		panic("Firebase app can NOT initialized")
	}
	log.Info("Firebase app initialized!")

	client, err := app.Firestore(ctx)
	if err != nil {
		log.Fatalln(err)
	}

	Client = client
	log.Info("Firestore client initialized")

	collectionPrefix = os.Getenv("COLLECTION_PREFIX")
	//defer client.Close()
}

func GetCollectionName(inp string) string {
	if collectionPrefix != "" {
		return "_" + collectionPrefix + "_" + inp
	} else {
		return "_prod_" + inp
	}
}

func SaveAndGetWriteResult(collection string, docId string, row interface{}) (*firestore.WriteResult, error) {
	ctx := context.Background()
	writeResult, err := Client.Collection(GetCollectionName(collection)).Doc(docId).Set(ctx, row)
	if err != nil {
		return nil, err
	}

	return writeResult, nil
}

func Save(collection string, docId string, row interface{}) error {
	log.Debugf("Saving to Firestore: %s", utils.JsonEncodeUnsafe(row))
	log.Debugf("Saving to Firestore: %s", docId)
	log.Debugf("Saving to Firestore: %s", collection)
	if docId == "" {
		return fmt.Errorf("docId is empty")
	}
	ctx := context.Background()
	_, err := Client.Collection(GetCollectionName(collection)).Doc(docId).Set(ctx, row)
	if err != nil {
		log.Errorf("Error saving to Firestore: %v", err)
		return err
	}

	return nil
}

func SaveWithTransaction(collection string, docId string, row interface{}, txn *firestore.Transaction) error {
	if docId == "" {
		return fmt.Errorf("docId is empty")
	}
	ref := Client.Collection(GetCollectionName(collection)).Doc(docId)
	err := txn.Set(ref, row)
	if err != nil {
		return err
	}
	return nil
}

func Get(collection string, id string, structReference interface{}) error {
	ctx := context.Background()
	doc, err := Client.Collection(GetCollectionName(collection)).Doc(id).Get(ctx)
	if err != nil {
		return err
	}
	err = doc.DataTo(&structReference)
	return err
}

// Thang
func GetBySubCollection(collection string, collectionId string, subCollection string, subCollectionId string, structReference interface{}) error {
	ctx := context.Background()
	doc, err := Client.Collection(GetCollectionName(collection)).Doc(collectionId).Collection(subCollection).Doc(subCollectionId).Get(ctx)
	if err != nil {
		return err
	}
	err = doc.DataTo(&structReference)
	return err
}

func GetOneByFieldValue(collection string, field string, value string, structReference interface{}) error {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(collection)).Where(field, "==", value).Documents(ctx)
	doc, err := iter.Next()
	if err != nil {
		return err
	}
	err = doc.DataTo(&structReference)
	return err
}

func GetManyIdsByFieldValue(collection string, field string, value string) (list.List, error) {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(collection)).Where(field, "==", value).Documents(ctx)
	defer iter.Stop()
	rows := list.New()
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		// @ToDo: change log level back to Debug after debugging single tick
		log.Trace(doc.Data())
		if err != nil {
			return *rows, err
		}

		rows.PushFront(doc.Data()["Id"])
	}
	return *rows, nil
}

func GetRecordsByCondition(collection string, field string, value string) (list.List, error) {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(collection)).Where(field, "==", value).Documents(ctx)
	defer iter.Stop()
	rows := list.New()
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return *rows, err
		}

		rows.PushFront(doc.Data())
	}
	return *rows, nil
}

func GetIteratorByCondition(collection string, field string, value interface{}) (*firestore.DocumentIterator, error) {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(collection)).Where(field, "==", value).Documents(ctx)
	return iter, nil
}

func GetValuesByArrayQuery(collection string, field string, value string) (list.List, error) {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(collection)).Where(field, "array-contains", value).Documents(ctx)
	defer iter.Stop()
	rows := list.New()
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return *rows, err
		}

		rows.PushFront(doc.Data())
	}
	return *rows, nil
}

func GetValuesByArrayContainAny(collection string, field string, value []string) (list.List, error) {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(collection)).Where(field, "array-contains-any", value).Documents(ctx)
	defer iter.Stop()
	rows := list.New()
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return *rows, err
		}

		rows.PushFront(doc.Data())
	}
	return *rows, nil
}

func GetRecordByCondition(collection string, field string, value string, structReference interface{}, condition string) error {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(collection)).Where(field, condition, value).Documents(ctx)
	doc, err := iter.Next()
	if err != nil {
		return err
	}

	err = doc.DataTo(&structReference)
	return err
}

func GetUserByFirebaseUID(fireUUID string) (*models.User, error) {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(conf.TABLE_USERS)).Where("FirebaseUID", "==", fireUUID).Documents(ctx)
	doc, err := iter.Next()
	if err != nil {
		if err == iterator.Done {
			return nil, ErrRecordNotFound
		}
		return nil, err
	}

	user := new(models.User)
	err = doc.DataTo(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func UpdateByID(collection string, id string, row interface{}) error {
	ctx := context.Background()
	ref := Client.Collection(GetCollectionName(collection)).Doc(id)
	// wrap in transaction to prevent race condition
	err := Client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		_, err := tx.Get(ref) // tx.Get, NOT ref.Get!
		if err != nil {
			return err
		}
		return tx.Set(ref, row)
	})
	if err != nil {
		return err
	}
	return nil
}

func UpdateByIdInTransaction(collection string, id string, row interface{}, txn *firestore.Transaction) error {
	ref := Client.Collection(GetCollectionName(collection)).Doc(id)

	err := txn.Set(ref, row)
	if err != nil {
		return err
	}
	return nil
}

func UpdateNestedFieldByID(collection string, id string, field string, newValue interface{}) error {
	ctx := context.Background()
	ref := Client.Collection(GetCollectionName(collection)).Doc(id)

	// wrap in transaction to prevent race condition
	err := Client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		_, err := tx.Get(ref) // tx.Get, NOT ref.Get!
		if err != nil {
			return err
		}
		return tx.Update(ref, []firestore.Update{
			{
				Path:  field, // The field path should point to the nested field you want to update
				Value: newValue,
			},
		})
	})
	if err != nil {
		// Handle any errors appropriately in this section.
		// @ToDo: change log level back to Error after debugging single tick
		log.Trace(err)
	}
	return err
}

func UpdateFieldByID(collection string, id string, field string, newValue interface{}) error {
	ctx := context.Background()
	ref := Client.Collection(GetCollectionName(collection)).Doc(id)

	// wrap in transaction to prevent race condition
	err := Client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		return tx.Update(ref, []firestore.Update{
			{
				Path:  field, // The field path should point to the nested field you want to update
				Value: newValue,
			},
		})
	})
	if err != nil {
		// Handle any errors appropriately in this section.
		// @ToDo: change log level back to Error after debugging single tick
		log.Trace(err)
	}
	return err
}

// Thang
func UpdateFieldSubCollectionById(collection string, collectionId string, subCollection string, subCollectionId string, field string, newValue interface{}) error {
	ctx := context.Background()
	ref := Client.Collection(GetCollectionName(collection)).Doc(collectionId).Collection(subCollection).Doc(subCollectionId)

	// Type check for numeric value and convert if necessary
	var valueForFirestore interface{}
	switch v := newValue.(type) {
	case float64, float32, int, int32, int64:
		valueForFirestore = v
	default:
		valueForFirestore = newValue
	}

	// wrap in transaction to prevent race conditions
	err := Client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		// directly perform a Set operation with MergeAll option to update or create the field.
		newData := map[string]interface{}{
			field: valueForFirestore,
		}
		return tx.Set(ref, newData, firestore.MergeAll)
	})
	if err != nil {
		// Handle any errors appropriately in this section.
		// @ToDo: change log level back to Error after debugging single tick
		log.Trace(err)
	}
	return err
}

func UpdateMultipleFieldsInTransaction(collection string, id string, updateData []firestore.Update) error {
	ctx := context.Background()

	// Get a reference to the document you want to update
	docRef := Client.Collection(GetCollectionName(collection)).Doc(id)

	// Begin the transaction
	err := Client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
		// Update multiple fields using the Transaction.Update method
		tx.Update(docRef, updateData)
		return nil
	})

	if err != nil {
		return err
	}
	return nil
}

func DeleteByID(collection string, id string) error {
	ctx := context.Background()
	_, err := Client.Collection(GetCollectionName(collection)).Doc(id).Delete(ctx)
	if err != nil {
		// @ToDo: change log level back to Error after debugging single tick
		return err
	}

	// todo: plan fro delete record from rdb here
	return nil
}

func DeleteByCondition(collection string, field string, condition string, value interface{}) (int, error) {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(collection)).Where(field, condition, value).Documents(ctx)
	defer iter.Stop()
	var counter int = 0
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return counter, err
		}

		_, err = doc.Ref.Delete(ctx)
		counter++
		if err != nil {
			return counter, err
		}
	}
	return counter, nil
}

func GetByFieldAndTimeStamp(collection string, field string, value string, timestamp int, condition string) (list.List, error) {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(collection)).Where(field, condition, value).Where("UpdatedAt", ">=", timestamp).Documents(ctx)

	defer iter.Stop()
	rows := list.New()
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return *rows, err
		}

		rows.PushFront(doc.Data())
	}
	return *rows, nil
}

type Criterion struct {
	Field    string
	Value    interface{}
	Operator string
}

func GetByMultipleCriteria(collection string, criteria []Criterion) (list.List, error) {
	ctx := context.Background()
	query := Client.Collection(GetCollectionName(collection)).Where(criteria[0].Field, criteria[0].Operator, criteria[0].Value)

	if len(criteria) > 1 {
		for i := 1; i < len(criteria); i++ {
			criterion := criteria[i]
			query = query.Where(criterion.Field, criterion.Operator, criterion.Value)
		}
	}

	iter := query.Documents(ctx)

	defer iter.Stop()
	rows := list.New()
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return *rows, err
		}

		rows.PushFront(doc.Data())
	}
	return *rows, nil
}

func SaveAsSubCollection(parentCollection string, parentDocId string, subCollection string, subCollectionDocId string, row interface{}) error {
	ctx := context.Background()
	_, err := Client.Collection(GetCollectionName(parentCollection)).Doc(parentDocId).Collection(subCollection).Doc(subCollectionDocId).Set(ctx, row)
	if err != nil {
		return err
	}
	return nil
}

func processBatch(ctx context.Context, file *os.File, docRefs []*firestore.DocumentRef, docSnapshots []*firestore.DocumentSnapshot) {
	results, err := Client.GetAll(ctx, docRefs)
	if err != nil {
		log.Printf("Failed to get documents from Firestore: %v", err)
		return
	}

	for i := range results {
		data := docSnapshots[i].Data()
		// Write document data to file
		_, err := file.WriteString(fmt.Sprintf("%s\n", utils.JsonEncodeUnsafe(data)))
		if err != nil {
			log.Printf("Failed to write document to file: %v", err)
		}
	}
}

func NewFirestoreTestClient(ctx context.Context) *firestore.Client {
	// reinit to apply test env
	Init()
	client, err := firestore.NewClient(ctx, "test")
	if err != nil {
		log.Fatalf("firebase.NewClient err: %v", err)
	}

	return client
}

func Exists(collection string, id string) bool {
	ctx := context.Background()
	doc, err := Client.Collection(GetCollectionName(collection)).Doc(id).Get(ctx)
	if err != nil {
		return false
	}
	return doc.Exists()
}

func GetRecordsGivenCondition(collection string, field string, value interface{}, condition string) (list.List, error) {
	ctx := context.Background()
	iter := Client.Collection(GetCollectionName(collection)).Where(field, condition, value).Documents(ctx)
	defer iter.Stop()
	rows := list.New()
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return *rows, err
		}

		rows.PushFront(doc.Data())
	}
	return *rows, nil
}

func SaveWithRetry(collection string, docId string, row interface{}) error {
	maxRetries := 3
	baseDelay := 100 * time.Millisecond

	for attempt := 0; attempt < maxRetries; attempt++ {
		err := Save(collection, docId, row)
		if err == nil {
			return nil
		}

		// Check if it's a contention error
		if strings.Contains(err.Error(), "Too much contention") {
			if attempt < maxRetries-1 {
				delay := baseDelay * time.Duration(1<<attempt) // exponential backoff
				time.Sleep(delay)
				continue
			}
		}
		return err
	}
	return nil
}
