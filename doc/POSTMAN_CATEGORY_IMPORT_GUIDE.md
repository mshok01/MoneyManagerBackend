# Postman Category Import Guide

## Overview

This guide helps you format client-side JSON category data to be compatible with the MoneyManager Backend API for bulk importing categories via Postman.

## API Endpoint

```
POST http://localhost:8080/api/v1/categories
```

## Required Headers

```
X-API-Key: 60FDDA
Content-Type: application/json
```

## Request Body Schema

Each category request must follow this structure:

```json
{
  "id": "string (optional - auto-generated if not provided)",
  "name": "string (required, 1-100 characters)",
  "description": "string (optional)",
  "icon": "string (optional - emoji or icon name)",
  "color": "string (optional - hex color code)",
  "isDefault": "boolean (optional, defaults to false)",
  "categoryType": "integer (required: 0=expense, 1=income)",
  "createdBy": "string (optional - user ID)",
  "accessTo": "array of strings (optional - user IDs with access)"
}
```

## Field Descriptions

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `id` | string | No | Unique identifier. Auto-generated if omitted |
| `name` | string | Yes | Category name (1-100 characters) |
| `description` | string | No | Category description |
| `icon` | string | No | Icon emoji or name (e.g., "🍔", "food") |
| `color` | string | No | Hex color code (e.g., "#FF5733") |
| `isDefault` | boolean | No | Mark as default category (defaults to false) |
| `categoryType` | integer | Yes | 0 for Expense, 1 for Income |
| `createdBy` | string | No | User ID who created this category |
| `accessTo` | array | No | Array of user IDs with access to this category |

## Example JSON Requests

### Minimal Request (Expense Category)

```json
{
  "name": "Groceries",
  "categoryType": 0
}
```

### Complete Request (Expense Category)

```json
{
  "id": "cat_001",
  "name": "Groceries",
  "description": "Food and grocery shopping",
  "icon": "🛒",
  "color": "#FF5733",
  "isDefault": false,
  "categoryType": 0,
  "createdBy": "user_123",
  "accessTo": ["user_123", "user_456"]
}
```

### Income Category

```json
{
  "name": "Salary",
  "description": "Monthly salary income",
  "icon": "💰",
  "color": "#00AA00",
  "categoryType": 1,
  "createdBy": "user_123"
}
```

## Bulk Import Template

If you have multiple categories from your client, format them as individual requests:

```json
{
  "name": "Groceries",
  "description": "Food and grocery shopping",
  "icon": "🛒",
  "color": "#FF5733",
  "categoryType": 0
}
```

**Note:** Send each category as a separate POST request to the API endpoint.

## Postman Setup Instructions

### Step 1: Create New Request

1. Open Postman
2. Click **+ New** → **Request**
3. Name it: "Create Category"
4. Select **POST** method

### Step 2: Set URL

```
http://localhost:8080/api/v1/categories
```

### Step 3: Add Headers

1. Click **Headers** tab
2. Add two headers:
   - Key: `X-API-Key` | Value: `60FDDA`
   - Key: `Content-Type` | Value: `application/json`

### Step 4: Add Request Body

1. Click **Body** tab
2. Select **raw**
3. Select **JSON** from dropdown
4. Paste your category JSON data

### Step 5: Send Request

Click **Send** button

## Expected Response

### Success (201 Created)

```json
{
  "id": "auto_generated_id",
  "name": "Groceries",
  "description": "Food and grocery shopping",
  "icon": "🛒",
  "color": "#FF5733",
  "isDefault": false,
  "categoryType": 0,
  "createdBy": "user_123",
  "accessTo": ["user_123", "user_456"],
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "version": 1
}
```

### Error Responses

**401 Unauthorized** - Missing or invalid API key
```json
{
  "error": "Invalid API key"
}
```

**400 Bad Request** - Missing required fields
```json
{
  "error": "Name is required"
}
```

**500 Internal Server Error** - Server error
```json
{
  "error": "Failed to create category"
}
```

## Common Category Examples

### Expense Categories

```json
{
  "name": "Food & Dining",
  "icon": "🍽️",
  "color": "#FF6B6B",
  "categoryType": 0
}
```

```json
{
  "name": "Transportation",
  "icon": "🚗",
  "color": "#4ECDC4",
  "categoryType": 0
}
```

```json
{
  "name": "Entertainment",
  "icon": "🎬",
  "color": "#95E1D3",
  "categoryType": 0
}
```

### Income Categories

```json
{
  "name": "Salary",
  "icon": "💼",
  "color": "#00AA00",
  "categoryType": 1
}
```

```json
{
  "name": "Freelance",
  "icon": "💻",
  "color": "#00CC00",
  "categoryType": 1
}
```

## Tips for Bulk Import

1. **Prepare CSV/JSON first** - Organize your categories in a spreadsheet
2. **Convert to JSON** - Use online tools to convert CSV to JSON if needed
3. **Validate JSON** - Use JSONLint to validate syntax
4. **Test one first** - Send one category to verify API works
5. **Use Postman Collections** - Create a collection with multiple requests for batch import
6. **Check responses** - Verify each category was created successfully

## Postman Collection Import

You can create a Postman collection with multiple category requests:

1. Click **Collections** → **New Collection**
2. Name it: "MoneyManager Categories"
3. Add multiple requests (one per category)
4. Set the same headers for all requests
5. Run the collection to import all categories at once

## Troubleshooting

| Issue | Solution |
|-------|----------|
| 401 Unauthorized | Check API key is `60FDDA` in X-API-Key header |
| 400 Bad Request | Ensure `name` and `categoryType` are provided |
| Invalid JSON | Validate JSON syntax using JSONLint |
| Connection refused | Ensure backend server is running on port 8080 |
| Duplicate categories | Check if category already exists before creating |

## Next Steps

After importing categories, you can:
- Query categories via GET endpoint
- Update categories via PUT endpoint
- Delete categories via DELETE endpoint
- Assign categories to transactions

