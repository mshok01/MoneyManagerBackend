# Transaction API Documentation

## Overview
Complete API reference for all transaction-related endpoints. All endpoints require API key authentication via `X-API-Key` header.

## Base URL
```
http://localhost:8080/api/v1/transactions
```

## Authentication
All endpoints require the `X-API-Key` header:
```
X-API-Key: 60FDDA
```

---

## 1. Add Transaction
**Endpoint:** `POST /transactions`

**Purpose:** Create a new transaction

**Mandatory Fields:**
- `categoryId` (string) - Category ID
- `paymentSourceId` (string) - Payment source ID
- `amount` (float64) - Amount (must be > 0)
- `type` (string) - Transaction type
- `createdBy` (string) - User ID who created the transaction

**Optional Fields:**
- `id` (string) - Auto-generated if not provided
- `accountId` (string) - Associated account
- `description` (string) - Transaction description
- `transactionDate` (int64) - Milliseconds since epoch (defaults to current time)
- `isActive` (int) - 0, 1, or 2 (defaults to 1)

**Request Example:**
```bash
curl -X POST "http://localhost:8080/api/v1/transactions" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "categoryId": "cat_001",
    "paymentSourceId": "ps_001",
    "amount": 100.50,
    "type": "expense",
    "createdBy": "user_001",
    "description": "Grocery shopping",
    "accountId": "acc_001"
  }'
```

**Response (201 Created):**
```json
{
  "id": "txn_abc123",
  "accountId": "acc_001",
  "categoryId": "cat_001",
  "paymentSourceId": "ps_001",
  "amount": 100.50,
  "description": "Grocery shopping",
  "type": "expense",
  "transactionDate": 1697000000000,
  "isActive": 1,
  "createdBy": "user_001",
  "createdAt": 1697000000000,
  "updatedAt": 1697000000000,
  "version": 1
}
```

---

## 2. Update Transaction (Full Update)
**Endpoint:** `PUT /transactions/:id`

**Purpose:** Update entire transaction

**Mandatory Fields:**
- `createdBy` (string) - User ID (for authorization)

**Optional Fields:**
- `categoryId` (string)
- `paymentSourceId` (string)
- `amount` (float64)
- `description` (string)
- `type` (string)
- `transactionDate` (int64)
- `isActive` (int)

**Request Example:**
```bash
curl -X PUT "http://localhost:8080/api/v1/transactions/txn_abc123" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "createdBy": "user_001",
    "categoryId": "cat_002",
    "amount": 150.00,
    "description": "Updated description"
  }'
```

**Response (200 OK):**
```json
{
  "id": "txn_abc123",
  "accountId": "acc_001",
  "categoryId": "cat_002",
  "paymentSourceId": "ps_001",
  "amount": 150.00,
  "description": "Updated description",
  "type": "expense",
  "transactionDate": 1697000000000,
  "isActive": 1,
  "createdBy": "user_001",
  "createdAt": 1697000000000,
  "updatedAt": 1697000000001,
  "version": 2
}
```

---

## 3. Delete Transaction (Complete Delete)
**Endpoint:** `DELETE /transactions/:id`

**Purpose:** Permanently delete transaction from Firestore

**Mandatory Fields:**
- `createdBy` (string) - User ID (for authorization)

**Request Example:**
```bash
curl -X DELETE "http://localhost:8080/api/v1/transactions/txn_abc123" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "createdBy": "user_001"
  }'
```

**Response (200 OK):**
```json
{
  "message": "Transaction deleted successfully"
}
```

---

## 4. Update Category ID
**Endpoint:** `PATCH /transactions/:id/categoryId`

**Purpose:** Update only the category ID

**Mandatory Fields:**
- `createdBy` (string) - User ID (for authorization)
- `categoryId` (string) - New category ID

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/transactions/txn_abc123/categoryId" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "createdBy": "user_001",
    "categoryId": "cat_003"
  }'
```

**Response (200 OK):** Updated transaction object

---

## 5. Update Amount
**Endpoint:** `PATCH /transactions/:id/amount`

**Purpose:** Update only the amount

**Mandatory Fields:**
- `createdBy` (string) - User ID (for authorization)
- `amount` (float64) - New amount (must be > 0)

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/transactions/txn_abc123/amount" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "createdBy": "user_001",
    "amount": 200.00
  }'
```

**Response (200 OK):** Updated transaction object

---

## 6. Update Description
**Endpoint:** `PATCH /transactions/:id/description`

**Purpose:** Update only the description

**Mandatory Fields:**
- `createdBy` (string) - User ID (for authorization)

**Optional Fields:**
- `description` (string) - New description

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/transactions/txn_abc123/description" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "createdBy": "user_001",
    "description": "New description"
  }'
```

**Response (200 OK):** Updated transaction object

---

## 7. Update Type
**Endpoint:** `PATCH /transactions/:id/type`

**Purpose:** Update only the transaction type

**Mandatory Fields:**
- `createdBy` (string) - User ID (for authorization)
- `type` (string) - New transaction type

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/transactions/txn_abc123/type" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "createdBy": "user_001",
    "type": "income"
  }'
```

**Response (200 OK):** Updated transaction object

---

## 8. Update Transaction Date
**Endpoint:** `PATCH /transactions/:id/transactionDate`

**Purpose:** Update only the transaction date

**Mandatory Fields:**
- `createdBy` (string) - User ID (for authorization)

**Optional Fields:**
- `transactionDate` (int64) - New transaction date (milliseconds since epoch)

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/transactions/txn_abc123/transactionDate" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "createdBy": "user_001",
    "transactionDate": 1698000000000
  }'
```

**Response (200 OK):** Updated transaction object

---

## Error Responses

### 400 Bad Request
```json
{
  "error": "CategoryID is required"
}
```

### 403 Forbidden (Authorization Error)
```json
{
  "error": "user does not have permission to update this transaction"
}
```

### 500 Internal Server Error
```json
{
  "error": "Failed to add transaction"
}
```

---

## Field Validation Rules

| Field | Type | Mandatory | Validation |
|-------|------|-----------|-----------|
| id | string | No | Auto-generated if not provided |
| accountId | string | No | Non-empty string |
| categoryId | string | Yes (Add) | Non-empty string |
| paymentSourceId | string | Yes (Add) | Non-empty string |
| amount | float64 | Yes (Add) | Must be > 0 |
| description | string | No | Any string |
| type | string | Yes (Add) | Non-empty string |
| transactionDate | int64 | No | Milliseconds since epoch |
| isActive | int | No | 0, 1, or 2 |
| createdBy | string | Yes (All) | Non-empty string (user ID) |

---

## Authorization

All update and delete operations require the `createdBy` field to match the user who created the transaction. Attempting to modify a transaction created by another user will result in a 403 Forbidden error.

---

## Timestamps

- **createdAt**: Auto-set on creation (milliseconds since epoch, UTC)
- **updatedAt**: Auto-updated on every modification (milliseconds since epoch, UTC)
- **transactionDate**: User-provided transaction date (defaults to current time if not provided)

---

## Version Tracking

Each transaction has a `version` field that auto-increments on every update. This helps track changes and detect concurrent modifications.

