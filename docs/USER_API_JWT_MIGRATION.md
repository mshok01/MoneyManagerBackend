# User API - JWT Authentication Migration

## Overview
All user-related API endpoints have been migrated from API Key authentication to JWT (Firebase) authentication for improved security and consistency with other API endpoints.

## Changes Made

### 1. Backend Changes

#### Routes (`server.go`)
All user endpoints now use `authMiddleware.JWTAuth` instead of `authMiddleware.APIKeyAuth`:

```go
// Users routes
users := v1.Group("/users")
users.GET("/ping", handlers.UsersPing)                                    // Public - no auth
users.POST("", handlers.CreateUser, authMiddleware.JWTAuth)              // JWT required
users.GET("/:id", handlers.GetUser, authMiddleware.JWTAuth)              // JWT required
users.PUT("/:id", handlers.UpdateUser, authMiddleware.JWTAuth)           // JWT required
users.DELETE("/:id", handlers.DeleteUser, authMiddleware.JWTAuth)        // JWT required
users.PATCH("/:id/name", handlers.UpdateUserName, authMiddleware.JWTAuth)           // JWT required
users.PATCH("/:id/email", handlers.UpdateUserEmail, authMiddleware.JWTAuth)         // JWT required
users.PATCH("/:id/profilePic", handlers.UpdateUserProfilePic, authMiddleware.JWTAuth) // JWT required
users.PATCH("/:id/currency", handlers.UpdateUserCurrency, authMiddleware.JWTAuth)   // JWT required
users.PATCH("/:id/firebaseUID", handlers.UpdateUserFirebaseUID, authMiddleware.JWTAuth) // JWT required
```

**Note:** The `/ping` endpoint remains public (no authentication required).

#### Handlers
No changes required to handlers. They already extract user ID from JWT context using `c.Get("UserId")`.

### 2. Client-Side Changes (MoneyManager)

#### user_api_service.dart
**File:** `MoneyManager/lib/services/user_api_service.dart`

Already implemented with JWT authentication:
- Uses `FirebaseAuthService.instance.getIdToken()` to get JWT token
- Uses `Authorization: Bearer $jwtToken` header for all requests
- Validates token is not null/empty before making request

**Methods:**
- `updateUserName()` - PATCH /users/:id/name
- `updateUserEmail()` - PATCH /users/:id/email
- `updateUserProfilePic()` - PATCH /users/:id/profilePic
- `updateUserCurrency()` - PATCH /users/:id/currency

### 3. Documentation Updates

#### Updated Files
- `docs/USER_API.md` - Updated all curl examples to use JWT Bearer token
- `docs/USER_API_QUICK_REFERENCE.md` - Updated authentication section
- `docs/USER_API_IMPLEMENTATION_SUMMARY.md` - Updated routes documentation

#### Key Changes
- Replaced `X-API-Key: 60FDDA` with `Authorization: Bearer <firebase-id-token>`
- Added note that `/ping` endpoint is public
- Updated all curl examples

### 4. Test Script Updates

#### test_user_api.sh
**File:** `MoneyManagerBackend/tests/test_user_api.sh`

**Changes:**
1. Added JWT_TOKEN environment variable requirement check
2. Updated all API calls to use `Authorization: Bearer $JWT_TOKEN` instead of `X-API-Key`
3. Ping endpoint test no longer requires authentication
4. Added helpful error message if JWT_TOKEN is not set

**Usage:**
```bash
export JWT_TOKEN="your-firebase-id-token"
chmod +x MoneyManagerBackend/tests/test_user_api.sh
./MoneyManagerBackend/tests/test_user_api.sh
```

## API Endpoints Summary

| Method | Endpoint | Auth | Purpose |
|--------|----------|------|---------|
| GET | `/ping` | None | Health check |
| POST | `/` | JWT | Create user |
| GET | `/:id` | JWT | Get user |
| PUT | `/:id` | JWT | Update user (full) |
| DELETE | `/:id` | JWT | Delete user |
| PATCH | `/:id/name` | JWT | Update name |
| PATCH | `/:id/email` | JWT | Update email |
| PATCH | `/:id/profilePic` | JWT | Update profile picture |
| PATCH | `/:id/currency` | JWT | Update currency |
| PATCH | `/:id/firebaseUID` | JWT | Update Firebase UID |

## Authentication Details

### JWT Token Format
```
Authorization: Bearer <firebase-id-token>
```

### Token Requirements
- Must be a valid Firebase ID token
- Must contain `UserId` custom claim
- Must not be expired

### Example Request
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_123/name" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJSUzI1NiIsImtpZCI6IjEyMyJ9..." \
  -d '{"name": "New Name"}'
```

## Security Benefits

✅ **Consistent Authentication** - All user endpoints now use JWT like other resources
✅ **User-Specific Tokens** - JWT tokens are tied to specific Firebase users
✅ **Token Expiration** - Tokens expire automatically (Firebase handles this)
✅ **Better Audit Trail** - Can track which user made which request
✅ **Reduced API Key Exposure** - No more static API keys in headers

## Migration Checklist

- [x] Backend routes updated to use JWTAuth
- [x] Client-side UserApiService uses JWT
- [x] Documentation updated
- [x] Test script updated to use JWT
- [x] Ping endpoint remains public
- [x] No breaking changes to response formats

## Testing

### Manual Testing
```bash
# Get a Firebase ID token (from client app or Firebase CLI)
export JWT_TOKEN="your-firebase-id-token"

# Run tests
cd MoneyManagerBackend
chmod +x tests/test_user_api.sh
./tests/test_user_api.sh
```

### Expected Results
All 13 tests should pass with JWT authentication.

## Backward Compatibility

⚠️ **Breaking Change:** Old API Key authentication no longer works for user endpoints.

If you have existing integrations using API Key authentication, you must update them to use JWT Bearer tokens.

## Next Steps

1. Test the migration with your client applications
2. Update any external integrations to use JWT
3. Monitor authentication failures in logs
4. Consider implementing token refresh logic if needed

## Support

For issues or questions about JWT authentication:
1. Check Firebase documentation: https://firebase.google.com/docs/auth
2. Review middleware implementation: `MoneyManagerBackend/middleware/auth.go`
3. Check test script for examples: `MoneyManagerBackend/tests/test_user_api.sh`

