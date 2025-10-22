package stores

import (
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/moneymanager/moneymanager-backend/conf"
	"github.com/moneymanager/moneymanager-backend/mmdb"
	"github.com/moneymanager/moneymanager-backend/models"
	log "github.com/sirupsen/logrus"
)

// CategoryStore handles all storage and retrieval operations for categories
// with per-category locking to ensure only one operation happens at a time
type CategoryStore struct {
	// Global lock for managing per-category locks
	globalMutex sync.RWMutex
	// Map of category ID to its individual lock
	categoryLocks map[string]*sync.Mutex
}

// NewCategoryStore creates a new instance of CategoryStore
func NewCategoryStore() *CategoryStore {
	return &CategoryStore{
		categoryLocks: make(map[string]*sync.Mutex),
	}
}

// getCategoryLock returns the lock for a specific category ID, creating one if it doesn't exist
func (cs *CategoryStore) getCategoryLock(categoryID string) *sync.Mutex {
	cs.globalMutex.Lock()
	defer cs.globalMutex.Unlock()

	if lock, exists := cs.categoryLocks[categoryID]; exists {
		return lock
	}

	// Create a new lock for this category
	newLock := &sync.Mutex{}
	cs.categoryLocks[categoryID] = newLock
	return newLock
}

// withLockedCategory is a helper method that handles locking, getting, modifying, and saving a category
// It takes a category ID, operation name, and a function that modifies the category
// The function automatically handles locking, fetching, applying changes, updating timestamp, and saving
func (cs *CategoryStore) withLockedCategory(categoryID string, operationName string, fn func(*models.Category) error) (*models.Category, error) {
	if categoryID == "" {
		return nil, errors.New("category ID cannot be empty")
	}
	if operationName == "" {
		return nil, errors.New("operation name cannot be empty")
	}
	if fn == nil {
		return nil, errors.New("operation function cannot be nil")
	}

	// Acquire lock for this specific category
	lock := cs.getCategoryLock(categoryID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Starting operation '%s' for category ID: %s", operationName, categoryID)

	// Get the current category
	category := &models.Category{}
	err := mmdb.Get(conf.TABLE_CATEGORIES, categoryID, category)
	if err != nil {
		log.Errorf("Error retrieving category %s: %v", categoryID, err)
		return nil, err
	}

	// Apply the operation function
	err = fn(category)
	if err != nil {
		log.Errorf("Error applying operation '%s' to category %s: %v", operationName, categoryID, err)
		return nil, err
	}

	// Update the timestamp (but not createdAt)
	category.UpdatedAt = time.Now().UTC().UnixMilli()
	category.Version++

	// Save the updated category
	err = mmdb.Save(conf.TABLE_CATEGORIES, categoryID, category)
	if err != nil {
		log.Errorf("Error saving category %s after operation '%s': %v", categoryID, operationName, err)
		return nil, err
	}

	log.Infof("Operation '%s' completed successfully for category %s", operationName, categoryID)
	return category, nil
}

// SaveCategory saves a category to Firestore with locking
func (cs *CategoryStore) SaveCategory(category *models.Category) error {
	if category == nil {
		return errors.New("category cannot be nil")
	}
	if category.ID == "" {
		return errors.New("category ID cannot be empty")
	}

	// Acquire lock for this specific category
	lock := cs.getCategoryLock(category.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Saving category with ID: %s", category.ID)

	// Initialize version to 1 for new categories
	category.Version = 1

	// Set timestamps if not already set
	now := time.Now().UTC().UnixMilli()
	if category.CreatedAt == 0 {
		category.CreatedAt = now
	}
	if category.UpdatedAt == 0 {
		category.UpdatedAt = now
	}

	err := mmdb.Save(conf.TABLE_CATEGORIES, category.ID, category)
	if err != nil {
		log.Errorf("Error saving category %s to Firestore: %v", category.ID, err)
		return err
	}

	log.Infof("Category %s saved successfully", category.ID)
	return nil
}

// GetCategory retrieves a category from Firestore with locking
func (cs *CategoryStore) GetCategory(categoryID string) (*models.Category, error) {
	if categoryID == "" {
		return nil, errors.New("category ID cannot be empty")
	}

	// Acquire lock for this specific category
	lock := cs.getCategoryLock(categoryID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Retrieving category with ID: %s", categoryID)

	category := &models.Category{}
	err := mmdb.Get(conf.TABLE_CATEGORIES, categoryID, category)
	if err != nil {
		log.Errorf("Error retrieving category %s from Firestore: %v", categoryID, err)
		return nil, err
	}

	log.Debugf("Category %s retrieved successfully", categoryID)
	return category, nil
}

// UpdateCategory updates a category in Firestore with locking
func (cs *CategoryStore) UpdateCategory(category *models.Category) error {
	if category == nil {
		return errors.New("category cannot be nil")
	}
	if category.ID == "" {
		return errors.New("category ID cannot be empty")
	}

	// Acquire lock for this specific category
	lock := cs.getCategoryLock(category.ID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Updating category with ID: %s", category.ID)

	err := mmdb.UpdateByID(conf.TABLE_CATEGORIES, category.ID, category)
	if err != nil {
		log.Errorf("Error updating category %s in Firestore: %v", category.ID, err)
		return err
	}

	log.Infof("Category %s updated successfully", category.ID)
	return nil
}

// DeleteCategory deletes a category from Firestore with locking
func (cs *CategoryStore) DeleteCategory(categoryID string) error {
	if categoryID == "" {
		return errors.New("category ID cannot be empty")
	}

	// Acquire lock for this specific category
	lock := cs.getCategoryLock(categoryID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Deleting category with ID: %s", categoryID)

	err := mmdb.DeleteByID(conf.TABLE_CATEGORIES, categoryID)
	if err != nil {
		log.Errorf("Error deleting category %s from Firestore: %v", categoryID, err)
		return err
	}

	log.Infof("Category %s deleted successfully", categoryID)
	return nil
}

// ExistsCategory checks if a category exists with locking
func (cs *CategoryStore) ExistsCategory(categoryID string) bool {
	if categoryID == "" {
		return false
	}

	// Acquire lock for this specific category
	lock := cs.getCategoryLock(categoryID)
	lock.Lock()
	defer lock.Unlock()

	log.Debugf("Checking if category exists: %s", categoryID)

	exists := mmdb.Exists(conf.TABLE_CATEGORIES, categoryID)
	log.Debugf("Category %s exists: %v", categoryID, exists)
	return exists
}

// UpdateCategoryName updates only the name field of a category
func (cs *CategoryStore) UpdateCategoryName(categoryID string, name string) (*models.Category, error) {
	if name == "" {
		return nil, errors.New("category name cannot be empty")
	}

	return cs.withLockedCategory(categoryID, "UpdateCategoryName", func(category *models.Category) error {
		category.Name = name
		return nil
	})
}

// UpdateCategoryDescription updates only the description field of a category
func (cs *CategoryStore) UpdateCategoryDescription(categoryID string, description string) (*models.Category, error) {
	return cs.withLockedCategory(categoryID, "UpdateCategoryDescription", func(category *models.Category) error {
		category.Description = description
		return nil
	})
}

// UpdateCategoryIcon updates only the icon field of a category
func (cs *CategoryStore) UpdateCategoryIcon(categoryID string, icon string) (*models.Category, error) {
	return cs.withLockedCategory(categoryID, "UpdateCategoryIcon", func(category *models.Category) error {
		category.Icon = icon
		return nil
	})
}

// UpdateCategoryColor updates only the color field of a category
func (cs *CategoryStore) UpdateCategoryColor(categoryID string, color string) (*models.Category, error) {
	return cs.withLockedCategory(categoryID, "UpdateCategoryColor", func(category *models.Category) error {
		category.Color = color
		return nil
	})
}

// UpdateCategoryIsDefault updates only the isDefault field of a category
func (cs *CategoryStore) UpdateCategoryIsDefault(categoryID string, isDefault bool) (*models.Category, error) {
	return cs.withLockedCategory(categoryID, "UpdateCategoryIsDefault", func(category *models.Category) error {
		category.IsDefault = isDefault
		return nil
	})
}

// UpdateCategoryIsActive updates only the isActive field of a category
func (cs *CategoryStore) UpdateCategoryIsActive(categoryID string, isActive int) (*models.Category, error) {
	if isActive < 0 || isActive > 1 {
		return nil, errors.New("isActive must be 0 or 1")
	}

	return cs.withLockedCategory(categoryID, "UpdateCategoryIsActive", func(category *models.Category) error {
		category.IsActive = isActive
		return nil
	})
}

// UpdateCategoryAccessTo updates only the accessTo field of a category
func (cs *CategoryStore) UpdateCategoryAccessTo(categoryID string, accessTo []string) (*models.Category, error) {
	return cs.withLockedCategory(categoryID, "UpdateCategoryAccessTo", func(category *models.Category) error {
		category.AccessTo = accessTo
		return nil
	})
}

// UpdateCategoryFields updates multiple fields of a category at once
// Only updates fields that are provided (non-empty strings or non-nil slices)
func (cs *CategoryStore) UpdateCategoryFields(categoryID string, name, description, icon, color string, accessTo []string) (*models.Category, error) {
	return cs.withLockedCategory(categoryID, "UpdateCategoryFields", func(category *models.Category) error {
		if name != "" {
			category.Name = name
		}
		category.Description = description
		category.Icon = icon
		category.Color = color
		if accessTo != nil {
			category.AccessTo = accessTo
		}
		return nil
	})
}

// GetAllActiveCategories retrieves all active categories from Firestore
func (cs *CategoryStore) GetAllActiveCategories() ([]*models.Category, error) {
	log.Debugf("Retrieving all active categories")

	// Query for all active categories (IsActive = 1)
	rows, err := mmdb.GetRecordsGivenCondition(conf.TABLE_CATEGORIES, "IsActive", 1, "==")
	if err != nil {
		log.Errorf("Error retrieving active categories: %v", err)
		return nil, err
	}

	// Convert list.List to []*models.Category
	var categories []*models.Category
	for e := rows.Front(); e != nil; e = e.Next() {
		cat := &models.Category{}
		// Convert map to Category struct
		if data, ok := e.Value.(map[string]interface{}); ok {
			// Use JSON marshaling to convert map to struct
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, cat)
			categories = append(categories, cat)
		}
	}

	log.Debugf("All active categories retrieved successfully, count: %d", len(categories))
	return categories, nil
}

// GetUserAccessibleCategories retrieves categories accessible to a user using two optimized queries
// Query 1: All default active categories (IsDefault = true AND IsActive = 1)
// Query 2: All active categories where user is in AccessTo (AccessTo contains userId AND IsActive = 1)
// Returns merged results with duplicates removed
func (cs *CategoryStore) GetUserAccessibleCategories(userID string) ([]*models.Category, error) {
	log.Debugf("Retrieving accessible categories for user %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	// Query 1: Get all default active categories
	defaultCriteria := []mmdb.Criterion{
		{Field: "IsDefault", Value: true, Operator: "=="},
		{Field: "IsActive", Value: 1, Operator: "=="},
	}
	defaultRows, err := mmdb.GetByMultipleCriteria(conf.TABLE_CATEGORIES, defaultCriteria)
	if err != nil {
		log.Errorf("Error retrieving default categories: %v", err)
		return nil, err
	}

	// Query 2: Get all active categories where user is in AccessTo
	userRows, err := mmdb.GetRecordsGivenCondition(conf.TABLE_CATEGORIES, "AccessTo", userID, "array-contains")
	if err != nil {
		log.Errorf("Error retrieving user categories for %s: %v", userID, err)
		return nil, err
	}

	// Merge results and remove duplicates using a map
	categoryMap := make(map[string]*models.Category)

	// Process default categories
	for e := defaultRows.Front(); e != nil; e = e.Next() {
		cat := &models.Category{}
		if data, ok := e.Value.(map[string]interface{}); ok {
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, cat)
			if cat.ID != "" {
				categoryMap[cat.ID] = cat
			}
		}
	}

	// Process user categories (will overwrite duplicates, but they're the same)
	for e := userRows.Front(); e != nil; e = e.Next() {
		cat := &models.Category{}
		if data, ok := e.Value.(map[string]interface{}); ok {
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, cat)
			if cat.ID != "" && cat.IsActive == 1 {
				categoryMap[cat.ID] = cat
			}
		}
	}

	// Convert map to slice
	categories := make([]*models.Category, 0, len(categoryMap))
	for _, cat := range categoryMap {
		categories = append(categories, cat)
	}

	log.Debugf("Accessible categories for user %s retrieved successfully, count: %d", userID, len(categories))
	return categories, nil
}
