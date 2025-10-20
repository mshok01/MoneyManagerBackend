# Category APIs - Complete Documentation

## Table of Contents
1. [Overview](#overview)
2. [Authentication](#authentication)
3. [Create Category](#create-category)
4. [Delete Category](#delete-category)
5. [Update Category Name](#update-category-name)
6. [Update Category Description](#update-category-description)
7. [Update Category Icon](#update-category-icon)
8. [Update Category Color](#update-category-color)
9. [Update Category AccessTo](#update-category-accessto)
10. [Error Handling](#error-handling)
11. [Examples](#examples)

---

## Overview

The Category APIs provide complete CRUD operations for managing expense and income categories. All endpoints require API Key authentication and verify user access before allowing operations.

### Base URL
```
http://localhost:8080/api/v1
```

### Common Features
- ✅ **Access Control**: Only users in `accessTo` list can modify
- ✅ **Version Tracking**: Auto-incremented on each update
- ✅ **Timestamp Management**: `updatedAt` auto-updated
- ✅ **Per-Category Locking**: Prevents race conditions
- ✅ **Soft Delete**: Categories marked inactive, not permanently deleted

---

## Authentication

All endpoints require API Key authentication:

### Header Method (Recommended)
```
X-API-Key: 60FDDA
```

### Query Parameter Method
```
?api_key=60FDDA
```

---

## Create Category

**Endpoint**: `POST /categories`

### Request
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Groceries",
    "description": "Food and groceries shopping",
    "icon": "🛒",
    "color": "#FF5733",
    "categoryType": 0,
    "accessTo": ["user_001", "user_002"]
  }'
```

### Request Body
```json
{
  "id": "string (optional, auto-generated if not provided)",
  "name": "string (required, 1-100 chars)",
  "description": "string (optional)",
  "icon": "string (optional, emoji or icon code)",
  "color": "string (optional, hex color code)",
  "categoryType": "integer (required, 0=expense, 1=income)",
  "isDefault": "boolean (optional, defaults to false)",
  "createdBy": "string (optional, user ID creating this category)",
  "accessTo": ["string"] (optional, array of user IDs)"
}
```

### Response (201 Created)
```json
{
  "id": "cat_a1b2c3d4e5f6",
  "name": "Groceries",
  "description": "Food and groceries shopping",
  "icon": "🛒",
  "color": "#FF5733",
  "categoryType": 0,
  "isDefault": false,
  "isActive": 1,
  "createdBy": "user_001",
  "accessTo": ["user_001", "user_002"],
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "version": 1
}
```

---

## Delete Category

**Endpoint**: `DELETE /categories/:id`

Marks category as inactive (soft delete). Only users in `accessTo` list can delete.

### Request
```bash
curl -X DELETE http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001"}'
```

### Request Body
```json
{
  "userId": "string (required)"
}
```

### Response (200 OK)
```json
{
  "id": "cat_a1b2c3d4e5f6",
  "name": "Groceries",
  "isActive": 0,
  "version": 2,
  "updatedAt": 1697750500000
}
```

---

## Update Category Name

**Endpoint**: `PATCH /categories/:id/name`

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6/name \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "name": "New Name"}'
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
  "name": "New Name",
  "version": 3,
  "updatedAt": 1697750600000
}
```

---

## Update Category Description

**Endpoint**: `PATCH /categories/:id/description`

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6/description \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "description": "Updated description"}'
```

### Request Body
```json
{
  "userId": "string (required)",
  "description": "string (optional)"
}
```

---

## Update Category Icon

**Endpoint**: `PATCH /categories/:id/icon`

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6/icon \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "icon": "🍔"}'
```

### Request Body
```json
{
  "userId": "string (required)",
  "icon": "string (optional, emoji or icon code)"
}
```

---

## Update Category Color

**Endpoint**: `PATCH /categories/:id/color`

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6/color \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "color": "#FF5733"}'
```

### Request Body
```json
{
  "userId": "string (required)",
  "color": "string (optional, hex color code)"
}
```

---

## Update Category AccessTo

**Endpoint**: `PATCH /categories/:id/accessTo`

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6/accessTo \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "accessTo": ["user_001", "user_002", "user_003"]}'
```

### Request Body
```json
{
  "userId": "string (required)",
  "accessTo": ["string"] (optional, array of user IDs)"
}
```

---

## Error Handling

### HTTP Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success |
| 201 | Created |
| 400 | Bad request (missing required fields) |
| 403 | Forbidden (user not authorized) |
| 500 | Internal server error |

### Error Response Format

```json
{
  "error": "error message"
}
```

### Common Errors

**Missing Category ID**
```json
{
  "error": "Category ID is required"
}
```

**Missing User ID**
```json
{
  "error": "User ID is required"
}
```

**User Not Authorized**
```json
{
  "error": "user does not have access to this category"
}
```

**Server Error**
```json
{
  "error": "Failed to create category"
}
```

---

## Examples

### JavaScript/Fetch

```javascript
// Create category
const createCategory = async (categoryData) => {
  const response = await fetch('http://localhost:8080/api/v1/categories', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-API-Key': '60FDDA'
    },
    body: JSON.stringify(categoryData)
  });
  return response.json();
};

// Update category name
const updateCategoryName = async (categoryId, userId, name) => {
  const response = await fetch(
    `http://localhost:8080/api/v1/categories/${categoryId}/name`,
    {
      method: 'PATCH',
      headers: {
        'Content-Type': 'application/json',
        'X-API-Key': '60FDDA'
      },
      body: JSON.stringify({ userId, name })
    }
  );
  return response.json();
};

// Delete category
const deleteCategory = async (categoryId, userId) => {
  const response = await fetch(
    `http://localhost:8080/api/v1/categories/${categoryId}`,
    {
      method: 'DELETE',
      headers: {
        'Content-Type': 'application/json',
        'X-API-Key': '60FDDA'
      },
      body: JSON.stringify({ userId })
    }
  );
  return response.json();
};
```

### Python

```python
import requests

BASE_URL = 'http://localhost:8080/api/v1'
API_KEY = '60FDDA'

headers = {
    'Content-Type': 'application/json',
    'X-API-Key': API_KEY
}

# Create category
def create_category(category_data):
    response = requests.post(f'{BASE_URL}/categories', headers=headers, json=category_data)
    return response.json()

# Update category name
def update_category_name(category_id, user_id, name):
    data = {'userId': user_id, 'name': name}
    response = requests.patch(f'{BASE_URL}/categories/{category_id}/name', headers=headers, json=data)
    return response.json()

# Delete category
def delete_category(category_id, user_id):
    data = {'userId': user_id}
    response = requests.delete(f'{BASE_URL}/categories/{category_id}', headers=headers, json=data)
    return response.json()
```

---

## Response Format

All endpoints return the category object with the following structure:

```json
{
  "id": "string",
  "name": "string",
  "description": "string",
  "icon": "string",
  "color": "string",
  "categoryType": "integer (0=expense, 1=income)",
  "isDefault": "boolean",
  "isActive": "integer (0=inactive, 1=active)",
  "createdBy": "string",
  "accessTo": ["string"],
  "createdAt": "integer (milliseconds since epoch)",
  "updatedAt": "integer (milliseconds since epoch)",
  "version": "integer"
}
```

---

## Key Concepts

### Version Field
- New categories start at version 1
- Version increments on every update
- Useful for optimistic locking and conflict detection

### Timestamps
- `createdAt`: Set once when category is created, never changes
- `updatedAt`: Updated on every modification
- Both stored as milliseconds since epoch (UTC)

### Access Control
- Only users in the `accessTo` list can modify the category
- Returns 403 Forbidden if user is not authorized
- Empty `accessTo` array is stored as `[]` (not `null`)

### Soft Delete
- Categories are not permanently deleted
- Instead, `isActive` is set to 0
- Allows for recovery and audit trails

### Per-Category Locking
- Prevents race conditions on concurrent updates
- Different categories can be updated simultaneously
- Same category updates are serialized

