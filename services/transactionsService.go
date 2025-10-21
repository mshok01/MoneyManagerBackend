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

func TransactionsPing() string {
	return "pong! from transactions service"
}

// GetUserTransactions retrieves all transactions for a user (from all accounts they're members of)
func GetUserTransactions(userID string) ([]*models.Transaction, error) {
	log.Debugf("GetUserTransactions service called for userID: %s", userID)

	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	// First, get all accounts the user is a member of
	// Query all active accounts and filter by Members array
	accountRows, err := mmdb.GetRecordsGivenCondition(conf.TABLE_ACCOUNTS, "IsActive", 1, "==")
	if err != nil {
		log.Errorf("Error retrieving accounts: %v", err)
		return nil, err
	}

	// Collect all account IDs where user is a member
	var accountIDs []string
	for e := accountRows.Front(); e != nil; e = e.Next() {
		account := &models.Account{}
		if data, ok := e.Value.(map[string]interface{}); ok {
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, account)

			// Check if user is a member of this account
			if slices.Contains(account.Members, userID) {
				accountIDs = append(accountIDs, account.ID)
			}
		}
	}

	if len(accountIDs) == 0 {
		log.Debugf("User %s is not a member of any accounts", userID)
		return []*models.Transaction{}, nil
	}

	// Query transactions for all these accounts
	// We need to get all active transactions and filter by account ID
	rows, err := mmdb.GetRecordsGivenCondition(conf.TABLE_TRANSACTIONS, "IsActive", 1, "==")
	if err != nil {
		log.Errorf("Error retrieving transactions: %v", err)
		return nil, err
	}

	// Convert list.List to []*models.Transaction and filter by account
	var userTransactions []*models.Transaction
	for e := rows.Front(); e != nil; e = e.Next() {
		txn := &models.Transaction{}
		// Convert map to Transaction struct
		if data, ok := e.Value.(map[string]interface{}); ok {
			// Use JSON marshaling to convert map to struct
			jsonData, _ := json.Marshal(data)
			json.Unmarshal(jsonData, txn)

			// Only include transactions from accounts the user is a member of
			if slices.Contains(accountIDs, txn.AccountID) {
				userTransactions = append(userTransactions, txn)
			}
		}
	}

	log.Debugf("Transactions retrieved successfully for user %s, count: %d", userID, len(userTransactions))
	return userTransactions, nil
}

// GetTransaction retrieves a specific transaction if the user has access to it
func GetTransaction(transactionID string, userID string) (*models.Transaction, error) {
	log.Debugf("GetTransaction service called for transactionID: %s, userID: %s", transactionID, userID)

	if transactionID == "" {
		return nil, errors.New("transaction ID cannot be empty")
	}
	if userID == "" {
		return nil, errors.New("user ID cannot be empty")
	}

	// Get the transaction
	transactionStore := stores.NewTransactionStore()
	transaction, err := transactionStore.GetTransaction(transactionID)
	if err != nil {
		log.Errorf("Error retrieving transaction %s: %v", transactionID, err)
		return nil, errors.New("transaction not found")
	}

	// Verify user has access to this transaction's account
	accountStore := stores.NewAccountStore()
	account, err := accountStore.GetAccount(transaction.AccountID)
	if err != nil {
		log.Errorf("Error retrieving account %s: %v", transaction.AccountID, err)
		return nil, errors.New("transaction not found")
	}

	// Check if user is a member of the account
	if !slices.Contains(account.Members, userID) {
		log.Warnf("User %s does not have access to transaction %s", userID, transactionID)
		return nil, errors.New("user does not have access to this transaction")
	}

	log.Debugf("Transaction %s retrieved successfully for user %s", transactionID, userID)
	return transaction, nil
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

// GetTransactionsByAccountAndTimestamp retrieves up to 50 transactions for an account before a given timestamp
// Returns transactions in decreasing order (newest first)
func GetTransactionsByAccountAndTimestamp(accountID string, timestamp int64) ([]*models.Transaction, error) {
	log.Debugf("GetTransactionsByAccountAndTimestamp service called for accountID: %s, timestamp: %d", accountID, timestamp)

	if accountID == "" {
		return nil, errors.New("account ID cannot be empty")
	}
	if timestamp <= 0 {
		return nil, errors.New("timestamp must be greater than 0")
	}

	// Call store to get transactions
	transactionStore := stores.NewTransactionStore()
	transactions, err := transactionStore.GetTransactionsByAccountAndTimestamp(accountID, timestamp, 50)
	if err != nil {
		log.Errorf("Error retrieving transactions: %v", err)
		return nil, err
	}

	log.Debugf("Transactions retrieved successfully for account %s, count: %d", accountID, len(transactions))
	return transactions, nil
}
