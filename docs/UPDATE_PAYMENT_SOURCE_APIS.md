# Update Payment Source APIs Documentation

## Overview

Payment Source field update endpoints allow you to update individual fields without affecting other data. Each field has its own dedicated PATCH endpoint.

## Update Payment Source Name

### Endpoint
```
PATCH /api/v1/paymentSources/:id/name
```

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/name \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "name": "Primary Credit Card"
  }'
```

### Request Body
```json
{
  "userId": "user_001",
  "name": "Primary Credit Card"
}
```

### Response (200 OK)
```json
{
  "id": "ps_001",
  "name": "Primary Credit Card",
  "description": "My primary credit card",
  "icon": "💳",
  "color": "#FF5733",
  "isActive": 1,
  "createdBy": "user_001",
  "createdAt": 1697750400000,
  "updatedAt": 1697750401000,
  "accessTo": ["user_001", "user_002"],
  "isDefault": false,
  "version": 2
}
```

---

## Update Payment Source Description

### Endpoint
```
PATCH /api/v1/paymentSources/:id/description
```

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/description \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "description": "My main credit card for expenses"
  }'
```

### Request Body
```json
{
  "userId": "user_001",
  "description": "My main credit card for expenses"
}
```

---

## Update Payment Source Icon

### Endpoint
```
PATCH /api/v1/paymentSources/:id/icon
```

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/icon \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "icon": "🏦"
  }'
```

### Request Body
```json
{
  "userId": "user_001",
  "icon": "🏦"
}
```

---

## Update Payment Source Color

### Endpoint
```
PATCH /api/v1/paymentSources/:id/color
```

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/color \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "color": "#0066FF"
  }'
```

### Request Body
```json
{
  "userId": "user_001",
  "color": "#0066FF"
}
```

---

## Update Payment Source AccessTo

### Endpoint
```
PATCH /api/v1/paymentSources/:id/accessTo
```

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/accessTo \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "accessTo": ["user_001", "user_002", "user_003"]
  }'
```

### Request Body
```json
{
  "userId": "user_001",
  "accessTo": ["user_001", "user_002", "user_003"]
}
```

---

## Common Response Format

All update endpoints return the complete updated payment source object:

```json
{
  "id": "ps_001",
  "name": "Primary Credit Card",
  "description": "My main credit card for expenses",
  "icon": "🏦",
  "color": "#0066FF",
  "isActive": 1,
  "createdBy": "user_001",
  "createdAt": 1697750400000,
  "updatedAt": 1697750402000,
  "accessTo": ["user_001", "user_002", "user_003"],
  "isDefault": false,
  "version": 5
}
```

---

## Error Responses

### Missing API Key (401 Unauthorized)
```json
{
  "message": "Missing API key"
}
```

### Invalid Request Body (400 Bad Request)
```json
{
  "error": "Invalid request body"
}
```

### Missing Required Field (400 Bad Request)
```json
{
  "error": "UserID is required"
}
```

### User Access Denied (500 Internal Server Error)
```json
{
  "error": "user does not have access to this payment source"
}
```

### Payment Source Not Found (500 Internal Server Error)
```json
{
  "error": "payment source not found"
}
```

---

## Key Features

✅ **Field-level Updates** - Update only the field you need  
✅ **Access Control** - User must be in accessTo list  
✅ **Version Tracking** - Version increments on each update  
✅ **Timestamp Updates** - updatedAt automatically updated  
✅ **Atomic Operations** - Each update is atomic with locking  
✅ **Complete Response** - Returns full updated object  

---

## Implementation Details

### Backend Files Modified
1. **handlers/paymentSourcesHandler.go** - Update handlers
2. **services/paymentSourcesService.go** - Update service methods
3. **stores/paymentSource.go** - Field update store methods

### Store Methods Used
- `UpdatePaymentSourceName()`
- `UpdatePaymentSourceDescription()`
- `UpdatePaymentSourceIcon()`
- `UpdatePaymentSourceColor()`
- `UpdatePaymentSourceAccessTo()`

### Firestore Collection
- Local: `_local_paymentSources`
- Production: `_prod_paymentSources`

