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

// GetCategories retrieves all categories accessible to a user using optimized queries
// Uses two queries: one for default categories, one for user-accessible categories
// This is more efficient than fetching all categories and filtering client-side
func GetCategories(userID string) ([]*models.Category, error) {
	log.Debugf("GetCategories service called for userID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	// Get categories accessible to user using optimized two-query approach
	categoryStore := stores.NewCategoryStore()
	categories, err := categoryStore.GetUserAccessibleCategories(userID)
	if err != nil {
		log.Errorf("Error retrieving categories: %v", err)
		return nil, err
	}

	log.Debugf("Categories retrieved successfully for user %s, count: %d", userID, len(categories))
	return categories, nil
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
		if req.CreatedBy != "" {
			accessTo = append(accessTo, req.CreatedBy)
		}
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

// BulkCreateCategories creates multiple categories in bulk
func BulkCreateCategories(req *dto.BulkCreateCategoriesRequest) (*dto.BulkCreateCategoriesResponse, error) {
	log.Debugf("BulkCreateCategories service called with %d categories", len(req.Categories))

	response := &dto.BulkCreateCategoriesResponse{
		Categories: make([]*dto.CategoryCreateResponse, 0),
		Errors:     make([]dto.BulkCreateError, 0),
	}

	categoryStore := stores.NewCategoryStore()
	now := time.Now().UTC().UnixMilli()

	for index, catReq := range req.Categories {
		// Validate required fields
		if catReq.Name == "" {
			response.FailedCount++
			response.Errors = append(response.Errors, dto.BulkCreateError{
				Index: index,
				Name:  catReq.Name,
				Error: "Name is required",
			})
			continue
		}

		if catReq.CategoryType < 0 || catReq.CategoryType > 1 {
			response.FailedCount++
			response.Errors = append(response.Errors, dto.BulkCreateError{
				Index: index,
				Name:  catReq.Name,
				Error: "CategoryType must be 0 (expense) or 1 (income)",
			})
			continue
		}

		// Generate ID if not provided
		categoryID := catReq.ID
		if categoryID == "" {
			categoryID = utils.GenerateId()
		}

		// Initialize AccessTo as empty slice if not provided
		accessTo := catReq.AccessTo
		if accessTo == nil {
			accessTo = []string{}
			if catReq.CreatedBy != "" {
				accessTo = append(accessTo, catReq.CreatedBy)
			}
		}

		// Create category model
		category := &models.Category{
			ID:           categoryID,
			Name:         catReq.Name,
			Description:  catReq.Description,
			Icon:         catReq.Icon,
			Color:        catReq.Color,
			IsActive:     1,
			CreatedBy:    catReq.CreatedBy,
			CreatedAt:    now,
			UpdatedAt:    now,
			AccessTo:     accessTo,
			CategoryType: catReq.CategoryType,
			IsDefault:    catReq.IsDefault,
		}

		// Save to Firestore
		err := categoryStore.SaveCategory(category)
		if err != nil {
			log.Errorf("Error saving category %s: %v", categoryID, err)
			response.FailedCount++
			response.Errors = append(response.Errors, dto.BulkCreateError{
				Index: index,
				Name:  catReq.Name,
				Error: err.Error(),
			})
			continue
		}

		// Add to successful responses
		response.CreatedCount++
		response.Categories = append(response.Categories, &dto.CategoryCreateResponse{
			ID:           category.ID,
			Name:         category.Name,
			Description:  category.Description,
			Icon:         category.Icon,
			Color:        category.Color,
			IsActive:     category.IsActive,
			CreatedBy:    category.CreatedBy,
			CreatedAt:    category.CreatedAt,
			UpdatedAt:    category.UpdatedAt,
			AccessTo:     category.AccessTo,
			CategoryType: category.CategoryType,
			IsDefault:    category.IsDefault,
			Version:      category.Version,
		})

		log.Debugf("Category created successfully in bulk: %s", categoryID)
	}

	log.Infof("BulkCreateCategories completed: %d created, %d failed", response.CreatedCount, response.FailedCount)
	return response, nil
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

// UpdateCategory updates multiple fields of a category at once
func UpdateCategory(categoryID string, userID string, req *dto.UpdateCategoryRequest) (*models.Category, error) {
	log.Debugf("UpdateCategory service called with categoryID: %s, userID: %s", categoryID, userID)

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

	// Update using store method
	updatedCategory, err := categoryStore.UpdateCategoryFields(
		categoryID,
		req.Name,
		req.Description,
		req.Icon,
		req.Color,
		req.AccessTo,
	)
	if err != nil {
		log.Errorf("Error updating category: %v", err)
		return nil, err
	}

	log.Infof("Category %s updated by user %s", categoryID, userID)
	return updatedCategory, nil
}
