# Update Category APIs Implementation Summary

## Overview

Implemented 5 new PATCH endpoints to update individual category fields:
1. Update Category Name
2. Update Category Description
3. Update Category Icon
4. Update Category Color
5. Update Category AccessTo

All endpoints verify user access before allowing updates.

---

## Files Modified

### 1. `MoneyManagerBackend/services/categoriesService.go`

**Added 5 service functions:**

- `UpdateCategoryName(categoryID, userID, name)` - Updates category name
- `UpdateCategoryDescription(categoryID, userID, description)` - Updates description
- `UpdateCategoryIcon(categoryID, userID, icon)` - Updates icon
- `UpdateCategoryColor(categoryID, userID, color)` - Updates color
- `UpdateCategoryAccessTo(categoryID, userID, accessTo)` - Updates access list

**Common Pattern:**
```go
// 1. Verify user access
categoryStore := stores.NewCategoryStore()
category, err := categoryStore.GetCategory(categoryID)
if !slices.Contains(category.AccessTo, userID) {
    return nil, errors.New("user does not have access to this category")
}

// 2. Update field via store
updatedCategory, err := categoryStore.UpdateCategoryName(categoryID, name)
return updatedCategory, err
```

### 2. `MoneyManagerBackend/dto/categoryDTO.go`

**Added 5 request DTOs:**

```go
type UpdateCategoryNameRequest struct {
    UserID string `json:"userId" validate:"required"`
    Name   string `json:"name" validate:"required,min=1,max=100"`
}

type UpdateCategoryDescriptionRequest struct {
    UserID      string `json:"userId" validate:"required"`
    Description string `json:"description"`
}

type UpdateCategoryIconRequest struct {
    UserID string `json:"userId" validate:"required"`
    Icon   string `json:"icon"`
}

type UpdateCategoryColorRequest struct {
    UserID string `json:"userId" validate:"required"`
    Color  string `json:"color"`
}

type UpdateCategoryAccessToRequest struct {
    UserID   string   `json:"userId" validate:"required"`
    AccessTo []string `json:"accessTo"`
}
```

### 3. `MoneyManagerBackend/handlers/categoriesHandler.go`

**Added 5 handler functions:**

- `UpdateCategoryName(c echo.Context)` - Handles PATCH /categories/:id/name
- `UpdateCategoryDescription(c echo.Context)` - Handles PATCH /categories/:id/description
- `UpdateCategoryIcon(c echo.Context)` - Handles PATCH /categories/:id/icon
- `UpdateCategoryColor(c echo.Context)` - Handles PATCH /categories/:id/color
- `UpdateCategoryAccessTo(c echo.Context)` - Handles PATCH /categories/:id/accessTo

**Common Pattern:**
```go
// 1. Extract categoryId from URL
categoryID := c.Param("id")

// 2. Parse request body
req := new(dto.UpdateCategoryNameRequest)
c.Bind(req)

// 3. Validate parameters
if req.UserID == "" || req.Name == "" {
    return c.JSON(http.StatusBadRequest, ...)
}

// 4. Call service
category, err := services.UpdateCategoryName(categoryID, req.UserID, req.Name)

// 5. Handle errors
if err != nil {
    if err.Error() == "user does not have access to this category" {
        return c.JSON(http.StatusForbidden, ...)
    }
    return c.JSON(http.StatusInternalServerError, ...)
}

// 6. Return updated category
return c.JSON(http.StatusOK, category)
```

### 4. `MoneyManagerBackend/server.go`

**Added 5 routes:**

```go
categories.PATCH("/:id/name", handlers.UpdateCategoryName, authMiddleware.APIKeyAuth)
categories.PATCH("/:id/description", handlers.UpdateCategoryDescription, authMiddleware.APIKeyAuth)
categories.PATCH("/:id/icon", handlers.UpdateCategoryIcon, authMiddleware.APIKeyAuth)
categories.PATCH("/:id/color", handlers.UpdateCategoryColor, authMiddleware.APIKeyAuth)
categories.PATCH("/:id/accessTo", handlers.UpdateCategoryAccessTo, authMiddleware.APIKeyAuth)
```

---

## API Endpoints

### 1. Update Name
```
PATCH /api/v1/categories/:id/name
{
  "userId": "user_001",
  "name": "New Name"
}
```

### 2. Update Description
```
PATCH /api/v1/categories/:id/description
{
  "userId": "user_001",
  "description": "New description"
}
```

### 3. Update Icon
```
PATCH /api/v1/categories/:id/icon
{
  "userId": "user_001",
  "icon": "🛒"
}
```

### 4. Update Color
```
PATCH /api/v1/categories/:id/color
{
  "userId": "user_001",
  "color": "#FF5733"
}
```

### 5. Update AccessTo
```
PATCH /api/v1/categories/:id/accessTo
{
  "userId": "user_001",
  "accessTo": ["user_001", "user_002"]
}
```

---

## Features

✅ **Access Control**: Only users in `accessTo` list can update  
✅ **Version Management**: Version automatically incremented  
✅ **Timestamp Update**: `updatedAt` automatically updated  
✅ **Atomic Updates**: Each field updated independently  
✅ **Per-Category Locking**: Prevents race conditions  
✅ **Comprehensive Logging**: Debug and info level logging  
✅ **Proper Error Handling**: Returns appropriate HTTP status codes  
✅ **Input Validation**: Validates required fields  

---

## HTTP Status Codes

| Code | Scenario |
|------|----------|
| 200 | Update successful |
| 400 | Missing required fields |
| 403 | User not authorized |
| 500 | Server error |

---

## Integration with Existing Code

### Store Layer
- Uses existing update methods:
  - `UpdateCategoryName()`
  - `UpdateCategoryDescription()`
  - `UpdateCategoryIcon()`
  - `UpdateCategoryColor()`
  - `UpdateCategoryAccessTo()`
- All methods handle locking and version increment automatically

### Service Layer
- Follows existing pattern from `DeleteCategory()`
- Verifies user access before updating
- Uses store for all database operations
- Proper error handling and logging

### Handler Layer
- Follows existing pattern from `DeleteCategory()`
- Validates input parameters
- Returns appropriate HTTP status codes
- Returns 403 for access denied, 500 for other errors

---

## Documentation

Created two documentation files:
1. `UPDATE_CATEGORY_APIS.md` - Comprehensive API documentation
2. `UPDATE_CATEGORY_QUICK_REFERENCE.md` - Quick reference guide

Both include:
- Endpoint details
- Request/response formats
- Error handling
- Code examples (cURL, JavaScript, Python)
- Postman setup instructions

---

## Testing

### cURL Examples

```bash
# Update Name
curl -X PATCH http://localhost:8080/api/v1/categories/cat_001/name \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "name": "New Name"}'

# Update AccessTo
curl -X PATCH http://localhost:8080/api/v1/categories/cat_001/accessTo \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "accessTo": ["user_001", "user_002"]}'
```

### Success Case
- User is in `accessTo` list
- Field is updated
- Returns 200 with updated category

### Failure Cases
- Missing category ID → 400
- Missing user ID → 400
- User not in `accessTo` → 403
- Category not found → 500
- Database error → 500

