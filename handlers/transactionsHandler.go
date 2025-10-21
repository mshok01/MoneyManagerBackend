package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func TransactionsPing(c echo.Context) error {
	log.Debugf("TransactionsPing handler called")
	response := services.TransactionsPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}

// GetUserTransactions handles GET request to retrieve user's transactions
func GetUserTransactions(c echo.Context) error {
	log.Debugf("GetUserTransactions handler called")

	// Get user ID from context (set by JWT middleware)
	userID, ok := c.Get("UserId").(string)
	if !ok || userID == "" {
		log.Errorf("User ID not found in context")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	// Call service to get transactions
	transactions, err := services.GetUserTransactions(userID)
	if err != nil {
		log.Errorf("Error retrieving transactions: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve transactions"})
	}

	log.Infof("Transactions retrieved successfully for user %s, count: %d", userID, len(transactions))
	return c.JSON(http.StatusOK, transactions)
}

// GetTransaction handles GET request to retrieve a specific transaction
func GetTransaction(c echo.Context) error {
	log.Debugf("GetTransaction handler called")

	// Get user ID from context (set by JWT middleware)
	userID, ok := c.Get("UserId").(string)
	if !ok || userID == "" {
		log.Errorf("User ID not found in context")
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "Unauthorized"})
	}

	// Get transaction ID from URL parameter
	transactionID := c.Param("id")
	if transactionID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Transaction ID is required"})
	}

	// Call service to get transaction
	transaction, err := services.GetTransaction(transactionID, userID)
	if err != nil {
		if err.Error() == "transaction not found" {
			return c.JSON(http.StatusNotFound, map[string]string{"error": "Transaction not found"})
		}
		if err.Error() == "user does not have access to this transaction" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": "Access denied"})
		}
		log.Errorf("Error retrieving transaction: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve transaction"})
	}

	log.Infof("Transaction %s retrieved successfully for user %s", transactionID, userID)
	return c.JSON(http.StatusOK, transaction)
}

// AddTransaction handles POST request to add a new transaction
func AddTransaction(c echo.Context) error {
	log.Debugf("AddTransaction handler called")

	// Parse request body
	req := new(dto.AddTransactionRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate mandatory fields
	if req.CategoryID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CategoryID is required"})
	}
	if req.PaymentSourceID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "PaymentSourceID is required"})
	}
	if req.Amount <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Amount must be greater than 0"})
	}
	if req.Type == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Type is required"})
	}
	if req.CreatedBy == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CreatedBy is required"})
	}

	// Call service to add transaction
	transaction, err := services.AddTransaction(req)
	if err != nil {
		log.Errorf("Error adding transaction: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to add transaction"})
	}

	log.Infof("Transaction added successfully: %s", transaction.ID)
	return c.JSON(http.StatusCreated, transaction)
}

// UpdateTransaction handles PUT request to update a transaction
func UpdateTransaction(c echo.Context) error {
	log.Debugf("UpdateTransaction handler called")

	// Get transaction ID from URL parameter
	transactionID := c.Param("id")
	if transactionID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Transaction ID is required"})
	}

	// Parse request body
	req := new(dto.UpdateTransactionRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate mandatory field
	if req.CreatedBy == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CreatedBy is required"})
	}

	// Call service to update transaction
	transaction, err := services.UpdateTransaction(transactionID, req)
	if err != nil {
		log.Errorf("Error updating transaction: %v", err)
		if err.Error() == "user does not have permission to update this transaction" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update transaction"})
	}

	log.Infof("Transaction updated successfully: %s", transaction.ID)
	return c.JSON(http.StatusOK, transaction)
}

// DeleteTransaction handles DELETE request to delete a transaction
func DeleteTransaction(c echo.Context) error {
	log.Debugf("DeleteTransaction handler called")

	// Get transaction ID from URL parameter
	transactionID := c.Param("id")
	if transactionID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Transaction ID is required"})
	}

	// Parse request body
	req := new(dto.DeleteTransactionRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate mandatory field
	if req.CreatedBy == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CreatedBy is required"})
	}

	// Call service to delete transaction
	err := services.DeleteTransaction(transactionID, req)
	if err != nil {
		log.Errorf("Error deleting transaction: %v", err)
		if err.Error() == "user does not have permission to delete this transaction" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to delete transaction"})
	}

	log.Infof("Transaction deleted successfully: %s", transactionID)
	return c.JSON(http.StatusOK, map[string]string{"message": "Transaction deleted successfully"})
}

