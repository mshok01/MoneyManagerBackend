# Delete Category API Documentation

## Endpoint Overview

**Method**: `DELETE`
**Path**: `/api/v1/categories/:id`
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
DELETE /api/v1/categories/:id HTTP/1.1
Host: localhost:8080
Content-Type: application/json
X-API-Key: 60FDDA
```

### URL Parameters

| Parameter | Type | Required | Description |
|-----------|------|----------|-------------|
| `id` | string | ✅ Yes | Category ID to delete |

### Request Body

```json
{
  "userId": "user_001"
}
```

### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `userId` | string | ✅ Yes | User ID requesting the deletion |

## Response

### Success Response (200 OK)

```json
{
  "id": "cat_a1b2c3d4e5f6",
  "name": "Groceries",
  "description": "Food and groceries shopping",
  "icon": "🛒",
  "color": "#FF5733",
  "categoryType": 0,
  "isDefault": false,
  "isActive": 0,
  "createdBy": "user_001",
  "accessTo": ["user_001", "user_002"],
  "createdAt": 1697750400000,
  "updatedAt": 1697750500000,
  "version": 2
}
```

### Error Responses

#### 400 Bad Request - Missing Category ID
```json
{
  "error": "Category ID is required"
}
```

#### 400 Bad Request - Missing User ID
```json
{
  "error": "User ID is required"
}
```

#### 403 Forbidden - User Not Authorized
```json
{
  "error": "user does not have access to this category"
}
```

#### 500 Internal Server Error
```json
{
  "error": "Failed to delete category"
}
```

## Behavior

1. **Access Verification**: The API verifies that the provided `userId` is in the category's `accessTo` list
2. **Soft Delete**: Instead of permanently deleting, the category is marked as inactive (`isActive = 0`)
3. **Version Increment**: The category's version is automatically incremented
4. **Timestamp Update**: The `updatedAt` timestamp is updated to the current time
5. **Response**: Returns the updated category object with `isActive = 0`

## Examples

### cURL Example
```bash
curl -X DELETE http://localhost:8080/api/v1/categories/cat_a1b2c3d4e5f6 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001"
  }'
```

### JavaScript/Fetch Example
```javascript
const deleteCategory = async (categoryId, userId) => {
  const response = await fetch(`http://localhost:8080/api/v1/categories/${categoryId}`, {
    method: 'DELETE',
    headers: {
      'Content-Type': 'application/json',
      'X-API-Key': '60FDDA'
    },
    body: JSON.stringify({
      userId: userId
    })
  });

  if (!response.ok) {
    const error = await response.json();
    throw new Error(error.error || 'Failed to delete category');
  }

  const category = await response.json();
  console.log('Category deleted:', category);
  return category;
};

// Usage
deleteCategory('cat_a1b2c3d4e5f6', 'user_001');
```

### Python Example
```python
import requests
import json

def delete_category(category_id, user_id):
    url = f'http://localhost:8080/api/v1/categories/{category_id}'
    headers = {
        'Content-Type': 'application/json',
        'X-API-Key': '60FDDA'
    }
    data = {
        'userId': user_id
    }
    
    response = requests.delete(url, headers=headers, json=data)
    
    if response.status_code == 200:
        print('Category deleted:', response.json())
        return response.json()
    else:
        print('Error:', response.json())
        raise Exception(response.json()['error'])

# Usage
delete_category('cat_a1b2c3d4e5f6', 'user_001')
```

## Status Codes

| Code | Description |
|------|-------------|
| 200 | Category successfully marked as inactive |
| 400 | Bad request (missing required fields) |
| 403 | User does not have access to this category |
| 500 | Internal server error |

## Notes

- The category is not permanently deleted from Firestore; it's marked as inactive
- Only users in the category's `accessTo` list can delete it
- The version field is automatically incremented on deletion
- The `updatedAt` timestamp is automatically updated

