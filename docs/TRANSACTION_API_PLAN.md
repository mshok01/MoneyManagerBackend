# Transaction APIs Implementation Plan

## Overview
This document outlines the plan for implementing 8 transaction-related API endpoints following the established patterns from Categories, Payment Sources, and Devices APIs.

## API Endpoints (8 total)

### 1. Add Transaction
- **Endpoint**: `POST /api/v1/transactions`
- **Purpose**: Create a new transaction
- **Mandatory Fields**: categoryId, paymentSourceId, amount, type, createdBy
- **Optional Fields**: id, accountId, description, transactionDate, isActive
- **Response**: Transaction object with auto-generated ID and timestamps

### 2. Update Transaction (Full Update)
- **Endpoint**: `PUT /api/v1/transactions/:id`
- **Purpose**: Update entire transaction
- **Mandatory Fields**: createdBy (for authorization)
- **Optional Fields**: categoryId, paymentSourceId, amount, description, type, transactionDate, isActive
- **Response**: Updated transaction object

### 3. Delete Transaction (Complete Delete)
- **Endpoint**: `DELETE /api/v1/transactions/:id`
- **Purpose**: Permanently delete transaction (NOT soft delete)
- **Mandatory Fields**: createdBy (for authorization)
- **Response**: Success message

### 4. Update Category ID
- **Endpoint**: `PATCH /api/v1/transactions/:id/categoryId`
- **Purpose**: Update only the category ID
- **Mandatory Fields**: createdBy, categoryId
- **Response**: Updated transaction object

### 5. Update Amount
- **Endpoint**: `PATCH /api/v1/transactions/:id/amount`
- **Purpose**: Update only the amount
- **Mandatory Fields**: createdBy, amount
- **Response**: Updated transaction object

### 6. Update Description
- **Endpoint**: `PATCH /api/v1/transactions/:id/description`
- **Purpose**: Update only the description
- **Mandatory Fields**: createdBy
- **Optional Fields**: description
- **Response**: Updated transaction object

### 7. Update Type
- **Endpoint**: `PATCH /api/v1/transactions/:id/type`
- **Purpose**: Update only the transaction type
- **Mandatory Fields**: createdBy, type
- **Response**: Updated transaction object

### 8. Update Transaction Date
- **Endpoint**: `PATCH /api/v1/transactions/:id/transactionDate`
- **Purpose**: Update only the transaction date
- **Mandatory Fields**: createdBy
- **Optional Fields**: transactionDate
- **Response**: Updated transaction object

## Implementation Layers

### 1. DTOs (8 request types)
- `AddTransactionRequest` - Create new transaction
- `UpdateTransactionRequest` - Full update
- `DeleteTransactionRequest` - Delete with authorization
- `UpdateCategoryIdRequest` - Update category ID
- `UpdateAmountRequest` - Update amount
- `UpdateDescriptionRequest` - Update description
- `UpdateTypeRequest` - Update type
- `UpdateTransactionDateRequest` - Update transaction date

### 2. Store Methods (Already Implemented)
The TransactionStore already has all required methods:
- ✅ SaveTransaction
- ✅ GetTransaction
- ✅ UpdateTransaction
- ✅ DeleteTransaction
- ✅ UpdateTransactionAmount
- ✅ UpdateTransactionDescription
- ✅ UpdateTransactionCategoryID
- ✅ UpdateTransactionPaymentSourceID
- ✅ UpdateTransactionTransactionDate

### 3. Service Methods (8 methods to implement)
- AddTransaction
- UpdateTransaction
- DeleteTransaction
- UpdateCategoryId
- UpdateAmount
- UpdateDescription
- UpdateType
- UpdateTransactionDate

### 4. Handlers (8 functions)
- AddTransaction
- UpdateTransaction
- DeleteTransaction
- UpdateCategoryId
- UpdateAmount
- UpdateDescription
- UpdateType
- UpdateTransactionDate

### 5. Routes (8 endpoints)
Register all endpoints in server.go with API key authentication middleware

## Field Validation Rules

### Mandatory Fields (Add Transaction)
- **categoryId**: Non-empty string
- **paymentSourceId**: Non-empty string
- **amount**: Must be > 0
- **type**: Must be valid transaction type
- **createdBy**: Non-empty string (user ID)

### Optional Fields
- **id**: Auto-generated if not provided
- **accountId**: Non-empty string
- **description**: Any string (can be empty)
- **transactionDate**: Milliseconds since epoch (defaults to current time)
- **isActive**: 0, 1, or 2 (defaults to 1)

## Transaction Model Fields
```
ID              string  - Auto-generated unique identifier
AccountID       string  - Associated account
CategoryID      string  - Associated category (mandatory)
PaymentSourceID string  - Associated payment source (mandatory)
Amount          float64 - Transaction amount (mandatory, > 0)
Description     string  - Optional description
Type            string  - Transaction type (mandatory)
TransactionDate int64   - Milliseconds since epoch
IsActive        int     - 0, 1, or 2
CreatedBy       string  - User who created (mandatory)
CreatedAt       int64   - Creation timestamp (auto-set)
UpdatedAt       int64   - Last update timestamp (auto-set)
Version         int     - Version counter (auto-incremented)
```

## Implementation Notes

1. **Complete Delete**: Unlike soft deletes, this API performs permanent deletion from Firestore
2. **Authorization**: All update/delete operations require `createdBy` field for authorization
3. **Timestamps**: Auto-managed by store layer (milliseconds since epoch, UTC)
4. **Version Tracking**: Auto-incremented on each update
5. **Thread Safety**: Per-transaction locking in TransactionStore
6. **API Key Auth**: All endpoints protected with X-API-Key header
7. **Validation**: Only mandatory fields are strictly validated; optional fields can be omitted

## Testing Strategy

1. Test all 8 endpoints with valid requests
2. Test mandatory field validation
3. Test optional field handling
4. Test authorization (createdBy validation)
5. Test complete deletion (verify data is gone)
6. Test concurrent operations (thread safety)
7. Test error cases (invalid IDs, missing fields, etc.)

