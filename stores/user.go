package stores

import (
	"errors"
	"sync"
	"time"

	"github.com/moneymanager/moneymanager-backend/conf"
	"github.com/moneymanager/moneymanager-backend/mmdb"
	"github.com/moneymanager/moneymanager-backend/models"
	log "github.com/sirupsen/logrus"
)

// UserStore handles all storage and retrieval operations for users
// with per-user locking to ensure only one operation happens at a time
type UserStore struct {
	globalMutex sync.RWMutex
	userLocks   map[string]*sync.Mutex
}

// NewUserStore creates a new instance of UserStore
func NewUserStore() *UserStore {
	return &UserStore{
		userLocks: make(map[string]*sync.Mutex),
	}
}

// getUserLock returns the lock for a specific user ID, creating one if it doesn't exist
func (us *UserStore) getUserLock(userID string) *sync.Mutex {
	us.globalMutex.Lock()
	defer us.globalMutex.Unlock()

	if lock, exists := us.userLocks[userID]; exists {
		return lock
	}

	newLock := &sync.Mutex{}
	us.userLocks[userID] = newLock
	return newLock
}

// withLockedUser is a helper method that handles locking, getting, modifying, and saving a user
func (us *UserStore) withLockedUser(userID string, operationName string, fn func(*models.User) error) (*models.User, error) {
	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}
	if operationName == "" {
		return nil, errors.New("operation name cannot be empty")
	}
	if fn == nil {
		return nil, errors.New("operation function cannot be nil")
	}

	lock := us.getUserLock(userID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Starting operation '%s' for user ID: %s", operationName, userID)

	user := &models.User{}
	err := mmdb.Get(conf.TABLE_USERS, userID, user)
	if err != nil {
		log.Errorf("Error retrieving user %s: %v", userID, err)
		return nil, err
	}

	err = fn(user)
	if err != nil {
		log.Errorf("Error applying operation '%s' to user %s: %v", operationName, userID, err)
		return nil, err
	}

	user.UpdatedAt = time.Now().UTC().UnixMilli()
	user.Version++

	err = mmdb.Save(conf.TABLE_USERS, userID, user)
	if err != nil {
		log.Errorf("Error saving user %s after operation '%s': %v", userID, operationName, err)
		return nil, err
	}

	log.Infof("Operation '%s' completed successfully for user %s", operationName, userID)
	return user, nil
}

// SaveUser saves a user to Firestore with locking
func (us *UserStore) SaveUser(user *models.User) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}
	if user.ID == "" {
		return errors.New("user ID cannot be empty")
	}

	lock := us.getUserLock(user.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Saving user with ID: %s", user.ID)

	// Initialize version to 1 for new users
	user.Version = 1

	// Set timestamps if not already set
	now := time.Now().UTC().UnixMilli()
	if user.CreatedAt == 0 {
		user.CreatedAt = now
	}
	if user.UpdatedAt == 0 {
		user.UpdatedAt = now
	}

	err := mmdb.Save(conf.TABLE_USERS, user.ID, user)
	if err != nil {
		log.Errorf("Error saving user %s to Firestore: %v", user.ID, err)
		return err
	}

	log.Infof("User %s saved successfully", user.ID)
	return nil
}

