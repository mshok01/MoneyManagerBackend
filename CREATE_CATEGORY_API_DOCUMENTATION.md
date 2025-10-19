# Create Category API Documentation

## Endpoint Overview

**Method**: `POST`
**Path**: `/api/v1/categories`
**Base URL**: `http://localhost:8080` (development)
**Authentication**: API Key (Required)
**Content-Type**: `application/json`

## Authentication

### API Key Header (Recommended)
```
X-API-Key: 60FDDA
```

### API Key Query Parameter (Alternative)
```
?api_key=60FDDA
```

## Request

### Request Headers

```http
POST /api/v1/categories HTTP/1.1
Host: localhost:8080
Content-Type: application/json
X-API-Key: 60FDDA
```

### Request Body

```json
{
  "name": "Groceries",
  "description": "Food and groceries",
  "icon": "🛒",
  "color": "#FF5733",
  "categoryType": 0,
  "isDefault": false,
  "createdBy": "user_001",
  "accessTo": ["user_001", "user_002"]
}
```

### Request Fields

| Field | Type | Required | Description | Constraints |
|-------|------|----------|-------------|-------------|
| `name` | string | ✅ Yes | Category name | Min: 1, Max: 100 characters |
| `description` | string | ❌ No | Category description | Max: 256 characters |
| `icon` | string | ❌ No | Category icon (emoji or URL) | Any valid string |
| `color` | string | ❌ No | Category color (hex code) | Format: #RRGGBB |
| `categoryType` | integer | ✅ Yes | Category type | 0 = Expense, 1 = Income |
| `isDefault` | boolean | ❌ No | Is default category | Default: false |
| `createdBy` | string | ❌ No | User ID creating category | User identifier |
| `accessTo` | array | ❌ No | User IDs with access | Array of user IDs |
| `id` | string | ❌ No | Custom category ID | Auto-generated if not provided |

### Request Examples

#### Minimal Request (Only Required Fields)
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Groceries",
    "categoryType": 0
  }'
```

#### Complete Request (All Fields)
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
    "isDefault": false,
    "createdBy": "user_001",
    "accessTo": ["user_001", "user_002", "user_003"]
  }'
```

#### With Query Parameter API Key
```bash
curl -X POST "http://localhost:8080/api/v1/categories?api_key=60FDDA" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Salary",
    "categoryType": 1
  }'
```

## Response

### Success Response (201 Created)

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
  "accessTo": ["user_001", "user_002", "user_003"],
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "version": 1
}
```

### Response Fields

| Field | Type | Description |
|-------|------|-------------|
| `id` | string | Unique category identifier (auto-generated) |
| `name` | string | Category name |
| `description` | string | Category description |
| `icon` | string | Category icon |
| `color` | string | Category color (hex code) |
| `categoryType` | integer | 0 = Expense, 1 = Income |
| `isDefault` | boolean | Is default category |
| `isActive` | integer | 1 = Active, 0 = Inactive |
| `createdBy` | string | User ID who created the category |
| `accessTo` | array | User IDs with access to category |
| `createdAt` | integer | Creation timestamp (milliseconds since epoch, UTC) |
| `updatedAt` | integer | Last update timestamp (milliseconds since epoch, UTC) |
| `version` | integer | Version number (starts at 1, increments on updates) |

### Error Responses

#### 400 Bad Request - Missing Required Field

```json
{
  "error": "Name is required"
}
```

#### 400 Bad Request - Invalid CategoryType

```json
{
  "error": "CategoryType must be 0 (expense) or 1 (income)"
}
```

#### 400 Bad Request - Invalid Request Body

```json
{
  "error": "Invalid request body"
}
```

#### 401 Unauthorized - Missing API Key

```json
{
  "message": "Missing API key"
}
```

#### 401 Unauthorized - Invalid API Key

```json
{
  "message": "Invalid API key"
}
```

#### 500 Internal Server Error

```json
{
  "error": "Failed to create category"
}
```

## Status Codes

| Code | Status | Description |
|------|--------|-------------|
| 201 | Created | Category successfully created |
| 400 | Bad Request | Invalid request body or missing required fields |
| 401 | Unauthorized | Missing or invalid API key |
| 500 | Internal Server Error | Server error during category creation |

## Field Validation Rules

### Name
- **Required**: Yes
- **Type**: String
- **Min Length**: 1 character
- **Max Length**: 100 characters
- **Example**: "Groceries", "Salary", "Entertainment"

### CategoryType
- **Required**: Yes
- **Type**: Integer
- **Valid Values**: 0 (Expense), 1 (Income)
- **Example**: 0 for expense category, 1 for income category

### Description
- **Required**: No
- **Type**: String
- **Max Length**: 256 characters
- **Example**: "Food and groceries shopping"

### Icon
- **Required**: No
- **Type**: String
- **Format**: Emoji or URL
- **Example**: "🛒", "💰", "https://example.com/icon.png"

### Color
- **Required**: No
- **Type**: String
- **Format**: Hex color code (#RRGGBB)
- **Example**: "#FF5733", "#00FF00", "#0000FF"

### IsDefault
- **Required**: No
- **Type**: Boolean
- **Default**: false
- **Example**: true, false

### CreatedBy
- **Required**: No
- **Type**: String
- **Format**: User ID
- **Example**: "user_001", "user_a1b2c3d4e5f6"

### AccessTo
- **Required**: No
- **Type**: Array of Strings
- **Format**: Array of user IDs
- **Example**: ["user_001", "user_002", "user_003"]

## Timestamps

### CreatedAt
- **Format**: Unix timestamp in milliseconds (UTC)
- **Example**: 1697750400000
- **Meaning**: October 19, 2023, 12:00:00 UTC
- **Set**: Automatically on creation
- **Immutable**: Yes (never changes)

### UpdatedAt
- **Format**: Unix timestamp in milliseconds (UTC)
- **Example**: 1697750400000
- **Meaning**: October 19, 2023, 12:00:00 UTC
- **Set**: Automatically on creation and every update
- **Mutable**: Yes (updates on every modification)

## Version Management

### Version Field
- **Type**: Integer
- **Initial Value**: 1
- **Behavior**: Increments on every update
- **Purpose**: Enables optimistic locking and conflict detection
- **Example**: 1 (new), 2 (after 1st update), 3 (after 2nd update)

## Complete cURL Examples

### Example 1: Create Expense Category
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
    "isDefault": false,
    "createdBy": "user_001",
    "accessTo": ["user_001"]
  }'
```

### Example 2: Create Income Category
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Salary",
    "description": "Monthly salary",
    "icon": "💰",
    "color": "#00FF00",
    "categoryType": 1,
    "isDefault": true,
    "createdBy": "user_001",
    "accessTo": ["user_001", "user_002"]
  }'
```

### Example 3: Minimal Request
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Entertainment",
    "categoryType": 0
  }'
```

## Response Headers

```http
HTTP/1.1 201 Created
Content-Type: application/json
Date: Wed, 19 Oct 2023 12:00:00 GMT
Content-Length: 456
```

## Rate Limiting

Currently no rate limiting is implemented. This may be added in future versions.

## Pagination

Not applicable for single resource creation.

## Sorting

Not applicable for single resource creation.

## Filtering

Not applicable for single resource creation.

## Notes

- All timestamps are in UTC timezone
- Timestamps are in milliseconds since epoch (not seconds)
- Category IDs are auto-generated if not provided
- IsActive is automatically set to 1 (active) on creation
- Version starts at 1 and increments on every update
- API key is required for all requests
- Content-Type must be application/json

