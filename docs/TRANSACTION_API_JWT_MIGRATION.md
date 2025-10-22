# Transaction API JWT Authentication Migration

## Overview
All transaction-related API endpoints have been migrated from API Key authentication to JWT (Bearer token) authentication. This provides better security and aligns with the authentication pattern used by other endpoints in the system.

## Changes Made

### 1. Backend Changes (MoneyManagerBackend)

#### server.go
**File:** `MoneyManagerBackend/server.go` (Lines 184-197)

All transaction endpoints now use `authMiddleware.JWTAuth` instead of `authMiddleware.APIKeyAuth`:

```go
// Transactions routes
transactions := v1.Group("/transactions")
transactions.GET("/ping", handlers.TransactionsPing)                                    // No auth required
transactions.GET("", handlers.GetUserTransactions, authMiddleware.JWTAuth)              // JWT required
transactions.GET("/:id", handlers.GetTransaction, authMiddleware.JWTAuth)               // JWT required
transactions.POST("/by-account-timestamp", handlers.GetTransactionsByAccountAndTimestamp, authMiddleware.JWTAuth)  // JWT required
transactions.POST("", handlers.AddTransaction, authMiddleware.JWTAuth)                  // JWT required (was APIKeyAuth)
transactions.PUT("/:id", handlers.UpdateTransaction, authMiddleware.JWTAuth)            // JWT required (was APIKeyAuth)
transactions.DELETE("/:id", handlers.DeleteTransaction, authMiddleware.JWTAuth)         // JWT required (was APIKeyAuth)
transactions.PATCH("/:id/categoryId", handlers.UpdateCategoryId, authMiddleware.JWTAuth)        // JWT required (was APIKeyAuth)
transactions.PATCH("/:id/amount", handlers.UpdateAmount, authMiddleware.JWTAuth)               // JWT required (was APIKeyAuth)
transactions.PATCH("/:id/description", handlers.UpdateDescription, authMiddleware.JWTAuth)    // JWT required (was APIKeyAuth)
transactions.PATCH("/:id/type", handlers.UpdateType, authMiddleware.JWTAuth)                   // JWT required (was APIKeyAuth)
transactions.PATCH("/:id/transactionDate", handlers.UpdateTransactionDate, authMiddleware.JWTAuth)  // JWT required (was APIKeyAuth)
```

**Note:** The `/ping` endpoint remains public (no authentication required).

#### Handlers
No changes required to handlers. They already extract user ID from JWT context using `c.Get("UserId")`.

### 2. Client-Side Changes (MoneyManager)

#### transaction_api_service.dart
**File:** `MoneyManager/lib/services/transaction_api_service.dart`

**Changes:**
1. Added import: `import 'firebase_auth_service.dart';`
2. Removed static `_apiKey` constant
3. Updated all transaction API methods to:
   - Get JWT token from `FirebaseAuthService.instance.getIdToken()`
   - Use `Authorization: Bearer $jwtToken` header instead of `X-API-Key` header
   - Validate token is not null/empty before making request

**Methods Updated:**
- `addTransaction()` - POST /transactions
- `updateTransaction()` - PUT /transactions/:id
- `deleteTransaction()` - DELETE /transactions/:id
- `getTransactionsByAccountAndTimestamp()` - Already using JWT (no changes needed)

**Example:**
```dart
// Before
headers: {'Content-Type': 'application/json', 'X-API-Key': _apiKey}

// After
final jwtToken = await FirebaseAuthService.instance.getIdToken();
if (jwtToken == null || jwtToken.isEmpty) {
  throw Exception('Failed to get JWT token');
}
headers: {
  'Content-Type': 'application/json',
  'Authorization': 'Bearer $jwtToken',
}
```

### 3. Test Updates

#### test_transaction_api.sh
**File:** `MoneyManagerBackend/tests/test_transaction_api.sh`

**Changes:**
1. Updated header documentation to explain JWT requirement
2. Added `JWT_TOKEN` environment variable requirement
3. Created `api_call()` helper function to standardize API calls with JWT
4. Updated all 13 tests to use JWT Bearer token instead of X-API-Key
5. Added validation to check JWT_TOKEN is set before running tests

**Usage:**
```bash
export JWT_TOKEN="your-firebase-id-token"
./tests/test_transaction_api.sh
```

## API Endpoint Summary

| Endpoint | Method | Auth | Status |
|----------|--------|------|--------|
| /transactions/ping | GET | None | ✅ Public |
| /transactions | GET | JWT | ✅ Updated |
| /transactions/:id | GET | JWT | ✅ Updated |
| /transactions/by-account-timestamp | POST | JWT | ✅ Updated |
| /transactions | POST | JWT | ✅ Updated (was API Key) |
| /transactions/:id | PUT | JWT | ✅ Updated (was API Key) |
| /transactions/:id | DELETE | JWT | ✅ Updated (was API Key) |
| /transactions/:id/categoryId | PATCH | JWT | ✅ Updated (was API Key) |
| /transactions/:id/amount | PATCH | JWT | ✅ Updated (was API Key) |
| /transactions/:id/description | PATCH | JWT | ✅ Updated (was API Key) |
| /transactions/:id/type | PATCH | JWT | ✅ Updated (was API Key) |
| /transactions/:id/transactionDate | PATCH | JWT | ✅ Updated (was API Key) |

## Authentication Header Format

**Old Format (API Key):**
```
X-API-Key: 60FDDA
```

**New Format (JWT Bearer Token):**
```
Authorization: Bearer <firebase-id-token>
```

## Client Integration

The client automatically handles JWT authentication:
1. `TransactionService` calls `TransactionApiService` methods
2. `TransactionApiService` methods get JWT token from `FirebaseAuthService`
3. JWT token is included in all transaction API requests
4. `SyncService` also uses updated methods for background sync

No changes needed in calling code - all transaction operations automatically use JWT.

## Testing

### Manual Testing
```bash
# Get a Firebase ID token (from client app or Firebase CLI)
export JWT_TOKEN="your-firebase-id-token"

# Run tests
cd MoneyManagerBackend
chmod +x tests/test_transaction_api.sh
./tests/test_transaction_api.sh
```

### Expected Results
All 13 tests should pass with JWT authentication.

## Migration Notes

- ✅ All transaction endpoints now use JWT authentication
- ✅ Ping endpoint remains public (no authentication)
- ✅ Client code automatically uses JWT tokens
- ✅ No breaking changes to API response formats
- ✅ Authorization checks still use `createdBy` field for permission validation
- ✅ Backward compatibility: Old API Key authentication no longer works

## Security Benefits

1. **User-specific tokens**: Each request is authenticated with user's Firebase token
2. **Token expiration**: Firebase tokens have built-in expiration
3. **Better audit trail**: Can track which user made which request
4. **Alignment**: Consistent with other authenticated endpoints in the system
5. **Firebase integration**: Leverages Firebase's security infrastructure

