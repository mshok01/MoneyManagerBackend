# Payment Sources API - Quick Reference

## Base URL
```
http://localhost:8080/api/v1/paymentSources
```

## Authentication
```
X-API-Key: 60FDDA
```

---

## API Endpoints Summary

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/ping` | Health check |
| POST | `/` | Create payment source |
| DELETE | `/:id` | Delete payment source |
| PATCH | `/:id/name` | Update name |
| PATCH | `/:id/description` | Update description |
| PATCH | `/:id/icon` | Update icon |
| PATCH | `/:id/color` | Update color |
| PATCH | `/:id/accessTo` | Update access list |

---

## Quick Examples

### 1. Create Payment Source
```bash
curl -X POST http://localhost:8080/api/v1/paymentSources \
  -H "X-API-Key: 60FDDA" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Credit Card",
    "icon": "💳",
    "color": "#FF5733",
    "createdBy": "user_001",
    "accessTo": ["user_001"]
  }'
```

### 2. Update Name
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/name \
  -H "X-API-Key: 60FDDA" \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user_001",
    "name": "Primary Credit Card"
  }'
```

### 3. Update Color
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/color \
  -H "X-API-Key: 60FDDA" \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user_001",
    "color": "#0066FF"
  }'
```

### 4. Update AccessTo
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/accessTo \
  -H "X-API-Key: 60FDDA" \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user_001",
    "accessTo": ["user_001", "user_002"]
  }'
```

### 5. Delete Payment Source
```bash
curl -X DELETE http://localhost:8080/api/v1/paymentSources/ps_001 \
  -H "X-API-Key: 60FDDA" \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user_001"
  }'
```

---

## Request/Response Format

### Create Request
```json
{
  "name": "string (required)",
  "description": "string",
  "icon": "string",
  "color": "string",
  "isDefault": "boolean",
  "createdBy": "string",
  "accessTo": ["string"]
}
```

### Update Request (All Fields)
```json
{
  "userId": "string (required)",
  "name/description/icon/color/accessTo": "value"
}
```

### Response
```json
{
  "id": "string",
  "name": "string",
  "description": "string",
  "icon": "string",
  "color": "string",
  "isActive": 1,
  "createdBy": "string",
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "accessTo": ["string"],
  "isDefault": false,
  "version": 1
}
```

---

## Status Codes

| Code | Meaning |
|------|---------|
| 200 | OK - Request successful |
| 201 | Created - Resource created |
| 400 | Bad Request - Invalid input |
| 401 | Unauthorized - Missing/invalid API key |
| 500 | Internal Server Error - Server error |

---

## Common Errors

| Error | Cause | Solution |
|-------|-------|----------|
| Missing API key | No X-API-Key header | Add `X-API-Key: 60FDDA` header |
| Name is required | Missing name field | Include `"name"` in request |
| Invalid request body | Malformed JSON | Check JSON syntax |
| User does not have access | User not in accessTo list | Add user to accessTo or use authorized user |
| Payment source not found | Invalid ID | Verify payment source ID |

---

## Model Fields

| Field | Type | Description |
|-------|------|-------------|
| id | string | Unique identifier |
| name | string | Payment source name |
| description | string | Description |
| icon | string | Icon emoji |
| color | string | Color code |
| isActive | int | 1=active, 0=inactive |
| createdBy | string | Creator user ID |
| createdAt | int64 | Creation timestamp (ms) |
| updatedAt | int64 | Update timestamp (ms) |
| accessTo | array | User IDs with access |
| isDefault | bool | Default payment source |
| version | int | Version number |

---

## Features

✅ Auto-generated IDs  
✅ Automatic timestamps  
✅ Version tracking  
✅ Access control  
✅ Soft delete  
✅ Field-level updates  
✅ Concurrent operation safety  
✅ API Key authentication  

---

## Firestore Collections

- **Local**: `_local_paymentSources`
- **Production**: `_prod_paymentSources`

---

## Related Documentation

- [Complete API Documentation](./PAYMENT_SOURCES_API.md)
- [Create API Details](./CREATE_PAYMENT_SOURCE_API_DOCUMENTATION.md)
- [Update APIs Details](./UPDATE_PAYMENT_SOURCE_APIS.md)
- [Delete API Details](./DELETE_PAYMENT_SOURCE_API.md)

