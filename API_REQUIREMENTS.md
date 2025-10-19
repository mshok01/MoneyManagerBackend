# Category API - Field Requirements

## Endpoint
**POST /api/v1/categories**

## Required Fields (Must be provided)

| Field | Type | Description | Validation |
|-------|------|-------------|-----------|
| `name` | string | Category name | 1-100 characters, required |
| `categoryType` | integer | Type of category | Required, 0=expense, 1=income |

## Optional Fields (Can be omitted)

| Field | Type | Description | Default |
|-------|------|-------------|---------|
| `id` | string | Unique identifier | Auto-generated UUID if not provided |
| `description` | string | Category description | Empty string |
| `icon` | string | Icon name/identifier | Empty string |
| `color` | string | Color code or name | Empty string |
| `isDefault` | boolean | Whether it's a default category | false |
| `createdBy` | string | User ID who created this category (empty = default category) | Empty string |
| `accessTo` | array of strings | User IDs with access | Empty array |

## Request Examples

### Minimal Request (Only Required Fields)
```json
{
  "name": "Food & Dining",
  "categoryType": 0
}
```

### Full Request (All Fields)
```json
{
  "id": "expense_food",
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

### With Auto-Generated ID
```json
{
  "name": "Transportation",
  "description": "Car, gas, public transport",
  "icon": "directions_car",
  "color": "blue",
  "categoryType": 0,
  "createdBy": "user123",
  "accessTo": []
}
```

### Default Category (Empty CreatedBy)
```json
{
  "name": "Salary",
  "categoryType": 1,
  "createdBy": ""
}
```

## Response (201 Created)

```json
{
  "id": "abc123def456",
  "name": "Food & Dining",
  "description": "Groceries, restaurants, takeout",
  "icon": "restaurant",
  "color": "red",
  "isActive": 1,
  "createdBy": "",
  "createdAt": 1729360800000,
  "updatedAt": 1729360800000,
  "accessTo": ["user1", "user2"],
  "categoryType": 0,
  "isDefault": false
}
```

## Error Responses

### 400 Bad Request - Missing Name
```json
{
  "error": "Name is required"
}
```

### 400 Bad Request - Invalid CategoryType
```json
{
  "error": "CategoryType must be 0 (expense) or 1 (income)"
}
```

### 400 Bad Request - Invalid JSON
```json
{
  "error": "Invalid request body"
}
```

### 500 Internal Server Error
```json
{
  "error": "Failed to create category"
}
```

## cURL Examples

### Minimal Request
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Food & Dining",
    "categoryType": 0
  }'
```

### Full Request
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

### Default Category
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Salary",
    "categoryType": 1,
    "createdBy": ""
  }'
```

## Notes

- **Timestamps**: Stored in UTC milliseconds since epoch
- **isActive**: Always set to 1 (active) when creating a new category
- **createdBy**: User ID who created the category. Empty string means it's a default category
- **isDefault**: Defaults to false if not provided
- **accessTo**: Defaults to empty array if not provided
- **icon & color**: Optional fields, can be empty strings
- **categoryType**: 0 = expense, 1 = income (required)
- **Firestore Collection**: `_local_categories` (local) or `_prod_categories` (production)

## CategoryType Enum

| Value | Type | Description |
|-------|------|-------------|
| 0 | integer | Expense category |
| 1 | integer | Income category |

