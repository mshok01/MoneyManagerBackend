# Category API Documentation

## Overview
This document describes the Category API endpoints for creating and managing categories in the MoneyManager backend.

## Environment Setup

### Local Development
When running locally, the `.env` file should include:
```
COLLECTION_PREFIX=local
```

This ensures that Firestore collections are prefixed with `_local_` (e.g., `_local_categories`) to avoid conflicts with production data.

### Collection Naming
- **Local**: `_local_categories`
- **Production**: `_prod_categories`

## Endpoints

### 1. Create Category
**Endpoint**: `POST /api/v1/categories`

**Description**: Creates a new category and stores it in Firestore. Returns the full category JSON object after storing.

**Request Body**:
```json
{
  "id": "cat_001",
  "name": "Food & Dining",
  "description": "Groceries, restaurants, takeout",
  "icon": "restaurant",
  "color": "red",
  "isDefault": false,
  "categoryType": 0,
  "createdBy": "user123",
  "accessTo": ["user1", "user2"]
}
```

**Request Fields**:
- `id` (string, optional): Unique identifier for the category. If not provided, a UUID will be auto-generated.
- `name` (string, required): Name of the category (1-100 characters)
- `description` (string, optional): Description of the category
- `icon` (string, optional): Icon name/identifier for the category
- `color` (string, optional): Color code or name for the category
- `isDefault` (boolean, optional): Whether this is a default category (defaults to false)
- `categoryType` (integer, required): Type of category (0=expense, 1=income)
- `createdBy` (string, optional): User ID who created this category (empty = default category)
- `accessTo` (array of strings, optional): List of user IDs who have access to this category

**Response** (201 Created):
```json
{
  "id": "cat_001",
  "name": "Food & Dining",
  "description": "Groceries, restaurants, takeout",
  "icon": "restaurant",
  "color": "red",
  "isActive": 1,
  "createdBy": "user123",
  "createdAt": 1729360800000,
  "updatedAt": 1729360800000,
  "accessTo": ["user1", "user2"],
  "categoryType": 0,
  "isDefault": false
}
```

**Error Responses**:
- `400 Bad Request`: Missing required fields (name, categoryType) or invalid request body
- `500 Internal Server Error`: Failed to save category to Firestore

## Category Model

The Category model includes the following fields:

```go
type Category struct {
    ID           string   `json:"id"`           // Unique identifier
    Name         string   `json:"name"`         // Category name
    Description  string   `json:"description"` // Category description
    Icon         string   `json:"icon"`         // Icon identifier
    Color        string   `json:"color"`        // Color code/name
    IsActive     int      `json:"isActive"`     // 1 for active, 0 for inactive
    CreatedBy    string   `json:"createdBy"`    // User who created the category
    CreatedAt    int64    `json:"createdAt"`    // Creation timestamp (milliseconds)
    UpdatedAt    int64    `json:"updatedAt"`    // Last update timestamp (milliseconds)
    AccessTo     []string `json:"accessTo"`     // List of user IDs with access
    CategoryType int      `json:"categoryType"` // Type of category (0=expense, 1=income)
    IsDefault    bool     `json:"isDefault"`    // Whether it's a default category
}
```

## Example Usage

### Using cURL

**Create a category with auto-generated ID**:
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Transportation",
    "description": "Car, gas, public transport",
    "icon": "directions_car",
    "color": "blue",
    "isDefault": false,
    "categoryType": 0,
    "createdBy": "user123",
    "accessTo": []
  }'
```

**Create a category with specific ID**:
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -d '{
    "id": "expense_food",
    "name": "Food & Dining",
    "description": "Groceries, restaurants, takeout",
    "icon": "restaurant",
    "color": "red",
    "isDefault": false,
    "categoryType": 0,
    "createdBy": "user123",
    "accessTo": ["user1", "user2"]
  }'
```

**Create a default category** (empty createdBy):
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Salary",
    "categoryType": 1,
    "createdBy": ""
  }'
```

## Testing

Run the test script to verify the API:
```bash
chmod +x test_category_api.sh
./test_category_api.sh
```

The test script includes:
1. Ping endpoint test
2. Create category with all fields
3. Create category with auto-generated ID
4. Error handling tests (missing required fields)

## Notes

- Timestamps are stored in UTC milliseconds since epoch
- Categories are stored in Firestore with the collection name determined by the `COLLECTION_PREFIX` environment variable
- The `isActive` field defaults to 1 (active) when creating a new category
- If no `id` is provided, a unique ID is auto-generated using UUID

