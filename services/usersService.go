package services

import (
	"errors"
	"time"

	"github.com/moneymanager/moneymanager-backend/dto"
	authMiddleware "github.com/moneymanager/moneymanager-backend/middleware"
	"github.com/moneymanager/moneymanager-backend/models"
	"github.com/moneymanager/moneymanager-backend/stores"
	"github.com/moneymanager/moneymanager-backend/utils"
	log "github.com/sirupsen/logrus"
)

func PersonsPing() string {
	return "pong! from persons service"
}

func UsersPing() string {
	return "pong! from users service"
}

// CreateUser creates a new user and stores it in Firestore
func CreateUser(req *dto.CreateUserRequest) (*models.User, error) {
	log.Debugf("CreateUser service called with request: %+v", req)

	// Generate ID if not provided
	userID := req.ID
	if userID == "" {
		userID = utils.GenerateId()
	}

	// Get current timestamp
	now := time.Now().UTC().UnixMilli()

	// Set default isActive to 1 if not provided
	isActive := req.IsActive
	if isActive == 0 {
		isActive = 1
	}

	// Create user model
	user := &models.User{
		ID:           userID,
		Name:         req.Name,
		Email:        req.Email,
		ProfilePic:   req.ProfilePic,
		CurrencyCode: req.CurrencyCode,
		CurrencyName: req.CurrencyName,
		FirebaseUID:  req.FirebaseUID,
		IsActive:     isActive,
		CreatedAt:    now,
		UpdatedAt:    now,
		Version:      1,
	}

	// Save user to store
	userStore := stores.NewUserStore()
	err := userStore.SaveUser(user)
	if err != nil {
		log.Errorf("Error saving user: %v", err)
		return nil, err
	}

	log.Infof("User created successfully: %s", user.ID)
	return user, nil
}

