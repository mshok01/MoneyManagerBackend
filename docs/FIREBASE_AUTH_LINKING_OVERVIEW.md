# Firebase Auth Linking - Complete Overview

## 📋 Planning Status: COMPLETE ✅

A comprehensive plan for Firebase authentication linking has been created and documented. This feature allows anonymous users to add Google backup accounts to their existing accounts.

## 📚 Documentation Files Created

### 1. **FIREBASE_AUTH_LINKING_PLAN.md** (Main Reference)
   - Complete implementation guide
   - Use case scenarios
   - Backend API specifications
   - Data merge strategy
   - Security considerations
   - Testing plan
   - Implementation order

### 2. **FIREBASE_AUTH_LINKING_SUMMARY.md** (Executive Summary)
   - Quick overview of both scenarios
   - Implementation checklist
   - API endpoints
   - Key implementation details
   - Next steps

### 3. **FIREBASE_AUTH_LINKING_QUICK_REFERENCE.md** (Developer Guide)
   - Quick reference for developers
   - Code snippets
   - Testing scenarios
   - Common issues & solutions
   - Implementation order

### 4. **FIREBASE_AUTH_LINKING_SCENARIOS.md** (Detailed Flows)
   - Detailed flow diagrams for both scenarios
   - Step-by-step backend implementation
   - Code examples
   - Comparison table
   - Error handling
   - Testing checklist

## 🎯 Two Main Scenarios

### Scenario 1: New Google Account (First Time)
**When:** User links Google account for the first time
**Firebase:** Automatically links the accounts
**Backend:** Updates user email, generates new JWT
**Endpoint:** `POST /auth/link-account`
**Complexity:** Low ⭐

### Scenario 2: Existing Google Account (Already Has Data)
**When:** User tries to link with Google account that already has user data
**Firebase:** Throws `credential-already-in-use` error
**Backend:** Merges all data from anonymous to Google account
**Endpoint:** `POST /auth/link-existing-account`
**Complexity:** High ⭐⭐⭐

## 🏗️ Architecture Overview

```
┌─────────────────────────────────────────────────────────────┐
│                      CLIENT (Flutter)                       │
│  - Anonymous User                                           │
│  - Google Sign-In                                           │
│  - Error Handling                                           │
│  - Token Management                                         │
└─────────────────────────────────────────────────────────────┘
                            ↕
┌─────────────────────────────────────────────────────────────┐
│                    FIREBASE (Google)                        │
│  - Anonymous Account                                        │
│  - Google Account                                           │
│  - Account Linking                                          │
│  - Custom Claims (userId)                                   │
└─────────────────────────────────────────────────────────────┘
                            ↕
┌─────────────────────────────────────────────────────────────┐
│                   BACKEND (Go/Echo)                         │
│  - Token Verification                                       │
│  - User Email Update                                        │
│  - Data Migration                                           │
│  - JWT Generation                                           │
└─────────────────────────────────────────────────────────────┘
                            ↕
┌─────────────────────────────────────────────────────────────┐
│                  FIRESTORE (Database)                       │
│  - Users Collection                                         │
│  - Accounts Collection                                      │
│  - Transactions Collection                                  │
│  - Categories Collection                                    │
│  - Payment Sources Collection                               │
│  - Devices Collection                                       │
└─────────────────────────────────────────────────────────────┘
```

## 📊 Data Flow

### Scenario 1: New Account
```
Anonymous User (ID: user_a)
    ↓
Google Sign-In (Success)
    ↓
POST /auth/link-account
    ↓
Backend: Verify Tokens
    ↓
Backend: Update User Email
    ↓
Backend: Generate JWT
    ↓
Client: Update Local State
    ↓
User Linked ✅
```