// UpdateCategoryId handles PATCH request to update category ID
func UpdateCategoryId(c echo.Context) error {
	log.Debugf("UpdateCategoryId handler called")

	transactionID := c.Param("id")
	if transactionID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Transaction ID is required"})
	}

	req := new(dto.UpdateCategoryIdRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.CreatedBy == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CreatedBy is required"})
	}
	if req.CategoryID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CategoryID is required"})
	}

	transaction, err := services.UpdateCategoryId(transactionID, req)
	if err != nil {
		log.Errorf("Error updating category ID: %v", err)
		if err.Error() == "user does not have permission to update this transaction" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update category ID"})
	}

	log.Infof("Category ID updated successfully: %s", transaction.ID)
	return c.JSON(http.StatusOK, transaction)
}

// UpdateAmount handles PATCH request to update amount
func UpdateAmount(c echo.Context) error {
	log.Debugf("UpdateAmount handler called")

	transactionID := c.Param("id")
	if transactionID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Transaction ID is required"})
	}

	req := new(dto.UpdateAmountRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.CreatedBy == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CreatedBy is required"})
	}
	if req.Amount <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Amount must be greater than 0"})
	}

	transaction, err := services.UpdateAmount(transactionID, req)
	if err != nil {
		log.Errorf("Error updating amount: %v", err)
		if err.Error() == "user does not have permission to update this transaction" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update amount"})
	}

	log.Infof("Amount updated successfully: %s", transaction.ID)
	return c.JSON(http.StatusOK, transaction)
}

// UpdateDescription handles PATCH request to update description
func UpdateDescription(c echo.Context) error {
	log.Debugf("UpdateDescription handler called")

	transactionID := c.Param("id")
	if transactionID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Transaction ID is required"})
	}

	req := new(dto.UpdateDescriptionRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.CreatedBy == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CreatedBy is required"})
	}

	transaction, err := services.UpdateDescription(transactionID, req)
	if err != nil {
		log.Errorf("Error updating description: %v", err)
		if err.Error() == "user does not have permission to update this transaction" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update description"})
	}

	log.Infof("Description updated successfully: %s", transaction.ID)
	return c.JSON(http.StatusOK, transaction)
}

// UpdateType handles PATCH request to update transaction type
func UpdateType(c echo.Context) error {
	log.Debugf("UpdateType handler called")

	transactionID := c.Param("id")
	if transactionID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Transaction ID is required"})
	}

	req := new(dto.UpdateTypeRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.CreatedBy == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CreatedBy is required"})
	}
	if req.Type == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Type is required"})
	}

	transaction, err := services.UpdateType(transactionID, req)
	if err != nil {
		log.Errorf("Error updating type: %v", err)
		if err.Error() == "user does not have permission to update this transaction" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update type"})
	}

	log.Infof("Type updated successfully: %s", transaction.ID)
	return c.JSON(http.StatusOK, transaction)
}

// UpdateTransactionDate handles PATCH request to update transaction date
func UpdateTransactionDate(c echo.Context) error {
	log.Debugf("UpdateTransactionDate handler called")

	transactionID := c.Param("id")
	if transactionID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Transaction ID is required"})
	}

	req := new(dto.UpdateTransactionDateRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	if req.CreatedBy == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "CreatedBy is required"})
	}

	transaction, err := services.UpdateTransactionDate(transactionID, req)
	if err != nil {
		log.Errorf("Error updating transaction date: %v", err)
		if err.Error() == "user does not have permission to update this transaction" {
			return c.JSON(http.StatusForbidden, map[string]string{"error": err.Error()})
		}
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to update transaction date"})
	}

	log.Infof("Transaction date updated successfully: %s", transaction.ID)
	return c.JSON(http.StatusOK, transaction)
}

// GetTransactionsByAccountAndTimestamp handles GET request to retrieve transactions by account and timestamp
func GetTransactionsByAccountAndTimestamp(c echo.Context) error {
	log.Debugf("GetTransactionsByAccountAndTimestamp handler called")

	// Parse request body
	req := new(dto.GetTransactionsByAccountAndTimestampRequest)
	if err := c.Bind(req); err != nil {
		log.Errorf("Error binding request: %v", err)
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid request body"})
	}

	// Validate mandatory fields
	if req.AccountID == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "AccountID is required"})
	}
	if req.Timestamp <= 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Timestamp must be greater than 0"})
	}

	// Call service to get transactions
	transactions, err := services.GetTransactionsByAccountAndTimestamp(req.AccountID, req.Timestamp)
	if err != nil {
		log.Errorf("Error retrieving transactions: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve transactions"})
	}

	log.Infof("Transactions retrieved successfully for account %s, count: %d", req.AccountID, len(transactions))
	return c.JSON(http.StatusOK, transactions)
}
