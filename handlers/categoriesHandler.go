package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func CategoriesPing(c echo.Context) error {
	log.Debugf("CategoriesPing handler called")
	response := services.CategoriesPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}

// CreateCategory handles POST request to create a new category
func CreateCategory(c echo.Context) error {
	log.Debugf("CreateCategory handler called")

	// Parse request body
	req := new(dto.CategoryCreateRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate required fields
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name is required"})
	}
	if req.CategoryType < 0 || req.CategoryType > 1 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CategoryType must be 0 (expense) or 1 (income)"})
	}

	// Call service to create category
	category, err := services.CreateCategory(req)
	if err != nil {
		log.Errorf("Error creating category: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to create category"})
	}

	log.Infof("Category created successfully: %s", category.ID)
	return c.JSON(http.StatusCreated, category)
}
