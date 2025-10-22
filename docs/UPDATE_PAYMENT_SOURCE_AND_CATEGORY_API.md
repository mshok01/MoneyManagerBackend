# Update Payment Source and Category API - Comprehensive Update Endpoints

## Overview

This document describes the new comprehensive update endpoints for Payment Sources and Categories that allow updating multiple fields in a single API call.

## Endpoints

### Update Payment Source (All Fields)

**Method**: `PUT`
**Path**: `/api/v1/paymentSources/:id`
**Authentication**: JWT (Required)
**Content-Type**: `application/json`

#### Request Body

```json
{
  "userId": "user_001",
  "name": "Updated Name",
  "description": "Updated description",
  "icon": "💳",
  "color": "#FF5733",
  "accessTo": ["user_001", "user_002"]
}
```

All fields except `userId` are optional. Only provided fields will be updated.

#### Response (200 OK)

```json
{
  "id": "ps_001",
  "name": "Updated Name",
  "description": "Updated description",
  "icon": "💳",
  "color": "#FF5733",
  "isActive": 1,
  "createdBy": "user_001",
  "createdAt": 1697750400000,
  "updatedAt": 1697750402000,
  "accessTo": ["user_001", "user_002"],
  "isDefault": false,
  "version": 5
}
```

#### Error Responses

- **400 Bad Request**: Missing userId or invalid request body
- **401 Unauthorized**: Missing or invalid JWT token
- **403 Forbidden**: User does not have access to this payment source
- **500 Internal Server Error**: Server error

---

### Update Category (All Fields)

**Method**: `PUT`
**Path**: `/api/v1/categories/:id`
**Authentication**: JWT (Required)
**Content-Type**: `application/json`

#### Request Body

```json
{
  "userId": "user_001",
  "name": "Updated Category",
  "description": "Updated description",
  "icon": "🏪",
  "color": "#00FF00",
  "accessTo": ["user_001", "user_002"]
}
```

All fields except `userId` are optional. Only provided fields will be updated.

#### Response (200 OK)

```json
{
  "id": "cat_001",
  "name": "Updated Category",
  "description": "Updated description",
  "icon": "🏪",
  "color": "#00FF00",
  "categoryType": 0,
  "isActive": 1,
  "createdBy": "user_001",
  "createdAt": 1697750400000,
  "updatedAt": 1697750402000,
  "accessTo": ["user_001", "user_002"],
  "isDefault": false,
  "version": 5
}
```

#### Error Responses

- **400 Bad Request**: Missing userId or invalid request body
- **401 Unauthorized**: Missing or invalid JWT token
- **403 Forbidden**: User does not have access to this category
- **500 Internal Server Error**: Server error

---

## Implementation Details

### Backend Changes

1. **DTOs** (`dto/paymentSourceDTO.go`, `dto/categoryDTO.go`)
   - Added `UpdatePaymentSourceRequest` struct
   - Added `UpdateCategoryRequest` struct
   - Both accept optional fields for name, description, icon, color, and accessTo

2. **Store Methods** (`stores/paymentSource.go`, `stores/category.go`)
   - Added `UpdatePaymentSourceFields()` method
   - Added `UpdateCategoryFields()` method
   - Both methods use the existing `withLockedPaymentSource()` and `withLockedCategory()` helpers
   - Only updates fields that are provided (non-empty strings or non-nil slices)

3. **Service Methods** (`services/paymentSourcesService.go`, `services/categoriesService.go`)
   - Added `UpdatePaymentSource()` service function
   - Added `UpdateCategory()` service function
   - Both verify user access before updating
   - Both call the corresponding store methods

4. **Handlers** (`handlers/paymentSourcesHandler.go`, `handlers/categoriesHandler.go`)
   - Added `UpdatePaymentSource()` handler
   - Added `UpdateCategory()` handler
   - Both validate required fields and handle errors appropriately

5. **Routes** (`server.go`)
   - Added `PUT /api/v1/paymentSources/:id` route
   - Added `PUT /api/v1/categories/:id` route
   - Both use JWT authentication

### Client Changes

1. **API Services** (`lib/services/payment_source_api_service.dart`, `lib/services/category_api_service.dart`)
   - Added `updatePaymentSource()` method
   - Added `updateCategory()` method
   - Both accept optional fields and only include them in the request if provided

2. **Service Classes** (`lib/services/payment_source_service.dart`, `lib/services/category_service.dart`)
   - Updated `updatePaymentSource()` to use the new comprehensive API endpoint
   - Updated `updateCategory()` to use the new comprehensive API endpoint
   - Both follow the offline-first pattern: update locally first, then sync asynchronously
   - Simplified logic by making a single API call instead of multiple individual field updates

---

## Benefits

1. **Efficiency**: Single API call instead of multiple PATCH requests
2. **Atomicity**: All fields are updated together with a single version increment
3. **Flexibility**: Only update the fields you need
4. **Consistency**: Simplified client-side logic with offline-first pattern
5. **Backward Compatibility**: Existing PATCH endpoints remain unchanged

---

## Migration Guide

### For Existing Code

The new endpoints are additive and don't break existing functionality. You can:

1. Continue using individual PATCH endpoints for single field updates
2. Switch to the new PUT endpoint for bulk updates
3. Mix both approaches as needed

### Recommended Usage

- Use PUT endpoint when updating multiple fields at once
- Use PATCH endpoints for single field updates
- Use PUT endpoint in edit screens where multiple fields can be changed

---

## Testing

### Example cURL Commands

#### Update Payment Source

```bash
curl -X PUT http://localhost:8080/api/v1/paymentSources/ps_001 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -d '{
    "userId": "user_001",
    "name": "Updated Credit Card",
    "color": "#0066FF"
  }'
```

#### Update Category

```bash
curl -X PUT http://localhost:8080/api/v1/categories/cat_001 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT_TOKEN>" \
  -d '{
    "userId": "user_001",
    "name": "Updated Groceries",
    "icon": "🛒"
  }'
```

