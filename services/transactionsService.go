package services

import (
	"errors"
	"time"

	"github.com/moneymanager/moneymanager-backend/dto"
	"github.com/moneymanager/moneymanager-backend/models"
	"github.com/moneymanager/moneymanager-backend/stores"
	"github.com/moneymanager/moneymanager-backend/utils"
	log "github.com/sirupsen/logrus"
)

func TransactionsPing() string {
	return "pong! from transactions service"
}

// AddTransaction creates a new transaction and stores it in Firestore
func AddTransaction(req *dto.AddTransactionRequest) (*models.Transaction, error) {
	log.Debugf("AddTransaction service called with request: %+v", req)

	// Generate ID if not provided
	transactionID := req.ID
	if transactionID == "" {
		transactionID = utils.GenerateId()
	}

	// Get current timestamp
	now := time.Now().UTC().UnixMilli()

	// Set default transaction date to current time if not provided
	transactionDate := req.TransactionDate
	if transactionDate == 0 {
		transactionDate = now
	}

	// Set default isActive to 1 if not provided
	isActive := req.IsActive
	if isActive == 0 {
		isActive = 1
	}

	// Create transaction model
	transaction := &models.Transaction{
		ID:              transactionID,
		AccountID:       req.AccountID,
		CategoryID:      req.CategoryID,
		PaymentSourceID: req.PaymentSourceID,
		Amount:          req.Amount,
		Description:     req.Description,
		Type:            req.Type,
		TransactionDate: transactionDate,
		IsActive:        isActive,
		CreatedBy:       req.CreatedBy,
		CreatedAt:       now,
		UpdatedAt:       now,
		Version:         1,
	}

	// Save transaction to store
	transactionStore := stores.NewTransactionStore()
	err := transactionStore.SaveTransaction(transaction)
	if err != nil {
		log.Errorf("Error saving transaction: %v", err)
		return nil, err
	}

	log.Infof("Transaction created successfully: %s", transaction.ID)
	return transaction, nil
}

// UpdateTransaction updates an entire transaction
func UpdateTransaction(transactionID string, req *dto.UpdateTransactionRequest) (*models.Transaction, error) {
	log.Debugf("UpdateTransaction service called for transaction ID: %s", transactionID)

	if transactionID == "" {
		return nil, errors.New("transaction ID cannot be empty")
	}

	transactionStore := stores.NewTransactionStore()

	// Get existing transaction
	transaction, err := transactionStore.GetTransaction(transactionID)
	if err != nil {
		log.Errorf("Error retrieving transaction: %v", err)
		return nil, err
	}

	// Verify authorization - only creator can update
	if transaction.CreatedBy != req.CreatedBy {
		return nil, errors.New("user does not have permission to update this transaction")
	}

	// Update fields if provided
	if req.CategoryID != "" {
		transaction.CategoryID = req.CategoryID
	}
	if req.PaymentSourceID != "" {
		transaction.PaymentSourceID = req.PaymentSourceID
	}
	if req.Amount > 0 {
		transaction.Amount = req.Amount
	}
	if req.Description != "" {
		transaction.Description = req.Description
	}
	if req.Type != "" {
		transaction.Type = req.Type
	}
	if req.TransactionDate != 0 {
		transaction.TransactionDate = req.TransactionDate
	}
	if req.IsActive >= 0 && req.IsActive <= 2 {
		transaction.IsActive = req.IsActive
	}

	// Update the transaction
	err = transactionStore.UpdateTransaction(transaction)
	if err != nil {
		log.Errorf("Error updating transaction: %v", err)
		return nil, err
	}

	log.Infof("Transaction updated successfully: %s", transaction.ID)
	return transaction, nil
}

// DeleteTransaction permanently deletes a transaction from Firestore
func DeleteTransaction(transactionID string, req *dto.DeleteTransactionRequest) error {
	log.Debugf("DeleteTransaction service called for transaction ID: %s", transactionID)

	if transactionID == "" {
		return errors.New("transaction ID cannot be empty")
	}

	transactionStore := stores.NewTransactionStore()

	// Get existing transaction to verify authorization
	transaction, err := transactionStore.GetTransaction(transactionID)
	if err != nil {
		log.Errorf("Error retrieving transaction: %v", err)
		return err
	}

	// Verify authorization - only creator can delete
	if transaction.CreatedBy != req.CreatedBy {
		return errors.New("user does not have permission to delete this transaction")
	}

	// Delete the transaction
	err = transactionStore.DeleteTransaction(transactionID)
	if err != nil {
		log.Errorf("Error deleting transaction: %v", err)
		return err
	}

	log.Infof("Transaction deleted successfully: %s", transactionID)
	return nil
}