// GetUser retrieves a user from Firestore
func GetUser(userID string) (*models.User, error) {
	log.Debugf("GetUser service called for user ID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	userStore := stores.NewUserStore()
	user, err := userStore.GetUser(userID)
	if err != nil {
		log.Errorf("Error retrieving user: %v", err)
		return nil, err
	}

	log.Infof("User retrieved successfully: %s", userID)
	return user, nil
}

// UpdateUser updates an entire user
func UpdateUser(userID string, req *dto.UpdateUserRequest) (*models.User, error) {
	log.Debugf("UpdateUser service called for user ID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	userStore := stores.NewUserStore()

	// Get existing user
	user, err := userStore.GetUser(userID)
	if err != nil {
		log.Errorf("Error retrieving user: %v", err)
		return nil, err
	}

	// Update fields if provided
	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.ProfilePic != "" {
		user.ProfilePic = req.ProfilePic
	}
	if req.CurrencyCode != "" {
		user.CurrencyCode = req.CurrencyCode
	}
	if req.CurrencyName != "" {
		user.CurrencyName = req.CurrencyName
	}
	if req.FirebaseUID != "" {
		user.FirebaseUID = req.FirebaseUID
	}
	if req.IsActive != 0 {
		user.IsActive = req.IsActive
	}

	// Update timestamps and version
	user.UpdatedAt = time.Now().UTC().UnixMilli()
	user.Version++

	// Save updated user
	err = userStore.UpdateUser(user)
	if err != nil {
		log.Errorf("Error updating user: %v", err)
		return nil, err
	}

	log.Infof("User updated successfully: %s", userID)
	return user, nil
}

// DeleteUser permanently deletes a user from Firestore
// First deletes the user from Firebase Auth, then removes user details from Firestore
func DeleteUser(userID string) error {
	log.Debugf("DeleteUser service called for user ID: %s", userID)

	if userID == "" {
		return errors.New("user ID cannot be empty")
	}

	userStore := stores.NewUserStore()

	// Get user to retrieve Firebase UID
	user, err := userStore.GetUser(userID)
	if err != nil {
		log.Errorf("Error retrieving user: %v", err)
		return err
	}

	if user.FirebaseUID == "" {
		return errors.New("user Firebase UID is empty, cannot delete from Firebase Auth")
	}

	// Delete user from Firebase Auth first
	err = authMiddleware.DeleteUser(user.FirebaseUID)
	if err != nil {
		log.Errorf("Error deleting user from Firebase Auth: %v", err)
		return err
	}

	// If Firebase Auth deletion succeeds, delete user details from Firestore
	err = userStore.DeleteUser(userID)
	if err != nil {
		log.Errorf("Error deleting user from Firestore: %v", err)
		return err
	}

	log.Infof("User deleted successfully: %s", userID)
	return nil
}

// UpdateUserName updates only the name of a user
func UpdateUserName(userID string, req *dto.UpdateUserNameRequest) (*models.User, error) {
	log.Debugf("UpdateUserName service called for user ID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	userStore := stores.NewUserStore()
	user, err := userStore.UpdateUserName(userID, req.Name)
	if err != nil {
		log.Errorf("Error updating user name: %v", err)
		return nil, err
	}

	log.Infof("User name updated successfully: %s", userID)
	return user, nil
}

// UpdateUserEmail updates only the email of a user
func UpdateUserEmail(userID string, req *dto.UpdateUserEmailRequest) (*models.User, error) {
	log.Debugf("UpdateUserEmail service called for user ID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	userStore := stores.NewUserStore()
	user, err := userStore.UpdateUserEmail(userID, req.Email)
	if err != nil {
		log.Errorf("Error updating user email: %v", err)
		return nil, err
	}

	log.Infof("User email updated successfully: %s", userID)
	return user, nil
}

// UpdateUserProfilePic updates only the profile picture of a user
func UpdateUserProfilePic(userID string, req *dto.UpdateUserProfilePicRequest) (*models.User, error) {
	log.Debugf("UpdateUserProfilePic service called for user ID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	userStore := stores.NewUserStore()
	user, err := userStore.UpdateUserProfilePic(userID, req.ProfilePic)
	if err != nil {
		log.Errorf("Error updating user profile picture: %v", err)
		return nil, err
	}

	log.Infof("User profile picture updated successfully: %s", userID)
	return user, nil
}

// UpdateUserCurrency updates only the currency of a user
func UpdateUserCurrency(userID string, req *dto.UpdateUserCurrencyRequest) (*models.User, error) {
	log.Debugf("UpdateUserCurrency service called for user ID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	userStore := stores.NewUserStore()
	user, err := userStore.UpdateUserCurrency(userID, req.CurrencyCode, req.CurrencyName)
	if err != nil {
		log.Errorf("Error updating user currency: %v", err)
		return nil, err
	}

	log.Infof("User currency updated successfully: %s", userID)
	return user, nil
}

// UpdateUserFirebaseUID updates only the Firebase UID of a user
func UpdateUserFirebaseUID(userID string, req *dto.UpdateUserFirebaseUIDRequest) (*models.User, error) {
	log.Debugf("UpdateUserFirebaseUID service called for user ID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	userStore := stores.NewUserStore()
	user, err := userStore.UpdateUserFirebaseUID(userID, req.FirebaseUID)
	if err != nil {
		log.Errorf("Error updating user Firebase UID: %v", err)
		return nil, err
	}

	log.Infof("User Firebase UID updated successfully: %s", userID)
	return user, nil
}

// func CreateUser(row *models.Person) (*models.Person, error) {
// 	row.Id = utils.GenerateId()

// 	newPerson, err := stores.SaveNewPerson(row)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return newPerson, err
// }

// func GetPerson(id string) (*models.Person, error) {
// 	return stores.GetPersonById(id, true)
// }

// func DeletePerson(id string) error {
// 	_, err := stores.DeletePerson(id)
// 	return err
// }

// func GetPersonDetailsGivenFireId(fireId string) (*models.Person, []dto.GetGroupResponse, []*models.Profile, error) {
// 	person, err := stores.GetPersonByKeyValue("FirebaseUserUids", fireId, "array-contains")
// 	if err != nil {
// 		if err == mmdb.ErrRecordNotFound {
// 			log.Debugf("Person with FirebaseUserUid %s not found", fireId)
// 		} else {
// 			log.Error("Database error while fetching person:", err)
// 		}
// 		return nil, nil, nil, err
// 	}
// 	profiles, err := GetProfilesByPersonId(person.Id)
// 	if err != nil {
// 		return nil, nil, nil, err
// 	}

// 	groups := []dto.GetGroupResponse{}
// 	for i := 0; i < len(profiles); i++ {
// 		profileGroups, err := GetGroupsGivenProfileId(profiles[i].Id)
// 		if err != nil {
// 			return nil, nil, profiles, err
// 		}
// 		// groups = append(groups, profileGroups)
// 		for j := 0; j < len(profileGroups); j++ {
// 			group := profileGroups[j]
// 			otf := new(models.OnTheFlai)
// 			data := dto.GetGroupResponse{
// 				Group: group,
// 				Otf:   *otf,
// 			}
// 			otf, err = GetOnTheFlai(group.Id)
// 			if err != nil {
// 				log.Error(err)
// 			} else {
// 				if otf != nil {
// 					data.Otf = *otf
// 				}
// 			}

// 			groups = append(groups, data)
// 		}

// 	}

// 	return person, groups, profiles, nil
// }

// func UpdatePersonalDetails(personId string, name string, email string, phone string, profilePic string) (*models.Person, error) {
// 	log.Debugf("UpdatePersonalDetails: personId: %s, name: %s, email: %s, phone: %s", personId, name, email, phone)

// 	person, err := stores.UpdatePersonBasicDetails(personId, name, email, phone, profilePic)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	return person, nil
// }

// func MergePersonDetails(currentPersonId string, oldPersonId string) (*models.Person, error) {
// 	log.Debugf("MergePersonDetails: currentPersonId: %s, oldPersonId: %s", currentPersonId, oldPersonId)

// 	currentPerson, err := stores.GetPersonById(currentPersonId, true)
// 	if err != nil {
// 		return nil, err
// 	}

// 	oldPerson, err := stores.GetPersonById(oldPersonId, true)
// 	if err != nil {
// 		return nil, err
// 	}

// 	if oldPerson.Name != "" {
// 		currentPerson.Name = oldPerson.Name
// 	}

// 	if oldPerson.Email != "" {
// 		currentPerson.Email = oldPerson.Email
// 		emails := currentPerson.SecondaryEmails
// 		if emails == nil {
// 			emails = make([]string, 0)

// 		}

// 		if !utils.Contains(emails, oldPerson.Email) {
// 			emails = append(emails, oldPerson.Email)
// 			currentPerson.SecondaryEmails = emails
// 		}
// 	}

// 	if oldPerson.Phone != "" {
// 		currentPerson.Phone = oldPerson.Phone
// 	}

// 	if oldPerson.ProfilePicture != "" {
// 		currentPerson.ProfilePicture = oldPerson.ProfilePicture
// 	}

// 	// merge v2v details
// 	if oldPerson.V2VEnabled != 0 {
// 		currentPerson.V2VEnabled = oldPerson.V2VEnabled
// 	}

// 	if oldPerson.V2VPlan != 0 {
// 		currentPerson.V2VPlan = oldPerson.V2VPlan
// 	}

// 	if oldPerson.V2VPlanChangedAt != 0 {
// 		currentPerson.V2VPlanChangedAt = oldPerson.V2VPlanChangedAt
// 	}

// 	if oldPerson.V2VLimit != 0 {
// 		currentPerson.V2VLimit = oldPerson.V2VLimit
// 	}

// 	if oldPerson.V2VConsentUrl != "" {
// 		currentPerson.V2VConsentUrl = oldPerson.V2VConsentUrl
// 	}

// 	if oldPerson.V2VCloneOptionId != "" {
// 		currentPerson.V2VCloneOptionId = oldPerson.V2VCloneOptionId
// 	}

// 	if oldPerson.VoiceCloneUrl != "" {
// 		currentPerson.VoiceCloneUrl = oldPerson.VoiceCloneUrl
// 	}

// 	// single player mode
// 	if oldPerson.IsSinglePlayerModePerson != 0 {
// 		currentPerson.IsSinglePlayerModePerson = oldPerson.IsSinglePlayerModePerson
// 	}

// 	if oldPerson.HaveSinglePlayerAccess != 0 {
// 		currentPerson.HaveSinglePlayerAccess = oldPerson.HaveSinglePlayerAccess
// 	}

// 	if oldPerson.HavePermenantSpeakTogetherAccess != 0 {
// 		currentPerson.HavePermenantSpeakTogetherAccess = oldPerson.HavePermenantSpeakTogetherAccess
// 	}

// 	// referral code
// 	if oldPerson.ReferralCode != "" {
// 		currentPerson.ReferralCode = oldPerson.ReferralCode
// 	}

// 	// referred by
// 	if oldPerson.ReferredBy != "" {
// 		currentPerson.ReferredBy = oldPerson.ReferredBy
// 	}

// 	person, err := stores.UpdatePerson(currentPersonId, currentPerson)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	return person, nil
// }

// func UpdatePersonEmail(personId string, email string) error {
// 	log.Debugf("UpdatePersonEmail: personId: %s, email: %s", personId, email)

// 	_, err := stores.UpdatePersonEmail(personId, email)
// 	if err != nil {
// 		log.Error(err)
// 		return err
// 	}
// 	return nil
// }

// func IsPersonExistsWithMail(email string) bool {
// 	log.Debugf("IsPersonExistsWithMail: email: %s", email)

// 	criteria := make([]mmdb.Criterion, 0)
// 	criteria = append(criteria, mmdb.Criterion{
// 		Field:    "Email",
// 		Operator: "==",
// 		Value:    email,
// 	})

// 	criteria = append(criteria, mmdb.Criterion{
// 		Field:    "Status",
// 		Operator: "==",
// 		Value:    models.PERSON_STATUS_ACTIVE,
// 	})

// 	rows, err := mmdb.GetByMultipleCriteria(conf.TABLE_PERSONS, criteria)
// 	if err != nil {
// 		log.Error(err)
// 		return false
// 	}
// 	if rows.Len() > 0 {
// 		return true
// 	}

// 	return false
// }

// func SoftDeletePerson(personId string) error {
// 	log.Debugf("SoftDeletePerson: personId: %s", personId)

// 	// Pre-check: see if person has an active subscription before invoking cancellation
// 	hasActive := false
// 	if person, perr := GetPerson(personId); perr == nil {
// 		hasActive = (person.SubscriptionStatus == conf.SUBSCRIPTION_STATUS_ACTIVE)
// 	} else {
// 		log.Warnf("SoftDeletePerson: could not fetch person for subscription pre-check: %v", perr)
// 	}

// 	_, err := stores.DeletePerson(personId)
// 	if err != nil {
// 		log.Error(err)
// 		return err
// 	}

// 	// After soft delete, verify and cancel any active subscription
// 	if hasActive {
// 		go func(pid string) {
// 			cancelled, cancelErr, errorCode := VerifyAndCancelSubscription(pid)
// 			msg := fmt.Sprintf("SoftDeletePerson: VerifyAndCancelSubscription personId=%s cancelled=%t errorCode=%d", pid, cancelled, errorCode)
// 			if cancelErr != nil {
// 				msg = msg + ", err=" + cancelErr.Error()
// 			}
// 			InformViaSlack(msg)
// 		}(personId)
// 	}

// 	// todo: remove clone urls and other removable details

// 	return nil
// }

// func GetAllPersons() ([]*models.Person, error) {
// 	log.Debugf("GetAllPersons")

// 	// get all persons
// 	ctx := context.Background()
// 	iter := mmdb.Client.Collection(mmdb.GetCollectionName(conf.TABLE_PERSONS)).Documents(ctx)
// 	defer iter.Stop()

// 	persons := make([]*models.Person, 0)

// 	for {
// 		doc, err := iter.Next()
// 		if err == iterator.Done {
// 			break
// 		}
// 		if err != nil {
// 			return nil, err
// 		}
// 		person := new(models.Person)
// 		err = doc.DataTo(person)
// 		if err != nil {
// 			log.Error(err)
// 			continue
// 		}
// 		persons = append(persons, person)
// 	}

// 	return persons, nil
// }

// func AddFirebaseUserUid(personId string, firebaseUid string) (*models.Person, error) {
// 	log.Debugf("AddFirebaseUserUid: personId: %s, firebaseUid: %s", personId, firebaseUid)

// 	person, err := stores.AddFirebaseUserUid(personId, firebaseUid)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	return person, nil
// }
