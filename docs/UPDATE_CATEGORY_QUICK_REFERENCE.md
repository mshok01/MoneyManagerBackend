# Update Category APIs - Quick Reference

## All Endpoints

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/categories/:id/name` | PATCH | Update category name |
| `/categories/:id/description` | PATCH | Update category description |
| `/categories/:id/icon` | PATCH | Update category icon |
| `/categories/:id/color` | PATCH | Update category color |
| `/categories/:id/accessTo` | PATCH | Update category access list |

---

## Quick Examples

### Update Name
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_001/name \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "name": "Groceries"}'
```

### Update Description
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_001/description \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "description": "Food shopping"}'
```

### Update Icon
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_001/icon \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "icon": "🛒"}'
```

### Update Color
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_001/color \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "color": "#FF5733"}'
```

### Update AccessTo
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_001/accessTo \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "accessTo": ["user_001", "user_002"]}'
```

---

## Request Format Template

```json
{
  "userId": "string (required)",
  "fieldName": "value (depends on endpoint)"
}
```

---

## Response Format

All endpoints return the updated category object:

```json
{
  "id": "string",
  "name": "string",
  "description": "string",
  "icon": "string",
  "color": "string",
  "categoryType": "integer",
  "isDefault": "boolean",
  "isActive": "integer",
  "createdBy": "string",
  "accessTo": ["string"],
  "createdAt": "integer",
  "updatedAt": "integer",
  "version": "integer"
}
```

---

## Error Codes

| Code | Meaning |
|------|---------|
| 200 | Success |
| 400 | Missing required fields |
| 403 | User not authorized |
| 500 | Server error |

---

## JavaScript/Fetch Examples

### Update Name
```javascript
const updateCategoryName = async (categoryId, userId, name) => {
  const response = await fetch(
    `http://localhost:8080/api/v1/categories/${categoryId}/name`,
    {
      method: 'PATCH',
      headers: {
        'Content-Type': 'application/json',
        'X-API-Key': '60FDDA'
      },
      body: JSON.stringify({ userId, name })
    }
  );
  return response.json();
};
```

### Update AccessTo
```javascript
const updateCategoryAccessTo = async (categoryId, userId, accessTo) => {
  const response = await fetch(
    `http://localhost:8080/api/v1/categories/${categoryId}/accessTo`,
    {
      method: 'PATCH',
      headers: {
        'Content-Type': 'application/json',
        'X-API-Key': '60FDDA'
      },
      body: JSON.stringify({ userId, accessTo })
    }
  );
  return response.json();
};
```

---

## Python Examples

### Update Name
```python
import requests

def update_category_name(category_id, user_id, name):
    url = f'http://localhost:8080/api/v1/categories/{category_id}/name'
    headers = {
        'Content-Type': 'application/json',
        'X-API-Key': '60FDDA'
    }
    data = {'userId': user_id, 'name': name}
    
    response = requests.patch(url, headers=headers, json=data)
    return response.json()
```

### Update AccessTo
```python
def update_category_access_to(category_id, user_id, access_to):
    url = f'http://localhost:8080/api/v1/categories/{category_id}/accessTo'
    headers = {
        'Content-Type': 'application/json',
        'X-API-Key': '60FDDA'
    }
    data = {'userId': user_id, 'accessTo': access_to}
    
    response = requests.patch(url, headers=headers, json=data)
    return response.json()
```

---

## Postman Setup

1. Create new PATCH request
2. URL: `http://localhost:8080/api/v1/categories/{categoryId}/{field}`
3. Headers:
   - Content-Type: application/json
   - X-API-Key: 60FDDA
4. Body (raw JSON):
```json
{
  "userId": "user_001",
  "fieldName": "value"
}
```
5. Send request

---

## Key Points

✅ All endpoints require API Key authentication  
✅ User must be in category's `accessTo` list  
✅ Version automatically incremented  
✅ `updatedAt` automatically updated  
✅ Returns full updated category object  
✅ Per-category locking prevents race conditions  

