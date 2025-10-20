# Payment Sources API Implementation

## Overview
Implemented complete CRUD APIs for Payment Sources following the same pattern as Categories. All endpoints require API Key authentication and verify user access before allowing operations.

## Files Created/Modified

### 1. **dto/paymentSourceDTO.go** (NEW)
Created request DTOs for all payment source operations:
- `PaymentSourceCreateRequest` - Create new payment source
- `DeletePaymentSourceRequest` - Delete payment source
- `UpdatePaymentSourceNameRequest` - Update name
- `UpdatePaymentSourceDescriptionRequest` - Update description
- `UpdatePaymentSourceIconRequest` - Update icon
- `UpdatePaymentSourceColorRequest` - Update color
- `UpdatePaymentSourceAccessToRequest` - Update access list

### 2. **services/paymentSourcesService.go** (MODIFIED)
Added service methods:
- `CreatePaymentSource()` - Creates new payment source with auto-generated ID
- `DeletePaymentSource()` - Marks payment source as inactive
- `UpdatePaymentSourceName()` - Updates name with access control
- `UpdatePaymentSourceDescription()` - Updates description with access control
- `UpdatePaymentSourceIcon()` - Updates icon with access control
- `UpdatePaymentSourceColor()` - Updates color with access control
- `UpdatePaymentSourceAccessTo()` - Updates access list with access control

### 3. **handlers/paymentSourcesHandler.go** (MODIFIED)
Added handler functions:
- `CreatePaymentSource()` - POST handler
- `DeletePaymentSource()` - DELETE handler
- `UpdatePaymentSourceName()` - PATCH handler
- `UpdatePaymentSourceDescription()` - PATCH handler
- `UpdatePaymentSourceIcon()` - PATCH handler
- `UpdatePaymentSourceColor()` - PATCH handler
- `UpdatePaymentSourceAccessTo()` - PATCH handler

### 4. **server.go** (MODIFIED)
Added routes for payment sources:
```
POST   /api/v1/paymentSources              - Create payment source
DELETE /api/v1/paymentSources/:id          - Delete payment source
PATCH  /api/v1/paymentSources/:id/name    - Update name
PATCH  /api/v1/paymentSources/:id/description - Update description
PATCH  /api/v1/paymentSources/:id/icon    - Update icon
PATCH  /api/v1/paymentSources/:id/color   - Update color
PATCH  /api/v1/paymentSources/:id/accessTo - Update access list
```

### 5. **test_payment_sources_api.sh** (NEW)
Created comprehensive test script that validates all endpoints.

## API Endpoints

### Create Payment Source
```bash
POST /api/v1/paymentSources
X-API-Key: 60FDDA

{
  "name": "Credit Card",
  "description": "My primary credit card",
  "icon": "💳",
  "color": "#FF5733",
  "isDefault": false,
  "createdBy": "user_001",
  "accessTo": ["user_001", "user_002"]
}
```

### Delete Payment Source
```bash
DELETE /api/v1/paymentSources/:id
X-API-Key: 60FDDA

{
  "userId": "user_001"
}
```

### Update Payment Source Fields
```bash
PATCH /api/v1/paymentSources/:id/name
PATCH /api/v1/paymentSources/:id/description
PATCH /api/v1/paymentSources/:id/icon
PATCH /api/v1/paymentSources/:id/color
PATCH /api/v1/paymentSources/:id/accessTo
```

## Features

✅ **Auto-generated IDs** - Payment source IDs are auto-generated if not provided
✅ **Timestamps** - Automatic createdAt and updatedAt timestamps
✅ **Versioning** - Version field increments on each update
✅ **Access Control** - User must be in accessTo list to modify
✅ **Soft Delete** - Delete marks payment source as inactive (isActive=0)
✅ **Field-level Updates** - Update individual fields without affecting others
✅ **Locking** - Per-payment-source locking prevents concurrent modifications
✅ **API Key Auth** - All endpoints require API Key authentication

## Test Results

All tests passed successfully:
- ✅ Ping endpoint
- ✅ Create payment source
- ✅ Update name
- ✅ Update description
- ✅ Update icon
- ✅ Update color
- ✅ Update accessTo
- ✅ Delete payment source

## Model Structure

```go
type PaymentSource struct {
    ID          string   `json:"id"`
    Name        string   `json:"name"`
    Description string   `json:"description"`
    Icon        string   `json:"icon"`
    Color       string   `json:"color"`
    IsActive    int      `json:"isActive"`
    CreatedBy   string   `json:"createdBy"`
    CreatedAt   int64    `json:"createdAt"`
    UpdatedAt   int64    `json:"updatedAt"`
    AccessTo    []string `json:"accessTo"`
    IsDefault   bool     `json:"isDefault"`
    Version     int      `json:"version"`
}
```

## Firestore Collection
- Local: `_local_paymentSources`
- Production: `_prod_paymentSources`

