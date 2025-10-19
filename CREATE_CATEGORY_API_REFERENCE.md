# Create Category API - Quick Reference Guide

## Quick Start

### Basic Request
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"name": "Groceries", "categoryType": 0}'
```

### Basic Response
```json
{
  "id": "cat_a1b2c3d4e5f6",
  "name": "Groceries",
  "categoryType": 0,
  "isActive": 1,
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "version": 1
}
```

## API Endpoint

| Property | Value |
|----------|-------|
| **Method** | POST |
| **Path** | /api/v1/categories |
| **Base URL** | http://localhost:8080 |
| **Authentication** | API Key (Required) |
| **Content-Type** | application/json |

## Authentication Methods

### Method 1: Header (Recommended)
```bash
-H "X-API-Key: 60FDDA"
```

### Method 2: Query Parameter
```bash
?api_key=60FDDA
```

## Request Body Schema

```json
{
  "name": "string (required, 1-100 chars)",
  "categoryType": "integer (required, 0 or 1)",
  "description": "string (optional, max 256 chars)",
  "icon": "string (optional, emoji or URL)",
  "color": "string (optional, hex code #RRGGBB)",
  "isDefault": "boolean (optional, default: false)",
  "createdBy": "string (optional, user ID)",
  "accessTo": "array (optional, user IDs)",
  "id": "string (optional, auto-generated if not provided)"
}
```

## Response Body Schema

```json
{
  "id": "string (auto-generated)",
  "name": "string",
  "description": "string",
  "icon": "string",
  "color": "string",
  "categoryType": "integer (0 or 1)",
  "isDefault": "boolean",
  "isActive": "integer (1 = active)",
  "createdBy": "string",
  "accessTo": "array",
  "createdAt": "integer (milliseconds since epoch)",
  "updatedAt": "integer (milliseconds since epoch)",
  "version": "integer (starts at 1)"
}
```

## Common Use Cases

### Use Case 1: Create Personal Expense Category
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Groceries",
    "description": "Food and groceries",
    "icon": "🛒",
    "color": "#FF5733",
    "categoryType": 0,
    "createdBy": "user_001",
    "accessTo": ["user_001"]
  }'
```

### Use Case 2: Create Shared Expense Category
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Household Expenses",
    "description": "Shared household expenses",
    "icon": "🏠",
    "color": "#3498DB",
    "categoryType": 0,
    "createdBy": "user_001",
    "accessTo": ["user_001", "user_002", "user_003"]
  }'
```

### Use Case 3: Create Income Category
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Salary",
    "description": "Monthly salary",
    "icon": "💰",
    "color": "#27AE60",
    "categoryType": 1,
    "isDefault": true,
    "createdBy": "user_001",
    "accessTo": ["user_001"]
  }'
```

### Use Case 4: Create Default Category
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Other",
    "categoryType": 0,
    "isDefault": true
  }'
```

### Use Case 5: Minimal Request
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Entertainment",
    "categoryType": 0
  }'
```

## Category Types

| Type | Value | Description | Example |
|------|-------|-------------|---------|
| Expense | 0 | Money spent | Groceries, Utilities, Entertainment |
| Income | 1 | Money earned | Salary, Bonus, Investment Returns |

## Status Codes

| Code | Meaning | Description |
|------|---------|-------------|
| 201 | Created | Category successfully created |
| 400 | Bad Request | Invalid input or missing required fields |
| 401 | Unauthorized | Missing or invalid API key |
| 500 | Server Error | Internal server error |

## Error Scenarios

### Error 1: Missing Required Field
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"categoryType": 0}'
```
**Response**: 400 Bad Request
```json
{"error": "Name is required"}
```

### Error 2: Invalid CategoryType
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"name": "Test", "categoryType": 5}'
```
**Response**: 400 Bad Request
```json
{"error": "CategoryType must be 0 (expense) or 1 (income)"}
```

### Error 3: Missing API Key
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -d '{"name": "Test", "categoryType": 0}'
```
**Response**: 401 Unauthorized
```json
{"message": "Missing API key"}
```

### Error 4: Invalid API Key
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: INVALID" \
  -d '{"name": "Test", "categoryType": 0}'
```
**Response**: 401 Unauthorized
```json
{"message": "Invalid API key"}
```

## Field Constraints

| Field | Min | Max | Format |
|-------|-----|-----|--------|
| name | 1 | 100 | Text |
| description | - | 256 | Text |
| icon | - | - | Emoji or URL |
| color | - | - | #RRGGBB |
| categoryType | - | - | 0 or 1 |

## Timestamps

### Format
- **Type**: Unix timestamp in milliseconds
- **Timezone**: UTC
- **Example**: 1697750400000 = Oct 19, 2023 12:00:00 UTC

### Conversion Examples
```
JavaScript: new Date(1697750400000)
Python: datetime.fromtimestamp(1697750400000/1000)
Go: time.UnixMilli(1697750400000)
```

## Version Management

- **Initial Version**: 1
- **Increments**: On every update
- **Purpose**: Optimistic locking and conflict detection
- **Example Timeline**:
  - Create: version = 1
  - Update name: version = 2
  - Update color: version = 3

## Response Examples

### Minimal Response
```json
{
  "id": "cat_001",
  "name": "Groceries",
  "categoryType": 0,
  "isActive": 1,
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "version": 1
}
```

### Complete Response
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

## Testing with Postman

### Setup
1. Create new POST request
2. URL: `http://localhost:8080/api/v1/categories`
3. Headers:
   - Content-Type: application/json
   - X-API-Key: 60FDDA
4. Body (raw JSON):
```json
{
  "name": "Groceries",
  "categoryType": 0
}
```

## Testing with JavaScript/Fetch

```javascript
const response = await fetch('http://localhost:8080/api/v1/categories', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'X-API-Key': '60FDDA'
  },
  body: JSON.stringify({
    name: 'Groceries',
    categoryType: 0
  })
});

const data = await response.json();
console.log(data);
```

## Testing with Python/Requests

```python
import requests

response = requests.post(
  'http://localhost:8080/api/v1/categories',
  headers={
    'Content-Type': 'application/json',
    'X-API-Key': '60FDDA'
  },
  json={
    'name': 'Groceries',
    'categoryType': 0
  }
)

print(response.json())
```

## Best Practices

1. **Always use HTTPS in production**
2. **Store API key securely** (environment variables, secrets manager)
3. **Use header method** for API key (not query parameter)
4. **Validate input** before sending request
5. **Handle errors** gracefully in client code
6. **Use meaningful category names**
7. **Set appropriate colors** for UI consistency
8. **Provide descriptions** for clarity
9. **Use emojis** for better UX
10. **Test thoroughly** before production deployment