// UpdateCategoryId updates only the category ID of a transaction
func UpdateCategoryId(transactionID string, req *dto.UpdateCategoryIdRequest) (*models.Transaction, error) {
	log.Debugf("UpdateCategoryId service called for transaction ID: %s", transactionID)

	if transactionID == "" {
		return nil, errors.New("transaction ID cannot be empty")
	}

	transactionStore := stores.NewTransactionStore()

	// Get existing transaction
	transaction, err := transactionStore.GetTransaction(transactionID)
	if err != nil {
		log.Errorf("Error retrieving transaction: %v", err)
		return nil, err
	}

	// Verify authorization - only creator can update
	if transaction.CreatedBy != req.CreatedBy {
		return nil, errors.New("user does not have permission to update this transaction")
	}

	// Update category ID
	transaction.CategoryID = req.CategoryID

	// Update the transaction
	err = transactionStore.UpdateTransaction(transaction)
	if err != nil {
		log.Errorf("Error updating transaction category ID: %v", err)
		return nil, err
	}

	log.Infof("Transaction category ID updated successfully: %s", transaction.ID)
	return transaction, nil
}

// UpdateAmount updates only the amount of a transaction
func UpdateAmount(transactionID string, req *dto.UpdateAmountRequest) (*models.Transaction, error) {
	log.Debugf("UpdateAmount service called for transaction ID: %s", transactionID)

	if transactionID == "" {
		return nil, errors.New("transaction ID cannot be empty")
	}

	transactionStore := stores.NewTransactionStore()

	// Get existing transaction
	transaction, err := transactionStore.GetTransaction(transactionID)
	if err != nil {
		log.Errorf("Error retrieving transaction: %v", err)
		return nil, err
	}

	// Verify authorization - only creator can update
	if transaction.CreatedBy != req.CreatedBy {
		return nil, errors.New("user does not have permission to update this transaction")
	}

	// Update amount
	transaction.Amount = req.Amount

	// Update the transaction
	err = transactionStore.UpdateTransaction(transaction)
	if err != nil {
		log.Errorf("Error updating transaction amount: %v", err)
		return nil, err
	}

	log.Infof("Transaction amount updated successfully: %s", transaction.ID)
	return transaction, nil
}

// UpdateDescription updates only the description of a transaction
func UpdateDescription(transactionID string, req *dto.UpdateDescriptionRequest) (*models.Transaction, error) {
	log.Debugf("UpdateDescription service called for transaction ID: %s", transactionID)

	if transactionID == "" {
		return nil, errors.New("transaction ID cannot be empty")
	}

	transactionStore := stores.NewTransactionStore()

	// Get existing transaction
	transaction, err := transactionStore.GetTransaction(transactionID)
	if err != nil {
		log.Errorf("Error retrieving transaction: %v", err)
		return nil, err
	}

	// Verify authorization - only creator can update
	if transaction.CreatedBy != req.CreatedBy {
		return nil, errors.New("user does not have permission to update this transaction")
	}

	// Update description
	transaction.Description = req.Description

	// Update the transaction
	err = transactionStore.UpdateTransaction(transaction)
	if err != nil {
		log.Errorf("Error updating transaction description: %v", err)
		return nil, err
	}

	log.Infof("Transaction description updated successfully: %s", transaction.ID)
	return transaction, nil
}

// UpdateType updates only the type of a transaction
func UpdateType(transactionID string, req *dto.UpdateTypeRequest) (*models.Transaction, error) {
	log.Debugf("UpdateType service called for transaction ID: %s", transactionID)

	if transactionID == "" {
		return nil, errors.New("transaction ID cannot be empty")
	}

	transactionStore := stores.NewTransactionStore()

	// Get existing transaction
	transaction, err := transactionStore.GetTransaction(transactionID)
	if err != nil {
		log.Errorf("Error retrieving transaction: %v", err)
		return nil, err
	}

	// Verify authorization - only creator can update
	if transaction.CreatedBy != req.CreatedBy {
		return nil, errors.New("user does not have permission to update this transaction")
	}

	// Update type
	transaction.Type = req.Type

	// Update the transaction
	err = transactionStore.UpdateTransaction(transaction)
	if err != nil {
		log.Errorf("Error updating transaction type: %v", err)
		return nil, err
	}

	log.Infof("Transaction type updated successfully: %s", transaction.ID)
	return transaction, nil
}

// UpdateTransactionDate updates only the transaction date of a transaction
func UpdateTransactionDate(transactionID string, req *dto.UpdateTransactionDateRequest) (*models.Transaction, error) {
	log.Debugf("UpdateTransactionDate service called for transaction ID: %s", transactionID)

	if transactionID == "" {
		return nil, errors.New("transaction ID cannot be empty")
	}

	transactionStore := stores.NewTransactionStore()

	// Get existing transaction
	transaction, err := transactionStore.GetTransaction(transactionID)
	if err != nil {
		log.Errorf("Error retrieving transaction: %v", err)
		return nil, err
	}

	// Verify authorization - only creator can update
	if transaction.CreatedBy != req.CreatedBy {
		return nil, errors.New("user does not have permission to update this transaction")
	}

	// Update transaction date if provided
	if req.TransactionDate != 0 {
		transaction.TransactionDate = req.TransactionDate
	}

	// Update the transaction
	err = transactionStore.UpdateTransaction(transaction)
	if err != nil {
		log.Errorf("Error updating transaction date: %v", err)
		return nil, err
	}

	log.Infof("Transaction date updated successfully: %s", transaction.ID)
	return transaction, nil
}
