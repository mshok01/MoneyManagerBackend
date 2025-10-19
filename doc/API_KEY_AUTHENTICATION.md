# API Key Authentication Implementation ✅

## Overview

The CreateCategory API endpoint now requires API key authentication. This provides a temporary security layer while JWT-based authentication is being developed for future phases.

## What Was Implemented

### 1. API Key Configuration

**Environment Variable**: `API_ACCESS_CODE`
- **Location**: `.env` file
- **Format**: 6-character alphanumeric string
- **Example**: `60FDDA`
- **Constant**: Defined in `conf/constants.go` as `API_KEY = "API_ACCESS_CODE"`

### 2. Middleware Implementation

**File**: `middleware/auth.go`
**Function**: `APIKeyAuth(next echo.HandlerFunc) echo.HandlerFunc`

The middleware:
1. Checks for API key in request header (`X-API-Key`)
2. Falls back to query parameter (`api_key`) if not in header
3. Validates against environment variable `API_ACCESS_CODE`
4. Returns 401 Unauthorized if missing or invalid
5. Proceeds to handler if valid

### 3. Route Protection

**Endpoint**: `POST /api/v1/categories`
**Handler**: `handlers.CreateCategory`
**Middleware**: `authMiddleware.APIKeyAuth`

The middleware is applied to the CreateCategory route in `server.go`:
```go
categories.POST("", handlers.CreateCategory, authMiddleware.APIKeyAuth)
```

## Configuration

### .env File

Add the following to your `.env` file:
```
API_ACCESS_CODE=60FDDA
```

### Environment Variables

| Variable | Value | Description |
|----------|-------|-------------|
| `API_ACCESS_CODE` | 6-char alphanumeric | API key for CreateCategory endpoint |

## Usage

### Request with Header (Recommended)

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
    "isDefault": 0,
    "isActive": 1,
    "accessTo": ["user_001"]
  }'
```

### Request with Query Parameter

```bash
curl -X POST "http://localhost:8080/api/v1/categories?api_key=60FDDA" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Groceries",
    "description": "Food and groceries",
    "icon": "🛒",
    "color": "#FF5733",
    "categoryType": 0,
    "isDefault": 0,
    "isActive": 1,
    "accessTo": ["user_001"]
  }'
```

## API Responses

### Success Response (200 Created)

```json
{
  "id": "cat_001",
  "name": "Groceries",
  "description": "Food and groceries",
  "icon": "🛒",
  "color": "#FF5733",
  "categoryType": 0,
  "isDefault": 0,
  "isActive": 1,
  "accessTo": ["user_001"],
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "version": 1
}
```

### Missing API Key (401 Unauthorized)

```json
{
  "message": "Missing API key"
}
```

### Invalid API Key (401 Unauthorized)

```json
{
  "message": "Invalid API key"
}
```

## Middleware Details

### Location
`middleware/auth.go` - Lines 122-142

### Implementation
```go
func APIKeyAuth(next echo.HandlerFunc) echo.HandlerFunc {
    return func(c echo.Context) error {
        // Check API key from header
        apiKey := c.Request().Header.Get("X-API-Key")
        if apiKey == "" {
            // If not in header, check query parameter
            apiKey = c.QueryParam("api_key")
        }

        if apiKey == "" {
            return echo.NewHTTPError(http.StatusUnauthorized, "Missing API key")
        }

        accessCode := os.Getenv(conf.API_KEY)
        if apiKey != accessCode {
            return echo.NewHTTPError(http.StatusUnauthorized, "Invalid API key")
        }

        return next(c)
    }
}
```

## Files Modified

### 1. `.env`
- Added `API_ACCESS_CODE=60FDDA`

### 2. `server.go`
- Imported `authMiddleware "github.com/moneymanager/moneymanager-backend/middleware"`
- Applied `authMiddleware.APIKeyAuth` middleware to CreateCategory route

### 3. `middleware/auth.go`
- Already contains `APIKeyAuth` middleware (no changes needed)

### 4. `conf/constants.go`
- Already contains `API_KEY = "API_ACCESS_CODE"` constant (no changes needed)

## Security Considerations

### Current Implementation (Phase 1)
✅ API key validation
✅ Header and query parameter support
✅ Environment variable configuration
✅ 401 Unauthorized responses

### Future Implementation (Phase 2)
🔄 JWT-based authentication
🔄 User-specific tokens
🔄 Token expiration
🔄 Refresh token mechanism
🔄 Role-based access control

## Testing

### Test with Valid API Key
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"name": "Test", "categoryType": 0}'
```

Expected: 201 Created with category data

### Test with Invalid API Key
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: INVALID" \
  -d '{"name": "Test", "categoryType": 0}'
```

Expected: 401 Unauthorized

### Test with Missing API Key
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -d '{"name": "Test", "categoryType": 0}'
```

Expected: 401 Unauthorized

## Deployment

### Development
- API_ACCESS_CODE is set in `.env` file
- Default value: `60FDDA`

### Staging/Production
- Set `API_ACCESS_CODE` environment variable
- Use strong, randomly generated 6-character alphanumeric string
- Rotate API key periodically
- Store securely in environment configuration

## Migration Path to JWT

When implementing JWT authentication in Phase 2:
1. Keep APIKeyAuth middleware for backward compatibility
2. Add JWT middleware for new endpoints
3. Gradually migrate existing endpoints to JWT
4. Deprecate API key authentication
5. Remove API key middleware in Phase 3

## Build Status

✅ **Successful** - All changes compile without errors

## Summary

The CreateCategory API endpoint is now protected with API key authentication:
- ✅ API key required in header or query parameter
- ✅ Configured via environment variable
- ✅ 6-character alphanumeric format
- ✅ 401 Unauthorized for missing/invalid keys
- ✅ Ready for production deployment
- ✅ Prepared for JWT migration in Phase 2

