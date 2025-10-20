# Category APIs - Complete Summary

## All Available Category Endpoints

### Create Category
```
POST /api/v1/categories
```
Creates a new category with initial version 1.

### Delete Category (Soft Delete)
```
DELETE /api/v1/categories/:id
```
Marks category as inactive (isActive = 0).

### Update Category Name
```
PATCH /api/v1/categories/:id/name
```
Updates the category name.

### Update Category Description
```
PATCH /api/v1/categories/:id/description
```
Updates the category description.

### Update Category Icon
```
PATCH /api/v1/categories/:id/icon
```
Updates the category icon (emoji or icon code).

### Update Category Color
```
PATCH /api/v1/categories/:id/color
```
Updates the category color (hex code).

### Update Category AccessTo
```
PATCH /api/v1/categories/:id/accessTo
```
Updates the list of users who have access to the category.

---

## Common Request Pattern

All update endpoints follow this pattern:

```json
{
  "userId": "string (required)",
  "fieldName": "value (depends on endpoint)"
}
```

---

## Common Response Pattern

All endpoints return the updated category object:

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
  "createdAt": "integer (milliseconds)",
  "updatedAt": "integer (milliseconds)",
  "version": "integer"
}
```

---

## Key Features

✅ **Access Control**: Only users in `accessTo` list can modify  
✅ **Version Tracking**: Version auto-incremented on each update  
✅ **Timestamp Management**: `updatedAt` auto-updated  
✅ **Atomic Updates**: Each field updated independently  
✅ **Per-Category Locking**: Prevents race conditions  
✅ **Soft Delete**: Categories marked inactive, not permanently deleted  
✅ **Comprehensive Logging**: Debug and info level logging  
✅ **Input Validation**: Required fields validated  
✅ **Error Handling**: Appropriate HTTP status codes  

---

## HTTP Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success |
| 201 | Created (POST only) |
| 400 | Bad request (missing required fields) |
| 403 | Forbidden (user not authorized) |
| 500 | Internal server error |

---

## Authentication

All endpoints require API Key authentication:

```
X-API-Key: 60FDDA
```

Or as query parameter:
```
?api_key=60FDDA
```

---

## Files Modified

1. **MoneyManagerBackend/services/categoriesService.go**
   - Added 5 update service functions
   - All verify user access before updating

2. **MoneyManagerBackend/handlers/categoriesHandler.go**
   - Added 5 update handler functions
   - All validate input and return appropriate status codes

3. **MoneyManagerBackend/dto/categoryDTO.go**
   - Added 5 request DTOs
   - All include userId and field-specific data

4. **MoneyManagerBackend/server.go**
   - Added 5 PATCH routes
   - All require API Key authentication

---

## Quick Examples

### Update Name
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_001/name \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "name": "New Name"}'
```

### Update AccessTo
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_001/accessTo \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "accessTo": ["user_001", "user_002"]}'
```

### Delete Category
```bash
curl -X DELETE http://localhost:8080/api/v1/categories/cat_001 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001"}'
```

---

## Documentation Files

1. **UPDATE_CATEGORY_APIS.md** - Comprehensive documentation
2. **UPDATE_CATEGORY_QUICK_REFERENCE.md** - Quick reference guide
3. **DELETE_CATEGORY_API.md** - Delete API documentation
4. **DELETE_CATEGORY_API_REFERENCE.md** - Delete API quick reference

---

## Architecture

### Handler Layer
- Extracts parameters from URL and request body
- Validates input
- Calls service layer
- Returns appropriate HTTP status codes

### Service Layer
- Verifies user access (checks if userId in accessTo)
- Calls store layer for database operations
- Handles business logic
- Proper error handling and logging

### Store Layer
- Manages per-category locking
- Handles version increment
- Updates timestamps
- Persists to Firestore

### Database Layer (mmdb)
- Generic Firestore operations
- Handles actual data persistence

---

## Access Control

All update operations verify that the requesting user is in the category's `accessTo` list:

```go
if !slices.Contains(category.AccessTo, userID) {
    return nil, errors.New("user does not have access to this category")
}
```

Returns 403 Forbidden if user is not authorized.

---

## Version Management

Each update automatically increments the version:
- New categories start at version 1
- Each update increments version by 1
- Useful for optimistic locking and conflict detection

---

## Timestamp Management

- `createdAt`: Set once when category is created, never changes
- `updatedAt`: Updated on every modification (create, update, delete)
- Both stored as milliseconds since epoch (UTC)

---

## Testing Recommendations

1. Test successful updates with authorized user
2. Test access denied with unauthorized user
3. Test missing required fields
4. Test version increment on each update
5. Test timestamp updates
6. Test soft delete (isActive = 0)
7. Test concurrent updates (per-category locking)
8. Test empty accessTo array handling

