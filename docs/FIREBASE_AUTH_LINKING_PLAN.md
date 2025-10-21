# Firebase Auth Linking Plan - MManager

## Overview
This document outlines the implementation plan for Firebase authentication linking, allowing anonymous users to add Google/Apple backup accounts to their existing anonymous accounts.

## Current State
- Users can sign in anonymously with Firebase
- Anonymous users have a `userId` claim in Firebase custom token
- User data is stored in Firestore with `firebaseUID` mapping
- Backend has JWT token generation and verification

## Feature Scope - Phase 1: Google Linking Only

### Use Case 1: New Google Account (First Time)
**Scenario:** Anonymous user adds Google backup account for the first time

**Flow:**
1. User is logged in with anonymous account (has `userId` claim)
2. User taps "Add Backup Account" → Google Sign-In
3. Client gets Google OAuth credentials
4. Client attempts to link: `FirebaseAuth.instance.currentUser.linkWithCredential(googleCredential)`
5. **Success Case:** Account linked successfully
   - Firebase automatically links the accounts
   - Client calls backend: `POST /auth/link-account` with:
     - `anonymousIdToken` (current anonymous user's token)
     - `googleIdToken` (new Google account's token)
     - `googleEmail` (from Google credentials)
   - Backend:
     - Verifies both tokens
     - Updates user email in Firestore
     - Updates Firebase user email
     - Returns new JWT token with refreshed claims
   - Client refreshes token and updates UI

### Use Case 2: Google Account Already Exists (Existing User)
**Scenario:** Anonymous user tries to link with Google account that already has user data

**Flow:**
1. User is logged in with anonymous account
2. User taps "Add Backup Account" → Google Sign-In
3. Client gets Google OAuth credentials
4. Client attempts to link: `FirebaseAuth.instance.currentUser.linkWithCredential(googleCredential)`
5. **Error Case:** `credential-already-in-use` or `email-already-in-use`
   - Firebase throws error because Google account is already linked to another user
   - Client catches error and:
     - Gets current anonymous user data (personId, profile, etc.)
     - Gets fresh idToken from anonymous account (force refresh)
     - Signs out from anonymous account
     - Signs in with Google account
     - Gets idToken from Google account
     - Calls backend: `POST /auth/link-existing-account` with:
       - `anonymousIdToken` (from step above)
       - `googleIdToken` (from Google sign-in)
       - `anonymousUserId` (from anonymous account)
       - `googleUserId` (from Google account)
     - Backend:
       - Verifies both tokens
       - Merges data from anonymous account to Google account
       - Updates Firebase user email
       - Deletes or marks anonymous account as merged
       - Returns new JWT token for Google account
     - Client updates local state to use Google account

## Backend Implementation Plan

### 1. New DTOs

```go
// LinkAccountRequest - for new Google account linking
type LinkAccountRequest struct {
    AnonymousIdToken string `json:"anonymousIdToken" validate:"required"`
    GoogleIdToken    string `json:"googleIdToken" validate:"required"`
    GoogleEmail      string `json:"googleEmail" validate:"required"`
}

// LinkAccountResponse
type LinkAccountResponse struct {
    User          *models.User `json:"user"`
    AuthToken     string       `json:"authToken"`     // JWT token
    FirebaseToken string       `json:"firebaseToken"` // Firebase custom token
}

// LinkExistingAccountRequest - for existing Google account linking
type LinkExistingAccountRequest struct {
    AnonymousIdToken string `json:"anonymousIdToken" validate:"required"`
    GoogleIdToken    string `json:"googleIdToken" validate:"required"`
    AnonymousUserId  string `json:"anonymousUserId" validate:"required"`
    GoogleUserId     string `json:"googleUserId" validate:"required"`
}

// LinkExistingAccountResponse
type LinkExistingAccountResponse struct {
    User          *models.User `json:"user"`
    AuthToken     string       `json:"authToken"`
    FirebaseToken string       `json:"firebaseToken"`
    MergedData    map[string]interface{} `json:"mergedData"` // Info about merged data
}
```

### 2. New Auth Service Methods

```go
// LinkNewGoogleAccount - links new Google account to anonymous account
func LinkNewGoogleAccount(req *dto.LinkAccountRequest) (*dto.LinkAccountResponse, error)

// LinkExistingGoogleAccount - merges existing Google account with anonymous account
func LinkExistingGoogleAccount(req *dto.LinkExistingAccountRequest) (*dto.LinkExistingAccountResponse, error)

// MergeUserData - merges data from source user to target user
func MergeUserData(sourceUserId, targetUserId string) error
```

### 3. New Auth Middleware Functions

```go
// GetUserIdFromToken - extracts userId from token claims
func GetUserIdFromToken(idToken string) (string, error)

// GetFirebaseUIDFromToken - extracts Firebase UID from token
func GetFirebaseUIDFromToken(idToken string) (string, error)

// LinkFirebaseAccounts - links two Firebase accounts
func LinkFirebaseAccounts(sourceUID, targetUID string) error
```

### 4. New Auth Handlers

```go
// LinkNewGoogleAccount godoc
// @Summary Link new Google account to anonymous account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LinkAccountRequest true "Link account request"
// @Success 200 {object} dto.LinkAccountResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /auth/link-account [post]
func LinkNewGoogleAccount(c echo.Context) error

// LinkExistingGoogleAccount godoc
// @Summary Link existing Google account to anonymous account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dto.LinkExistingAccountRequest true "Link existing account request"
// @Success 200 {object} dto.LinkExistingAccountResponse
// @Failure 400 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /auth/link-existing-account [post]
func LinkExistingGoogleAccount(c echo.Context) error
```

### 5. Routes

```go
// In server.go or routes file
authGroup.POST("/link-account", handlers.LinkNewGoogleAccount)
authGroup.POST("/link-existing-account", handlers.LinkExistingGoogleAccount)
```

## Data Merge Strategy (Use Case 2)

When merging anonymous account to existing Google account:

1. **User Record:**
   - Keep Google account's user record as primary
   - Update email from Google account
   - Preserve other fields from Google account

2. **Accounts:**
   - Migrate all accounts from anonymous user to Google user
   - Update `userId` foreign key in accounts

3. **Transactions:**
   - Migrate all transactions from anonymous user to Google user
   - Update `userId` foreign key in transactions

4. **Categories:**
   - Migrate all categories from anonymous user to Google user
   - Update `userId` foreign key in categories

5. **Payment Sources:**
   - Migrate all payment sources from anonymous user to Google user
   - Update `userId` foreign key in payment sources

6. **Devices:**
   - Migrate all devices from anonymous user to Google user
   - Update `userId` foreign key in devices

7. **Cleanup:**
   - Mark anonymous user as merged/deleted
   - Or delete anonymous user record entirely

## Client-Side Implementation Plan

### 1. Update Firebase Authentication Helper

```dart
// Add method to link new Google account
Future<UserCredential?> linkNewGoogleAccount(String fcmToken) async

// Add method to handle existing account linking
Future<FirebaseUserDetails> linkExistingGoogleAccount(String fcmToken) async

// Add method to merge user data on backend
Future<void> mergeUserDataOnBackend(
  String anonymousIdToken,
  String googleIdToken,
  String anonymousUserId,
  String googleUserId,
) async
```

### 2. Update Backup Account Screen

- Show current backup status
- If no backup: Show "Add Backup Account" button
- If backup exists: Show provider icon and email
- Handle linking flow with proper error handling

### 3. Error Handling

- Handle `credential-already-in-use` error
- Handle `email-already-in-use` error
- Handle network errors
- Handle Firebase errors
- Show appropriate user messages

## Security Considerations

1. **Token Verification:**
   - Always verify both tokens on backend
   - Ensure tokens are not expired
   - Verify token claims match expected user IDs

2. **Data Integrity:**
   - Use transactions for data merging
   - Ensure no data loss during migration
   - Validate all foreign key updates

3. **Firebase Security:**
   - Use Firebase Admin SDK for account operations
   - Ensure proper IAM permissions
   - Log all linking operations

4. **User Verification:**
   - Verify user owns both accounts
   - Check email consistency
   - Validate Firebase UIDs

## Testing Plan

### Unit Tests
- Test token verification
- Test data merging logic
- Test error handling

### Integration Tests
- Test complete linking flow (new account)
- Test complete linking flow (existing account)
- Test data migration
- Test error scenarios

### Manual Testing
- Test with real Firebase project
- Test with real Google OAuth
- Test with Firestore
- Test error scenarios

## Implementation Order

1. Create DTOs
2. Add middleware functions for token extraction
3. Implement service methods
4. Implement handlers
5. Add routes
6. Test backend APIs
7. Implement client-side logic
8. End-to-end testing

## Future Enhancements

1. Apple account linking
2. Email/password account linking
3. Account unlinking
4. Multiple backup accounts
5. Account recovery flow
6. Data sync across devices

## References

- GlibChat Firebase Authentication Helper: `GlibChat/lib/firebase/firebase_authentication_helper.dart`
- Current Auth Service: `MoneyManagerBackend/services/authService.go`
- Current Auth Middleware: `MoneyManagerBackend/middleware/auth.go`
- Firebase Admin SDK: https://firebase.google.com/docs/auth/admin/manage-sessions