### Scenario 2: Existing Account
```
Anonymous User (ID: user_a)
    ↓
Google Sign-In (Error: credential-already-in-use)
    ↓
Client: Get Fresh Tokens
    ↓
Client: Sign Out → Sign In with Google
    ↓
POST /auth/link-existing-account
    ↓
Backend: Verify Both Tokens
    ↓
Backend: Merge All Data (user_a → user_b)
    ↓
Backend: Update Firebase
    ↓
Backend: Generate JWT for user_b
    ↓
Client: Update Local State
    ↓
User Switched to Google Account ✅
```

## 🔧 Implementation Phases

### Phase 1: Planning ✅ COMPLETE
- [x] Analyze requirements
- [x] Design architecture
- [x] Create documentation
- [x] Plan implementation

### Phase 2: Backend Implementation (Next)
- [ ] Create DTOs
- [ ] Add middleware functions
- [ ] Implement service methods
- [ ] Create handlers
- [ ] Add routes
- [ ] Write tests

### Phase 3: Client Implementation
- [ ] Update Firebase helper
- [ ] Add linking methods
- [ ] Implement error handling
- [ ] Update UI
- [ ] Test flows

### Phase 4: Testing & Documentation
- [ ] Unit tests
- [ ] Integration tests
- [ ] End-to-end testing
- [ ] Update API docs
- [ ] Create user guide

## 📝 API Endpoints

### Endpoint 1: Link New Google Account
```
POST /auth/link-account
Content-Type: application/json

Request:
{
  "anonymousIdToken": "firebase_id_token_anonymous",
  "googleIdToken": "firebase_id_token_google",
  "googleEmail": "user@gmail.com"
}

Response (200 OK):
{
  "user": {
    "id": "user_abc",
    "name": "John Doe",
    "email": "user@gmail.com",
    "profilePic": "...",
    "currencyCode": "USD",
    "currencyName": "US Dollar",
    "firebaseUID": "firebase_uid_google",
    "isActive": 1,
    "createdAt": 1634567890000,
    "updatedAt": 1634567890000,
    "version": 1
  },
  "authToken": "jwt_token_here",
  "firebaseToken": ""
}

Error (400 Bad Request):
{
  "error": "Invalid request body"
}

Error (401 Unauthorized):
{
  "error": "Invalid or expired token"
}
```

### Endpoint 2: Link Existing Google Account
```
POST /auth/link-existing-account
Content-Type: application/json

Request:
{
  "anonymousIdToken": "firebase_id_token_anonymous",
  "googleIdToken": "firebase_id_token_google",
  "anonymousUserId": "user_a",
  "googleUserId": "user_b"
}

Response (200 OK):
{
  "user": {
    "id": "user_b",
    "name": "John Doe",
    "email": "user@gmail.com",
    "profilePic": "...",
    "currencyCode": "USD",
    "currencyName": "US Dollar",
    "firebaseUID": "firebase_uid_google",
    "isActive": 1,
    "createdAt": 1634567890000,
    "updatedAt": 1634567890000,
    "version": 1
  },
  "authToken": "jwt_token_here",
  "firebaseToken": "",
  "mergedData": {
    "accountsMigrated": true,
    "transactionsMigrated": true,
    "categoriesMigrated": true,
    "paymentSourcesMigrated": true,
    "devicesMigrated": true
  }
}

Error (400 Bad Request):
{
  "error": "User mismatch"
}

Error (401 Unauthorized):
{
  "error": "Invalid or expired token"
}
```

## 🔐 Security Checklist

- [ ] Always verify both tokens on backend
- [ ] Extract and validate userId from claims
- [ ] Verify token expiration
- [ ] Ensure user owns both accounts
- [ ] Use Firestore transactions for atomic operations
- [ ] Validate all foreign key updates
- [ ] Log all linking operations
- [ ] Implement rate limiting
- [ ] Handle errors gracefully
- [ ] Audit trail for data migration

## 📋 Implementation Checklist

### Backend (services/authService.go)
- [ ] `LinkNewGoogleAccount(req *dto.LinkAccountRequest) (*dto.LinkAccountResponse, error)`
- [ ] `LinkExistingGoogleAccount(req *dto.LinkExistingAccountRequest) (*dto.LinkExistingAccountResponse, error)`
- [ ] `MergeUserData(sourceUserId, targetUserId string) error`

