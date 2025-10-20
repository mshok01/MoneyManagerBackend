# Update Category APIs Documentation

## Overview

Five new PATCH endpoints to update individual category fields. All endpoints require:
- **Authentication**: API Key (Required)
- **Method**: PATCH
- **Base URL**: `http://localhost:8080/api/v1`
- **Content-Type**: `application/json`

All endpoints verify that the user is in the category's `accessTo` list before allowing updates.

---

## 1. Update Category Name

**Endpoint**: `PATCH /categories/:id/name`

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6/name \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "name": "New Category Name"
  }'
```

### Request Body
```json
{
  "userId": "string (required)",
  "name": "string (required, 1-100 chars)"
}
```

### Response (200 OK)
```json
{
  "id": "cat_a1b2c3d4e5f6",
  "name": "New Category Name",
  "isActive": 1,
  "version": 3,
  "updatedAt": 1697750600000
}
```

---

## 2. Update Category Description

**Endpoint**: `PATCH /categories/:id/description`

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6/description \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "description": "Updated description"
  }'
```

### Request Body
```json
{
  "userId": "string (required)",
  "description": "string (optional)"
}
```

### Response (200 OK)
```json
{
  "id": "cat_a1b2c3d4e5f6",
  "description": "Updated description",
  "isActive": 1,
  "version": 3,
  "updatedAt": 1697750600000
}
```

---

## 3. Update Category Icon

**Endpoint**: `PATCH /categories/:id/icon`

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6/icon \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "icon": "🍔"
  }'
```

### Request Body
```json
{
  "userId": "string (required)",
  "icon": "string (optional, emoji or icon code)"
}
```

### Response (200 OK)
```json
{
  "id": "cat_a1b2c3d4e5f6",
  "icon": "🍔",
  "isActive": 1,
  "version": 3,
  "updatedAt": 1697750600000
}
```

---

## 4. Update Category Color

**Endpoint**: `PATCH /categories/:id/color`

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6/color \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "color": "#FF5733"
  }'
```

### Request Body
```json
{
  "userId": "string (required)",
  "color": "string (optional, hex color code)"
}
```

### Response (200 OK)
```json
{
  "id": "cat_a1b2c3d4e5f6",
  "color": "#FF5733",
  "isActive": 1,
  "version": 3,
  "updatedAt": 1697750600000
}
```

---

## 5. Update Category AccessTo

**Endpoint**: `PATCH /categories/:id/accessTo`

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6/accessTo \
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
  "userId": "string (required)",
  "accessTo": ["string"] (optional, array of user IDs)
}
```

### Response (200 OK)
```json
{
  "id": "cat_a1b2c3d4e5f6",
  "accessTo": ["user_001", "user_002", "user_003"],
  "isActive": 1,
  "version": 3,
  "updatedAt": 1697750600000
}
```

---

## Common Error Responses

### 400 Bad Request
```json
{
  "error": "Category ID is required"
}
```

### 403 Forbidden (User Not Authorized)
```json
{
  "error": "user does not have access to this category"
}
```

### 500 Internal Server Error
```json
{
  "error": "Failed to update category name"
}
```

---

## Key Features

✅ **Access Control**: Only users in `accessTo` list can update  
✅ **Version Tracking**: Version automatically incremented on each update  
✅ **Timestamp Update**: `updatedAt` automatically updated  
✅ **Atomic Updates**: Each field updated independently  
✅ **Proper Locking**: Per-category locks prevent race conditions  
✅ **Comprehensive Logging**: Debug and info level logging  

---

## Status Codes

| Code | Description |
|------|-------------|
| 200 | Update successful |
| 400 | Bad request (missing required fields) |
| 403 | User does not have access to this category |
| 500 | Internal server error |

---

## Notes

- All updates require the user to be in the category's `accessTo` list
- Version is automatically incremented on each update
- `updatedAt` timestamp is automatically updated
- Empty `accessTo` array is converted to `[]` (not `null`)
- All endpoints require API Key authentication

