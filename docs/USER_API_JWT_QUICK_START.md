# User API - JWT Authentication Quick Start

## What Changed

✅ All user API endpoints now use **JWT authentication** instead of API Key
✅ Client-side already uses JWT (no changes needed)
✅ `/ping` endpoint remains public (no authentication)

## Before (API Key)
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_123/name" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"name": "New Name"}'
```

## After (JWT)
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_123/name" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <firebase-id-token>" \
  -d '{"name": "New Name"}'
```

## API Endpoints

| Endpoint | Auth | Purpose |
|----------|------|---------|
| GET `/ping` | None | Health check |
| POST `/` | JWT | Create user |
| GET `/:id` | JWT | Get user |
| PUT `/:id` | JWT | Update user |
| DELETE `/:id` | JWT | Delete user |
| PATCH `/:id/name` | JWT | Update name |
| PATCH `/:id/email` | JWT | Update email |
| PATCH `/:id/profilePic` | JWT | Update profile picture |
| PATCH `/:id/currency` | JWT | Update currency |
| PATCH `/:id/firebaseUID` | JWT | Update Firebase UID |

## Testing

### Get a JWT Token
```bash
# From Firebase CLI
firebase auth:export --format=json

# Or from your client app
# Use FirebaseAuthService.instance.getIdToken()
```

### Run Tests
```bash
export JWT_TOKEN="your-firebase-id-token"
chmod +x MoneyManagerBackend/tests/test_user_api.sh
./MoneyManagerBackend/tests/test_user_api.sh
```

### Test Individual Endpoint
```bash
# Update user name
curl -X PATCH "http://localhost:8080/api/v1/users/user_123/name" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{"name": "New Name"}'

# Get user
curl -X GET "http://localhost:8080/api/v1/users/user_123" \
  -H "Authorization: Bearer $JWT_TOKEN"

# Create user
curl -X POST "http://localhost:8080/api/v1/users" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "name": "John Doe",
    "currencyCode": "USD",
    "firebaseUID": "firebase_uid_123"
  }'
```

## Client-Side (Flutter)

The client-side is already integrated with JWT authentication:

```dart
// In user_api_service.dart
final jwtToken = await FirebaseAuthService.instance.getIdToken();
if (jwtToken == null || jwtToken.isEmpty) {
  throw Exception('Failed to get JWT token');
}

final response = await http.patch(
  Uri.parse('$_baseUrl/users/$userId/name'),
  headers: {
    'Content-Type': 'application/json',
    'Authorization': 'Bearer $jwtToken',
  },
  body: jsonEncode({'name': name}),
);
```

## Error Responses

### Missing JWT Token
```json
{
  "message": "Missing Authorization header"
}
```
Status: 401 Unauthorized

### Invalid JWT Token
```json
{
  "message": "Invalid or expired token"
}
```
Status: 403 Forbidden

### Valid Request
```json
{
  "id": "user_123",
  "name": "New Name",
  "email": "user@example.com",
  "currencyCode": "USD",
  "currencyName": "US Dollar",
  "profilePic": "https://example.com/pic.jpg",
  "isActive": 1,
  "createdAt": 1697000000000,
  "updatedAt": 1697000000000,
  "firebaseUID": "firebase_uid_123",
  "version": 1
}
```
Status: 200 OK

## Migration Checklist

- [x] Backend routes updated
- [x] Client-side updated
- [x] Documentation updated
- [x] Tests updated
- [x] Ping endpoint remains public

## Files Changed

### Backend
- `MoneyManagerBackend/server.go` - Routes updated to use JWTAuth
- `MoneyManagerBackend/docs/USER_API.md` - Documentation updated
- `MoneyManagerBackend/docs/USER_API_QUICK_REFERENCE.md` - Quick reference updated
- `MoneyManagerBackend/docs/USER_API_IMPLEMENTATION_SUMMARY.md` - Summary updated
- `MoneyManagerBackend/tests/test_user_api.sh` - Tests updated to use JWT

### Client
- `MoneyManager/lib/services/user_api_service.dart` - Already uses JWT (no changes)

## Support

For more details, see:
- `MoneyManagerBackend/docs/USER_API_JWT_MIGRATION.md` - Full migration guide
- `MoneyManagerBackend/docs/USER_API.md` - Complete API documentation
- `MoneyManagerBackend/middleware/auth.go` - JWT middleware implementation

