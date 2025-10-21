# Firebase Auth Linking - Quick Reference

## Two Scenarios at a Glance

### Scenario 1: New Google Account ✅
```
Anonymous User → Google Sign-In → Link Success → Update Email → Done
```
- **Error:** None (first time)
- **Backend Endpoint:** `POST /auth/link-account`
- **Action:** Update user email, generate new JWT

### Scenario 2: Existing Google Account ⚠️
```
Anonymous User → Google Sign-In → Link Error → Merge Data → Switch Account
```
- **Error:** `credential-already-in-use` or `email-already-in-use`
- **Backend Endpoint:** `POST /auth/link-existing-account`
- **Action:** Merge all data from anonymous to Google account

## Backend Implementation Checklist

### DTOs to Create (dto/authDTO.go)
```go
type LinkAccountRequest struct {
    AnonymousIdToken string
    GoogleIdToken    string
    GoogleEmail      string
}

type LinkAccountResponse struct {
    User          *models.User
    AuthToken     string
    FirebaseToken string
}

type LinkExistingAccountRequest struct {
    AnonymousIdToken string
    GoogleIdToken    string
    AnonymousUserId  string
    GoogleUserId     string
}

type LinkExistingAccountResponse struct {
    User          *models.User
    AuthToken     string
    FirebaseToken string
    MergedData    map[string]interface{}
}
```

### Service Methods (services/authService.go)
```go
func LinkNewGoogleAccount(req *dto.LinkAccountRequest) (*dto.LinkAccountResponse, error)
func LinkExistingGoogleAccount(req *dto.LinkExistingAccountRequest) (*dto.LinkExistingAccountResponse, error)
func MergeUserData(sourceUserId, targetUserId string) error
```

### Middleware Functions (middleware/auth.go)
```go
func GetUserIdFromToken(idToken string) (string, error)
func GetFirebaseUIDFromToken(idToken string) (string, error)
```

### Handlers (handlers/authHandler.go)
```go
func LinkNewGoogleAccount(c echo.Context) error
func LinkExistingGoogleAccount(c echo.Context) error
```

### Routes (server.go)
```go
authGroup.POST("/link-account", handlers.LinkNewGoogleAccount)
authGroup.POST("/link-existing-account", handlers.LinkExistingGoogleAccount)
```

## Data Migration (Scenario 2)

When merging anonymous account to Google account:

| Collection | Action |
|-----------|--------|
| Users | Keep Google user, update email |
| Accounts | Update userId to Google user |
| Transactions | Update userId to Google user |
| Categories | Update userId to Google user |
| Payment Sources | Update userId to Google user |
| Devices | Update userId to Google user |

## Client-Side Implementation

### Firebase Helper Methods
```dart
// Link new Google account
Future<UserCredential?> linkNewGoogleAccount(String fcmToken)

// Handle existing account linking
Future<FirebaseUserDetails> linkExistingGoogleAccount(String fcmToken)

// Merge data on backend
Future<void> mergeUserDataOnBackend(
  String anonymousIdToken,
  String googleIdToken,
  String anonymousUserId,
  String googleUserId,
)
```

### Error Handling
```dart
try {
  // Attempt to link
} on FirebaseAuthException catch (e) {
  if (e.code == 'credential-already-in-use' || 
      e.code == 'email-already-in-use') {
    // Handle existing account scenario
  }
}
```

## Testing Scenarios

### Test Case 1: New Google Account
1. Create anonymous user
2. Get Google OAuth credentials
3. Call `POST /auth/link-account`
4. Verify user email updated
5. Verify JWT token returned

### Test Case 2: Existing Google Account
1. Create anonymous user (User A)
2. Create Google user (User B) with data
3. Try to link User A with User B's Google account
4. Verify error handling
5. Call `POST /auth/link-existing-account`
6. Verify data merged
7. Verify User A's data now under User B

### Test Case 3: Error Scenarios
- Invalid tokens
- Expired tokens
- Non-existent users
- Network errors
- Firebase errors

## Key Points to Remember

✅ **Always verify both tokens on backend**
✅ **Use Firestore transactions for data migration**
✅ **Update all foreign keys during merge**
✅ **Generate new JWT token after linking**
✅ **Log all linking operations**
✅ **Handle errors gracefully**

## Common Issues & Solutions

| Issue | Solution |
|-------|----------|
| Token expired | Force refresh token before sending |
| Data not migrated | Use Firestore transactions |
| Foreign key mismatch | Verify all collections updated |
| User confusion | Show clear UI feedback |
| Firebase errors | Log and handle gracefully |

## References

- Plan: `FIREBASE_AUTH_LINKING_PLAN.md`
- Summary: `FIREBASE_AUTH_LINKING_SUMMARY.md`
- GlibChat: `GlibChat/lib/firebase/firebase_authentication_helper.dart`

## Implementation Order

1. Create DTOs
2. Add middleware functions
3. Implement service methods
4. Create handlers
5. Add routes
6. Test backend
7. Implement client
8. End-to-end testing

---

**Quick Start:** Read `FIREBASE_AUTH_LINKING_PLAN.md` for detailed implementation guide

