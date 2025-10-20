package services

import (
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/moneymanager/moneymanager-backend/conf"
	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/mmdb"
	"github.com/moneymanager/moneymanager-backend/models"
	"github.com/moneymanager/moneymanager-backend/stores"
	"github.com/moneymanager/moneymanager-backend/utils"
	log "github.com/sirupsen/logrus"
)

func CategoriesPing() string {
	return "pong! from categories service"
}

// GetDefaultCategories retrieves all default categories
func GetDefaultCategories() ([]*models.Category, error) {
	log.Debugf("GetDefaultCategories service called")

	// Query for categories where IsDefault = true and IsActive = 1
	// Using mmdb.GetByMultipleCriteria for multiple conditions
	criteria := []mmdb.Criterion{
		{Field: "IsDefault", Value: true, Operator: "=="},
		{Field: "IsActive", Value: 1, Operator: "=="},
	}

	rows, err := mmdb.GetByMultipleCriteria(conf.TABLE_CATEGORIES, criteria)
	if err != nil {
		log.Errorf("Error retrieving default categories: %v", err)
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

	log.Debugf("Default categories retrieved successfully, count: %d", len(categories))
	return categories, nil
}

// GetCategories retrieves all categories accessible to a user (user's categories + default categories)
func GetCategories(userID string) ([]*models.Category, error) {
	log.Debugf("GetCategories service called for userID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	// Query for all active categories
	rows, err := mmdb.GetRecordsGivenCondition(conf.TABLE_CATEGORIES, "IsActive", 1, "==")
	if err != nil {
		log.Errorf("Error retrieving categories: %v", err)
		return nil, err
	}

	// Convert list.List to []*models.Category and filter
	var userCategories []*models.Category
	for e := rows.Front(); e != nil; e = e.Next() {
		cat := &models.Category{}
		// Convert map to Category struct
		if data, ok := e.Value.(map[string]interface{}); ok {
			// Use JSON marshaling to convert map to struct
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, cat)

			// Filter categories that are either:
			// 1. Default categories (IsDefault = true)
			// 2. Categories where user is in AccessTo list
			if cat.IsDefault || slices.Contains(cat.AccessTo, userID) {
				userCategories = append(userCategories, cat)
			}
		}
	}

	log.Debugf("Categories retrieved successfully for user %s, count: %d", userID, len(userCategories))
	return userCategories, nil
}

// CreateCategory creates a new category and stores it in Firestore
func CreateCategory(req *dto.CategoryCreateRequest) (*models.Category, error) {
	log.Debugf("CreateCategory service called with request: %+v", req)

	// Generate ID if not provided
	categoryID := req.ID
	if categoryID == "" {
		categoryID = utils.GenerateId()
	}

	// Get current timestamp in milliseconds
	now := time.Now().UTC().UnixMilli()

	// Initialize AccessTo as empty slice if not provided
	accessTo := req.AccessTo
	if accessTo == nil {
		accessTo = []string{}
	}

	// Create category model
	category := &models.Category{
		ID:           categoryID,
		Name:         req.Name,
		Description:  req.Description,
		Icon:         req.Icon,
		Color:        req.Color,
		IsActive:     1,             // Default to active
		CreatedBy:    req.CreatedBy, // User ID creating this category (empty = default category)
		CreatedAt:    now,
		UpdatedAt:    now,
		AccessTo:     accessTo,
		CategoryType: req.CategoryType,
		IsDefault:    req.IsDefault,
	}

	// Save to Firestore using the store (which handles version initialization)
	categoryStore := stores.NewCategoryStore()
	err := categoryStore.SaveCategory(category)
	if err != nil {
		log.Errorf("Error saving category to Firestore: %v", err)
		return nil, err
	}

	log.Debugf("Category created successfully with ID: %s", categoryID)
	return category, nil
}

// DeleteCategory marks a category as inactive if the user has access to it
func DeleteCategory(categoryID string, userID string) (*models.Category, error) {
	log.Debugf("DeleteCategory service called with categoryID: %s, userID: %s", categoryID, userID)

	// Get the category store
	categoryStore := stores.NewCategoryStore()

	// Retrieve the category
	category, err := categoryStore.GetCategory(categoryID)
	if err != nil {
		log.Errorf("Error retrieving category %s: %v", categoryID, err)
		return nil, err
	}

	// Verify if user is in accessTo list
	if !slices.Contains(category.AccessTo, userID) {
		log.Warnf("User %s does not have access to category %s", userID, categoryID)
		return nil, errors.New("user does not have access to this category")
	}

	// Mark category as inactive (isActive = 0)
	updatedCategory, err := categoryStore.UpdateCategoryIsActive(categoryID, 0)
	if err != nil {
		log.Errorf("Error marking category %s as inactive: %v", categoryID, err)
		return nil, err
	}

	log.Infof("Category %s marked as inactive by user %s", categoryID, userID)
	return updatedCategory, nil
}

// UpdateCategoryName updates the name of a category if the user has access to it
func UpdateCategoryName(categoryID string, userID string, name string) (*models.Category, error) {
	log.Debugf("UpdateCategoryName service called with categoryID: %s, userID: %s, name: %s", categoryID, userID, name)

	if name == "" {
		return nil, errors.New("category name cannot be empty")
	}

	// Verify user access
	categoryStore := stores.NewCategoryStore()
	category, err := categoryStore.GetCategory(categoryID)
	if err != nil {
		log.Errorf("Error retrieving category %s: %v", categoryID, err)
		return nil, err
	}

	if !slices.Contains(category.AccessTo, userID) {
		log.Warnf("User %s does not have access to category %s", userID, categoryID)
		return nil, errors.New("user does not have access to this category")
	}

	// Update name
	updatedCategory, err := categoryStore.UpdateCategoryName(categoryID, name)
	if err != nil {
		log.Errorf("Error updating category name %s: %v", categoryID, err)
		return nil, err
	}

	log.Infof("Category %s name updated by user %s", categoryID, userID)
	return updatedCategory, nil
}

// UpdateCategoryDescription updates the description of a category if the user has access to it
func UpdateCategoryDescription(categoryID string, userID string, description string) (*models.Category, error) {
	log.Debugf("UpdateCategoryDescription service called with categoryID: %s, userID: %s", categoryID, userID)

	// Verify user access
	categoryStore := stores.NewCategoryStore()
	category, err := categoryStore.GetCategory(categoryID)
	if err != nil {
		log.Errorf("Error retrieving category %s: %v", categoryID, err)
		return nil, err
	}

	if !slices.Contains(category.AccessTo, userID) {
		log.Warnf("User %s does not have access to category %s", userID, categoryID)
		return nil, errors.New("user does not have access to this category")
	}

	// Update description
	updatedCategory, err := categoryStore.UpdateCategoryDescription(categoryID, description)
	if err != nil {
		log.Errorf("Error updating category description %s: %v", categoryID, err)
		return nil, err
	}

	log.Infof("Category %s description updated by user %s", categoryID, userID)
	return updatedCategory, nil
}

// UpdateCategoryIcon updates the icon of a category if the user has access to it
func UpdateCategoryIcon(categoryID string, userID string, icon string) (*models.Category, error) {
	log.Debugf("UpdateCategoryIcon service called with categoryID: %s, userID: %s, icon: %s", categoryID, userID, icon)

	// Verify user access
	categoryStore := stores.NewCategoryStore()
	category, err := categoryStore.GetCategory(categoryID)
	if err != nil {
		log.Errorf("Error retrieving category %s: %v", categoryID, err)
		return nil, err
	}

	if !slices.Contains(category.AccessTo, userID) {
		log.Warnf("User %s does not have access to category %s", userID, categoryID)
		return nil, errors.New("user does not have access to this category")
	}

	// Update icon
	updatedCategory, err := categoryStore.UpdateCategoryIcon(categoryID, icon)
	if err != nil {
		log.Errorf("Error updating category icon %s: %v", categoryID, err)
		return nil, err
	}

	log.Infof("Category %s icon updated by user %s", categoryID, userID)
	return updatedCategory, nil
}

// UpdateCategoryColor updates the color of a category if the user has access to it
func UpdateCategoryColor(categoryID string, userID string, color string) (*models.Category, error) {
	log.Debugf("UpdateCategoryColor service called with categoryID: %s, userID: %s, color: %s", categoryID, userID, color)

	// Verify user access
	categoryStore := stores.NewCategoryStore()
	category, err := categoryStore.GetCategory(categoryID)
	if err != nil {
		log.Errorf("Error retrieving category %s: %v", categoryID, err)
		return nil, err
	}

	if !slices.Contains(category.AccessTo, userID) {
		log.Warnf("User %s does not have access to category %s", userID, categoryID)
		return nil, errors.New("user does not have access to this category")
	}

	// Update color
	updatedCategory, err := categoryStore.UpdateCategoryColor(categoryID, color)
	if err != nil {
		log.Errorf("Error updating category color %s: %v", categoryID, err)
		return nil, err
	}

	log.Infof("Category %s color updated by user %s", categoryID, userID)
	return updatedCategory, nil
}

// UpdateCategoryAccessTo updates the accessTo list of a category if the user has access to it
func UpdateCategoryAccessTo(categoryID string, userID string, accessTo []string) (*models.Category, error) {
	log.Debugf("UpdateCategoryAccessTo service called with categoryID: %s, userID: %s", categoryID, userID)

	// Verify user access
	categoryStore := stores.NewCategoryStore()
	category, err := categoryStore.GetCategory(categoryID)
	if err != nil {
		log.Errorf("Error retrieving category %s: %v", categoryID, err)
		return nil, err
	}

	if !slices.Contains(category.AccessTo, userID) {
		log.Warnf("User %s does not have access to category %s", userID, categoryID)
		return nil, errors.New("user does not have access to this category")
	}

	// Initialize accessTo as empty slice if nil
	if accessTo == nil {
		accessTo = []string{}
	}

	// Update accessTo
	updatedCategory, err := categoryStore.UpdateCategoryAccessTo(categoryID, accessTo)
	if err != nil {
		log.Errorf("Error updating category accessTo %s: %v", categoryID, err)
		return nil, err
	}

	log.Infof("Category %s accessTo updated by user %s", categoryID, userID)
	return updatedCategory, nil
}