### Middleware (middleware/auth.go)
- [ ] `GetUserIdFromToken(idToken string) (string, error)`
- [ ] `GetFirebaseUIDFromToken(idToken string) (string, error)`

### Handlers (handlers/authHandler.go)
- [ ] `LinkNewGoogleAccount(c echo.Context) error`
- [ ] `LinkExistingGoogleAccount(c echo.Context) error`

### DTOs (dto/authDTO.go)
- [ ] `LinkAccountRequest`
- [ ] `LinkAccountResponse`
- [ ] `LinkExistingAccountRequest`
- [ ] `LinkExistingAccountResponse`

### Routes (server.go)
- [ ] `authGroup.POST("/link-account", handlers.LinkNewGoogleAccount)`
- [ ] `authGroup.POST("/link-existing-account", handlers.LinkExistingGoogleAccount)`

## 🧪 Testing Strategy

### Unit Tests
- Token verification
- Data merging logic
- Error handling

### Integration Tests
- Complete linking flow (new account)
- Complete linking flow (existing account)
- Data migration verification
- Error scenarios

### Manual Testing
- Real Firebase project
- Real Google OAuth
- Real Firestore
- Error scenarios

## 📖 Reference Materials

### GlibChat Implementation
- **File:** `GlibChat/lib/firebase/firebase_authentication_helper.dart`
- **Key Methods:**
  - `signInGoogle()` - Lines 287-303
  - Error handling - Lines 450-524
  - `_getGoogleOAuthCredential()` - Lines 526-542

### Current Backend
- **Auth Service:** `MoneyManagerBackend/services/authService.go`
- **Auth Middleware:** `MoneyManagerBackend/middleware/auth.go`
- **Firebase Utils:** `MoneyManagerBackend/firebase_utils/firebase_utils.go`

## 🚀 Next Steps

1. **Review Documentation**
   - Read `FIREBASE_AUTH_LINKING_PLAN.md` for detailed guide
   - Review `FIREBASE_AUTH_LINKING_SCENARIOS.md` for flow details

2. **Start Backend Implementation**
   - Create DTOs in `dto/authDTO.go`
   - Add middleware functions in `middleware/auth.go`
   - Implement service methods in `services/authService.go`

3. **Create Handlers**
   - Add handlers in `handlers/authHandler.go`
   - Add routes in `server.go`

4. **Test Backend**
   - Write unit tests
   - Write integration tests
   - Test with Postman/curl

5. **Implement Client**
   - Update Firebase helper
   - Add linking methods
   - Implement error handling
   - Update UI

6. **End-to-End Testing**
   - Test complete flows
   - Test error scenarios
   - Test data migration

## 📞 Questions & Decisions

### Open Questions
1. Should we support account unlinking?
2. Should we allow multiple backup accounts?
3. How should we handle data conflicts during merge?
4. Should we keep or delete the anonymous account after linking?
5. Should we implement Apple linking in the same phase?

### Decisions Made
1. **Phase 1:** Google only (no Apple)
2. **Merge Strategy:** Migrate all data from anonymous to Google account
3. **Error Handling:** Graceful error handling with clear messages
4. **Logging:** Log all linking operations for audit trail

## 📊 Estimated Timeline

- **Backend APIs:** 2-3 days
- **Client Implementation:** 2-3 days
- **Testing & Debugging:** 1-2 days
- **Total:** 5-8 days

## 📞 Support

For questions or clarifications:
1. Review the detailed plan: `FIREBASE_AUTH_LINKING_PLAN.md`
2. Check the scenarios: `FIREBASE_AUTH_LINKING_SCENARIOS.md`
3. Use quick reference: `FIREBASE_AUTH_LINKING_QUICK_REFERENCE.md`

---

**Status:** Planning Complete ✅
**Next Phase:** Backend Implementation
**Last Updated:** 2025-10-20
**Version:** 1.0

