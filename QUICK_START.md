# Quick Start - Category API

## Setup

1. **Ensure .env is configured**:
   ```
   PORT=8080
   ENV=development
   LOG_LEVEL=debug
   FIREBASE_PROJECT_ID=monemanager-1224
   FIREBASE_CREDENTIALS_PATH=./firebase-credentials.json
   COLLECTION_PREFIX=local
   ```

2. **Build the project**:
   ```bash
   cd MoneyManagerBackend
   go build -o moneymanager-backend
   ```

3. **Run the server**:
   ```bash
   ./moneymanager-backend
   ```

## Create a Category

### Using cURL

**Basic example** (auto-generate ID):
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Food & Dining",
    "description": "Groceries, restaurants, takeout",
    "icon": "restaurant",
    "color": "red",
    "categoryType": 0,
    "createdBy": "user123",
    "accessTo": []
  }'
```

**With specific ID**:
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

**Default category** (empty createdBy):
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Salary",
    "categoryType": 1,
    "createdBy": ""
  }'
```

### Response Example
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
  "categoryType": 1,
  "isDefault": false
}
```

## Required Fields

- **name**: Category name (1-100 characters)
- **categoryType**: Type of category (0=expense, 1=income)

## Optional Fields

- **id**: Unique identifier (auto-generated if not provided)
- **description**: Category description
- **icon**: Icon identifier
- **color**: Color code or name
- **isDefault**: Whether it's a default category (defaults to false)
- **accessTo**: List of user IDs with access

## Firestore Storage

Categories are stored in Firestore with the collection name:
- **Local**: `_local_categories`
- **Production**: `_prod_categories`

The collection prefix is controlled by the `COLLECTION_PREFIX` environment variable.

## Error Handling

| Status | Error | Cause |
|--------|-------|-------|
| 400 | "Name is required" | Missing name field |
| 400 | "CategoryType is required" | Missing categoryType field |
| 400 | "Invalid request body" | Malformed JSON |
| 500 | "Failed to create category" | Firestore error |

## Verify Installation

Test the ping endpoint:
```bash
curl http://localhost:8080/api/v1/categories/ping
```

Expected response:
```json
{"message":"pong! from categories service"}
```

## Files Modified/Created

- ✅ `dto/categoryDTO.go` - Request DTO
- ✅ `services/categoriesService.go` - Business logic
- ✅ `handlers/categoriesHandler.go` - HTTP handler
- ✅ `server.go` - Route registration
- ✅ `.env` - Environment configuration
- ✅ `CATEGORY_API.md` - Full documentation
- ✅ `test_category_api.sh` - Test script

## Next Steps

1. Test the API with the provided examples
2. Integrate with your frontend
3. Add authentication middleware if needed
4. Add more category endpoints (GET, UPDATE, DELETE)

