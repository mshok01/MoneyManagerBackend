package services

import (
	"time"

	"github.com/moneymanager/moneymanager-backend/conf"
	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/glibdb"
	"github.com/moneymanager/moneymanager-backend/models"
	"github.com/moneymanager/moneymanager-backend/utils"
	log "github.com/sirupsen/logrus"
)

func CategoriesPing() string {
	return "pong! from categories service"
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
		AccessTo:     req.AccessTo,
		CategoryType: req.CategoryType,
		IsDefault:    req.IsDefault,
	}

	// Save to Firestore
	err := glibdb.Save(conf.TABLE_CATEGORIES, categoryID, category)
	if err != nil {
		log.Errorf("Error saving category to Firestore: %v", err)
		return nil, err
	}

	log.Debugf("Category created successfully with ID: %s", categoryID)
	return category, nil
}
