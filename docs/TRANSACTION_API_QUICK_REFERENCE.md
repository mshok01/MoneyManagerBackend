# Transaction API - Quick Reference

## Endpoints Summary

| # | Method | Endpoint | Purpose | Mandatory Fields |
|---|--------|----------|---------|------------------|
| 1 | POST | `/transactions` | Add transaction | categoryId, paymentSourceId, amount, type, createdBy |
| 2 | PUT | `/transactions/:id` | Update transaction | createdBy |
| 3 | DELETE | `/transactions/:id` | Delete transaction | createdBy |
| 4 | PATCH | `/transactions/:id/categoryId` | Update category ID | createdBy, categoryId |
| 5 | PATCH | `/transactions/:id/amount` | Update amount | createdBy, amount |
| 6 | PATCH | `/transactions/:id/description` | Update description | createdBy |
| 7 | PATCH | `/transactions/:id/type` | Update type | createdBy, type |
| 8 | PATCH | `/transactions/:id/transactionDate` | Update transaction date | createdBy |

## Quick Examples

### 1. Create Transaction
```bash
curl -X POST "http://localhost:8080/api/v1/transactions" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "categoryId": "cat_001",
    "paymentSourceId": "ps_001",
    "amount": 100.50,
    "type": "expense",
    "createdBy": "user_001"
  }'
```

### 2. Update Amount
```bash
curl -X PATCH "http://localhost:8080/api/v1/transactions/txn_abc123/amount" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "createdBy": "user_001",
    "amount": 200.00
  }'
```

### 3. Update Category
```bash
curl -X PATCH "http://localhost:8080/api/v1/transactions/txn_abc123/categoryId" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "createdBy": "user_001",
    "categoryId": "cat_002"
  }'
```

### 4. Delete Transaction
```bash
curl -X DELETE "http://localhost:8080/api/v1/transactions/txn_abc123" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "createdBy": "user_001"
  }'
```

## Field Requirements by Endpoint

### Add Transaction (POST)
**Mandatory:** categoryId, paymentSourceId, amount, type, createdBy  
**Optional:** id, accountId, description, transactionDate, isActive

### Update Transaction (PUT)
**Mandatory:** createdBy  
**Optional:** categoryId, paymentSourceId, amount, description, type, transactionDate, isActive

### Delete Transaction (DELETE)
**Mandatory:** createdBy

### Update Category ID (PATCH)
**Mandatory:** createdBy, categoryId

### Update Amount (PATCH)
**Mandatory:** createdBy, amount (must be > 0)

### Update Description (PATCH)
**Mandatory:** createdBy  
**Optional:** description

### Update Type (PATCH)
**Mandatory:** createdBy, type

### Update Transaction Date (PATCH)
**Mandatory:** createdBy  
**Optional:** transactionDate

## Response Codes

| Code | Meaning |
|------|---------|
| 200 | Success (GET, PUT, PATCH, DELETE) |
| 201 | Created (POST) |
| 400 | Bad Request (validation error) |
| 403 | Forbidden (authorization error) |
| 500 | Internal Server Error |

## Key Features

✅ **Complete Delete** - Permanent deletion from Firestore (not soft delete)  
✅ **Authorization** - Only transaction creator can modify/delete  
✅ **Auto-generated IDs** - If not provided  
✅ **Auto-managed Timestamps** - createdAt, updatedAt (milliseconds since epoch, UTC)  
✅ **Version Tracking** - Auto-incremented on each update  
✅ **Thread-safe** - Per-transaction locking  
✅ **API Key Auth** - All endpoints protected with X-API-Key header

## Transaction Model

```go
type Transaction struct {
    ID              string  // Auto-generated unique identifier
    AccountID       string  // Associated account
    CategoryID      string  // Associated category (mandatory)
    PaymentSourceID string  // Associated payment source (mandatory)
    Amount          float64 // Transaction amount (mandatory, > 0)
    Description     string  // Optional description
    Type            string  // Transaction type (mandatory)
    TransactionDate int64   // Milliseconds since epoch
    IsActive        int     // 0, 1, or 2
    CreatedBy       string  // User who created (mandatory)
    CreatedAt       int64   // Creation timestamp (auto-set)
    UpdatedAt       int64   // Last update timestamp (auto-set)
    Version         int     // Version counter (auto-incremented)
}
```

## Testing

Run the comprehensive test script:
```bash
chmod +x tests/test_transaction_api.sh
./tests/test_transaction_api.sh
```

This will test all 8 endpoints with various scenarios including:
- Creating transactions with mandatory and optional fields
- Validation of required fields
- Updating individual fields
- Authorization checks
- Complete deletion verification