// GetUser retrieves a user from Firestore with locking
func (us *UserStore) GetUser(userID string) (*models.User, error) {
	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	lock := us.getUserLock(userID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Retrieving user with ID: %s", userID)

	user := &models.User{}
	err := mmdb.Get(conf.TABLE_USERS, userID, user)
	if err != nil {
		log.Errorf("Error retrieving user %s from Firestore: %v", userID, err)
		return nil, err
	}

	log.Debugf("User %s retrieved successfully", userID)
	return user, nil
}

// UpdateUser updates a user in Firestore with locking
func (us *UserStore) UpdateUser(user *models.User) error {
	if user == nil {
		return errors.New("user cannot be nil")
	}
	if user.ID == "" {
		return errors.New("user ID cannot be empty")
	}

	lock := us.getUserLock(user.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Updating user with ID: %s", user.ID)

	err := mmdb.UpdateByID(conf.TABLE_USERS, user.ID, user)
	if err != nil {
		log.Errorf("Error updating user %s in Firestore: %v", user.ID, err)
		return err
	}

	log.Infof("User %s updated successfully", user.ID)
	return nil
}

// DeleteUser deletes a user from Firestore with locking
func (us *UserStore) DeleteUser(userID string) error {
	if userID == "" {
		return errors.New("user ID cannot be empty")
	}

	lock := us.getUserLock(userID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Deleting user with ID: %s", userID)

	err := mmdb.DeleteByID(conf.TABLE_USERS, userID)
	if err != nil {
		log.Errorf("Error deleting user %s from Firestore: %v", userID, err)
		return err
	}

	log.Infof("User %s deleted successfully", userID)
	return nil
}

// ExistsUser checks if a user exists with locking
func (us *UserStore) ExistsUser(userID string) bool {
	if userID == "" {
		return false
	}

	lock := us.getUserLock(userID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Checking if user exists: %s", userID)

	exists := mmdb.Exists(conf.TABLE_USERS, userID)
	log.Debugf("User %s exists: %v", userID, exists)
	return exists
}

// UpdateUserName updates only the name field of a user
func (us *UserStore) UpdateUserName(userID string, name string) (*models.User, error) {
	if name == "" {
		return nil, errors.New("user name cannot be empty")
	}

	return us.withLockedUser(userID, "UpdateUserName", func(user *models.User) error {
		user.Name = name
		return nil
	})
}

// UpdateUserEmail updates only the email field of a user
func (us *UserStore) UpdateUserEmail(userID string, email string) (*models.User, error) {
	if email == "" {
		return nil, errors.New("user email cannot be empty")
	}

	return us.withLockedUser(userID, "UpdateUserEmail", func(user *models.User) error {
		user.Email = email
		return nil
	})
}

// UpdateUserProfilePic updates only the profilePic field of a user
func (us *UserStore) UpdateUserProfilePic(userID string, profilePic string) (*models.User, error) {
	return us.withLockedUser(userID, "UpdateUserProfilePic", func(user *models.User) error {
		user.ProfilePic = profilePic
		return nil
	})
}

// UpdateUserCurrency updates only the currency fields of a user
func (us *UserStore) UpdateUserCurrency(userID string, currencyCode string, currencyName string) (*models.User, error) {
	if currencyCode == "" {
		return nil, errors.New("currency code cannot be empty")
	}

	return us.withLockedUser(userID, "UpdateUserCurrency", func(user *models.User) error {
		user.CurrencyCode = currencyCode
		user.CurrencyName = currencyName
		return nil
	})
}

// UpdateUserIsActive updates only the isActive field of a user
func (us *UserStore) UpdateUserIsActive(userID string, isActive int) (*models.User, error) {
	if isActive < 0 || isActive > 2 {
		return nil, errors.New("isActive must be 0, 1, or 2")
	}

	return us.withLockedUser(userID, "UpdateUserIsActive", func(user *models.User) error {
		user.IsActive = isActive
		return nil
	})
}

// UpdateUserFirebaseUID updates only the firebaseUID field of a user
func (us *UserStore) UpdateUserFirebaseUID(userID string, firebaseUID string) (*models.User, error) {
	if firebaseUID == "" {
		return nil, errors.New("firebase UID cannot be empty")
	}

	return us.withLockedUser(userID, "UpdateUserFirebaseUID", func(user *models.User) error {
		user.FirebaseUID = firebaseUID
		return nil
	})
}

func (us *UserStore) UpdateUserPersonalDetails(userID string, email string, name string, pic string) (*models.User, error) {
	return us.withLockedUser(userID, "UpdateUserPersonalDetails", func(user *models.User) error {
		user.Email = email
		user.Name = name
		user.ProfilePic = pic
		return nil
	})
}
