# Delete Category API - Quick Reference

## Quick Start

### Basic Request
```bash
curl -X DELETE http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001"}'
```

### Basic Response
```json
{
  "id": "cat_a1b2c3d4e5f6",
  "name": "Groceries",
  "isActive": 0,
  "version": 2,
  "updatedAt": 1697750500000
}
```

## Endpoint

```
DELETE /api/v1/categories/:id
```

## Request Format

```json
{
  "userId": "string (required)"
}
```

## Response Format

```json
{
  "id": "string",
  "name": "string",
  "description": "string",
  "icon": "string",
  "color": "string",
  "isActive": 0,
  "categoryType": "integer",
  "isDefault": "boolean",
  "createdBy": "string",
  "accessTo": ["string"],
  "createdAt": "integer",
  "updatedAt": "integer",
  "version": "integer"
}
```

## Common Use Cases

### Use Case 1: Delete Personal Category
```bash
curl -X DELETE http://localhost:8080/api/v1/categories/cat_personal_001 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001"
  }'
```

### Use Case 2: Delete Shared Category
```bash
curl -X DELETE http://localhost:8080/api/v1/categories/cat_shared_001 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_002"
  }'
```

## Error Handling

### Missing Category ID
```
Status: 400
{
  "error": "Category ID is required"
}
```

### Missing User ID
```
Status: 400
{
  "error": "User ID is required"
}
```

### User Not Authorized
```
Status: 403
{
  "error": "user does not have access to this category"
}
```

### Server Error
```
Status: 500
{
  "error": "Failed to delete category"
}
```

## Key Features

✅ **Access Control**: Only users in `accessTo` list can delete  
✅ **Soft Delete**: Category marked as inactive, not permanently removed  
✅ **Version Tracking**: Version automatically incremented  
✅ **Timestamp Update**: `updatedAt` automatically updated  
✅ **Full Response**: Returns complete updated category object  

## Testing with Postman

1. Create new DELETE request
2. URL: `http://localhost:8080/api/v1/categories/{categoryId}`
3. Headers:
   - Content-Type: application/json
   - X-API-Key: 60FDDA
4. Body (raw JSON):
```json
{
  "userId": "user_001"
}
```
5. Send request

## Implementation Details

### Service Layer (`categoriesService.go`)
- Retrieves category from store
- Verifies user is in `accessTo` list using `slices.Contains()`
- Calls store's `UpdateCategoryIsActive()` to mark as inactive
- Returns updated category

### Handler Layer (`categoriesHandler.go`)
- Extracts category ID from URL parameter
- Parses user ID from request body
- Validates both parameters
- Returns appropriate HTTP status codes
- Returns 403 for access denied, 500 for other errors

### Store Layer (`stores/category.go`)
- `UpdateCategoryIsActive()` handles locking and version increment
- Automatically updates `updatedAt` timestamp
- Increments version on update

