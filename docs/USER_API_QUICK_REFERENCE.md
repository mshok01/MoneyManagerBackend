# User API - Quick Reference

## Base URL
```
http://localhost:8080/api/v1/users
```

## Authentication
All endpoints (except `/ping`) require JWT authentication via Bearer token:
```
Authorization: Bearer <firebase-id-token>
```

**Note:** The `/ping` endpoint is public and requires no authentication.

---

## API Endpoints Summary

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/ping` | Health check |
| POST | `/` | Create user |
| GET | `/:id` | Get user |
| PUT | `/:id` | Update user (full) |
| DELETE | `/:id` | Delete user |
| PATCH | `/:id/name` | Update name |
| PATCH | `/:id/email` | Update email |
| PATCH | `/:id/profilePic` | Update profile picture |
| PATCH | `/:id/currency` | Update currency |
| PATCH | `/:id/firebaseUID` | Update Firebase UID |

---

## Quick Examples

### 1. Create User
```bash
curl -X POST "http://localhost:8080/api/v1/users" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "John Doe",
    "currencyCode": "USD",
    "firebaseUID": "firebase_uid_123",
    "email": "john@example.com"
  }'
```

### 2. Get User
```bash
curl -X GET "http://localhost:8080/api/v1/users/user_abc123" \
  -H "X-API-Key: 60FDDA"
```

### 3. Update User (Full)
```bash
curl -X PUT "http://localhost:8080/api/v1/users/user_abc123" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Jane Doe",
    "email": "jane@example.com"
  }'
```

### 4. Update User Name
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_abc123/name" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Jane Doe"
  }'
```

### 5. Update User Email
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_abc123/email" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "email": "jane@example.com"
  }'
```

### 6. Update User Profile Picture
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_abc123/profilePic" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "profilePic": "https://example.com/pic.jpg"
  }'
```

### 7. Update User Currency
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_abc123/currency" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "currencyCode": "EUR",
    "currencyName": "Euro"
  }'
```

### 8. Update User Firebase UID
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_abc123/firebaseUID" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "firebaseUID": "new_firebase_uid_456"
  }'
```

### 9. Delete User
```bash
curl -X DELETE "http://localhost:8080/api/v1/users/user_abc123" \
  -H "X-API-Key: 60FDDA"
```

---

## Mandatory Fields by Operation

### Create User
- `name` - User name
- `currencyCode` - Currency code
- `firebaseUID` - Firebase UID

### Update Name
- `name` - New name

### Update Email
- `email` - New email

### Update Currency
- `currencyCode` - New currency code

### Update Firebase UID
- `firebaseUID` - New Firebase UID

---

## Response Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success (GET, PUT, PATCH, DELETE) |
| 201 | Created (POST) |
| 400 | Bad Request (validation error) |
| 500 | Internal Server Error |

---

## User Object Structure

```json
{
  "id": "user_abc123",
  "name": "John Doe",
  "email": "john@example.com",
  "profilePic": "https://example.com/pic.jpg",
  "currencyCode": "USD",
  "currencyName": "US Dollar",
  "isActive": 1,
  "createdAt": 1697000000000,
  "updatedAt": 1697000000000,
  "firebaseUID": "firebase_uid_123",
  "version": 1
}
```

---

## Testing

Run the comprehensive test script:
```bash
chmod +x MoneyManagerBackend/tests/test_user_api.sh
bash MoneyManagerBackend/tests/test_user_api.sh
```

This will test all 9 endpoints with 13 test cases.

---

## Documentation

For detailed API documentation, see: `MoneyManagerBackend/docs/USER_API.md`
For implementation details, see: `MoneyManagerBackend/docs/USER_API_IMPLEMENTATION_SUMMARY.md`

