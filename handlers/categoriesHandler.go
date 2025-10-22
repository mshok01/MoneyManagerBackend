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

// GetDefaultCategories handles GET request to retrieve default categories
func GetDefaultCategories(c echo.Context) error {
	log.Debugf("GetDefaultCategories handler called")

	// Call service to get default categories
	categories, err := services.GetDefaultCategories()
	if err != nil {
		log.Errorf("Error retrieving default categories: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve default categories"})
	}

	log.Infof("Default categories retrieved successfully, count: %d", len(categories))
	return c.JSON(http.StatusOK, categories)
}

// GetCategories handles GET request to retrieve user's categories and default categories
func GetCategories(c echo.Context) error {
	log.Debugf("GetCategories handler called")

	// Get user ID from context (set by JWT middleware)
	userID, ok := c.Get("UserId").(string)
	if !ok || userID == "" {
		log.Errorf("User ID not found in context")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	// Call service to get categories
	categories, err := services.GetCategories(userID)
	if err != nil {
		log.Errorf("Error retrieving categories: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve categories"})
	}

	log.Infof("Categories retrieved successfully for user %s, count: %d", userID, len(categories))
	return c.JSON(http.StatusOK, categories)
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

// BulkCreateCategories handles POST request to bulk create categories
func BulkCreateCategories(c echo.Context) error {
	log.Debugf("BulkCreateCategories handler called")

	// Parse request body
	req := new(dto.BulkCreateCategoriesRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate request
	if len(req.Categories) == 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Categories array cannot be empty"})
	}

	// Call service to bulk create categories
	response, err := services.BulkCreateCategories(req)
	if err != nil {
		log.Errorf("Error bulk creating categories: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to bulk create categories"})
	}

	log.Infof("Bulk create categories completed: %d created, %d failed", response.CreatedCount, response.FailedCount)
	return c.JSON(http.StatusCreated, response)
}

// DeleteCategory handles DELETE request to mark a category as inactive
func DeleteCategory(c echo.Context) error {
	log.Debugf("DeleteCategory handler called")

	// Get categoryId from URL parameter
	categoryID := c.Param("id")
	if categoryID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Category ID is required"})
	}

	// Parse request body to get userId
	req := new(dto.DeleteCategoryRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate userId
	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	// Call service to delete category
	category, err := services.DeleteCategory(categoryID, req.UserID)
	if err != nil {
		log.Errorf("Error deleting category: %v", err)
		if err.Error() == "user does not have access to this category" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete category"})
	}

	log.Infof("Category deleted successfully: %s", category.ID)
	return c.JSON(http.StatusOK, category)
}

// UpdateCategoryName handles PATCH request to update category name
func UpdateCategoryName(c echo.Context) error {
	log.Debugf("UpdateCategoryName handler called")

	categoryID := c.Param("id")
	if categoryID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Category ID is required"})
	}

	req := new(dto.UpdateCategoryNameRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Name is required"})
	}

	category, err := services.UpdateCategoryName(categoryID, req.UserID, req.Name)
	if err != nil {
		log.Errorf("Error updating category name: %v", err)
		if err.Error() == "user does not have access to this category" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update category name"})
	}

	log.Infof("Category name updated successfully: %s", category.ID)
	return c.JSON(http.StatusOK, category)
}

// UpdateCategoryDescription handles PATCH request to update category description
func UpdateCategoryDescription(c echo.Context) error {
	log.Debugf("UpdateCategoryDescription handler called")

	categoryID := c.Param("id")
	if categoryID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Category ID is required"})
	}

	req := new(dto.UpdateCategoryDescriptionRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	category, err := services.UpdateCategoryDescription(categoryID, req.UserID, req.Description)
	if err != nil {
		log.Errorf("Error updating category description: %v", err)
		if err.Error() == "user does not have access to this category" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update category description"})
	}

	log.Infof("Category description updated successfully: %s", category.ID)
	return c.JSON(http.StatusOK, category)
}

// UpdateCategoryIcon handles PATCH request to update category icon
func UpdateCategoryIcon(c echo.Context) error {
	log.Debugf("UpdateCategoryIcon handler called")

	categoryID := c.Param("id")
	if categoryID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Category ID is required"})
	}

	req := new(dto.UpdateCategoryIconRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	category, err := services.UpdateCategoryIcon(categoryID, req.UserID, req.Icon)
	if err != nil {
		log.Errorf("Error updating category icon: %v", err)
		if err.Error() == "user does not have access to this category" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update category icon"})
	}

	log.Infof("Category icon updated successfully: %s", category.ID)
	return c.JSON(http.StatusOK, category)
}

// UpdateCategoryColor handles PATCH request to update category color
func UpdateCategoryColor(c echo.Context) error {
	log.Debugf("UpdateCategoryColor handler called")

	categoryID := c.Param("id")
	if categoryID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Category ID is required"})
	}

	req := new(dto.UpdateCategoryColorRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	category, err := services.UpdateCategoryColor(categoryID, req.UserID, req.Color)
	if err != nil {
		log.Errorf("Error updating category color: %v", err)
		if err.Error() == "user does not have access to this category" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update category color"})
	}

	log.Infof("Category color updated successfully: %s", category.ID)
	return c.JSON(http.StatusOK, category)
}

// UpdateCategoryAccessTo handles PATCH request to update category accessTo
func UpdateCategoryAccessTo(c echo.Context) error {
	log.Debugf("UpdateCategoryAccessTo handler called")

	categoryID := c.Param("id")
	if categoryID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Category ID is required"})
	}

	req := new(dto.UpdateCategoryAccessToRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	category, err := services.UpdateCategoryAccessTo(categoryID, req.UserID, req.AccessTo)
	if err != nil {
		log.Errorf("Error updating category accessTo: %v", err)
		if err.Error() == "user does not have access to this category" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update category accessTo"})
	}

	log.Infof("Category accessTo updated successfully: %s", category.ID)
	return c.JSON(http.StatusOK, category)
}

// UpdateCategory handles PUT request to update all category fields
func UpdateCategory(c echo.Context) error {
	log.Debugf("UpdateCategory handler called")

	categoryID := c.Param("id")
	if categoryID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Category ID is required"})
	}

	req := new(dto.UpdateCategoryRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.UserID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "User ID is required"})
	}

	category, err := services.UpdateCategory(categoryID, req.UserID, req)
	if err != nil {
		log.Errorf("Error updating category: %v", err)
		if err.Error() == "user does not have access to this category" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update category"})
	}

	log.Infof("Category updated successfully: %s", category.ID)
	return c.JSON(http.StatusOK, category)
}
