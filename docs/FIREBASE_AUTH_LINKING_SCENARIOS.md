# Firebase Auth Linking - Detailed Scenarios

## Scenario 1: New Google Account (First Time Linking)

### Prerequisites
- User is logged in with anonymous account
- User has `userId` claim in Firebase custom token
- User has user record in Firestore
- Google account is NOT linked to any existing user

### Flow Diagram
```
┌─────────────────────────────────────────────────────────────┐
│ 1. User taps "Add Backup Account"                           │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 2. Client: Get Google OAuth Credentials                     │
│    - GoogleSignIn().signIn()                                │
│    - Get accessToken and idToken                            │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 3. Client: Attempt to Link Accounts                         │
│    - FirebaseAuth.instance.currentUser.linkWithCredential() │
│    - Firebase automatically links the accounts              │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 4. SUCCESS: Accounts Linked                                 │
│    - Anonymous account now linked to Google account         │
│    - Both UIDs point to same user                           │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 5. Client: Call Backend                                     │
│    POST /auth/link-account                                  │
│    {                                                        │
│      "anonymousIdToken": "...",                             │
│      "googleIdToken": "...",                                │
│      "googleEmail": "user@gmail.com"                        │
│    }                                                        │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 6. Backend: Verify Tokens                                   │
│    - Verify anonymousIdToken is valid                       │
│    - Verify googleIdToken is valid                          │
│    - Extract userId from both tokens                        │
│    - Verify they match (same user)                          │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 7. Backend: Update User Email                               │
│    - Update user.email in Firestore                         │
│    - Update Firebase user email                             │
│    - firebase_utils.UpdateFirebaseUserEmail()               │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 8. Backend: Generate New JWT Token                          │
│    - Create JWT with updated user info                      │
│    - Include userId claim                                   │
│    - Return to client                                       │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 9. Client: Update Local State                               │
│    - Store new JWT token                                    │
│    - Update user email in local storage                     │
│    - Refresh UI                                             │
│    - Show success message                                   │
└─────────────────────────────────────────────────────────────┘
```

### Backend Implementation
```go
// Handler
func LinkNewGoogleAccount(c echo.Context) error {
    req := new(dto.LinkAccountRequest)
    c.Bind(req)
    
    response, err := services.LinkNewGoogleAccount(req)
    return c.JSON(http.StatusOK, response)
}

// Service
func LinkNewGoogleAccount(req *dto.LinkAccountRequest) (*dto.LinkAccountResponse, error) {
    // 1. Verify both tokens
    anonUserId, err := auth.GetUserIdFromToken(req.AnonymousIdToken)
    googleUserId, err := auth.GetUserIdFromToken(req.GoogleIdToken)
    
    // 2. Verify they match
    if anonUserId != googleUserId {
        return nil, errors.New("user mismatch")
    }
    
    // 3. Update user email
    userStore := stores.NewUserStore()
    user, err := userStore.GetUser(anonUserId)
    user.Email = req.GoogleEmail
    err = userStore.UpdateUser(user)
    
    // 4. Update Firebase user email
    err = firebase_utils.UpdateFirebaseUserEmail(user.FirebaseUID, req.GoogleEmail)
    
    // 5. Generate new JWT
    jwtToken, err := auth.CreateToken(anonUserId, deviceId)
    
    return &dto.LinkAccountResponse{
        User:          user,
        AuthToken:     jwtToken,
        FirebaseToken: "",
    }, nil
}
```

---

## Scenario 2: Existing Google Account (Account Already Has User Data)

### Prerequisites
- User A is logged in with anonymous account
- User B has Google account with existing user data
- User A tries to link with User B's Google account
- Google account is already linked to User B

### Flow Diagram
```
┌─────────────────────────────────────────────────────────────┐
│ 1. User A taps "Add Backup Account"                         │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 2. Client: Get Google OAuth Credentials                     │
│    - GoogleSignIn().signIn()                                │
│    - Get accessToken and idToken                            │
│    - This is User B's Google account                        │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 3. Client: Attempt to Link Accounts                         │
│    - FirebaseAuth.instance.currentUser.linkWithCredential() │
│    - Firebase throws error!                                 │
│    - Error: credential-already-in-use                       │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 4. ERROR: Credential Already in Use                         │
│    - Google account is already linked to another user       │
│    - Cannot link to current anonymous account              │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 5. Client: Handle Error - Get User Data                     │
│    - Get current user (User A) data                         │
│    - Get fresh idToken from User A (force refresh)          │
│    - Store User A's userId                                  │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 6. Client: Sign Out from Anonymous Account                  │
│    - FirebaseAuth.instance.signOut()                        │
│    - User A is now logged out                               │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 7. Client: Sign In with Google Account                      │
│    - FirebaseAuth.instance.signInWithCredential()           │
│    - Now logged in as User B                                │
│    - Get fresh idToken from User B                          │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 8. Client: Call Backend to Merge Data                       │
│    POST /auth/link-existing-account                         │
│    {                                                        │
│      "anonymousIdToken": "...",  // User A's token          │
│      "googleIdToken": "...",     // User B's token          │
│      "anonymousUserId": "user_a",                           │
│      "googleUserId": "user_b"                               │
│    }                                                        │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 9. Backend: Verify Both Tokens                              │
│    - Verify User A's token is valid                         │
│    - Verify User B's token is valid                         │
│    - Extract userIds from both tokens                       │
│    - Verify they match the provided userIds                 │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 10. Backend: Merge User Data (User A → User B)              │
│     - Migrate all accounts from User A to User B            │
│     - Migrate all transactions from User A to User B        │
│     - Migrate all categories from User A to User B          │
│     - Migrate all payment sources from User A to User B     │
│     - Migrate all devices from User A to User B             │
│     - Update all foreign keys                               │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 11. Backend: Update Firebase User Email                     │
│     - Update User B's email to User A's email (if needed)   │
│     - Or keep User B's email                                │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 12. Backend: Generate New JWT Token                         │
│     - Create JWT for User B (now merged with User A)        │
│     - Include userId claim for User B                       │
│     - Return to client                                      │
└─────────────────────────────────────────────────────────────┘
                            ↓
┌─────────────────────────────────────────────────────────────┐
│ 13. Client: Update Local State                              │
│     - Store new JWT token for User B                        │
│     - Update user info to User B                            │
│     - Refresh UI with merged data                           │
│     - Show success message                                  │
└─────────────────────────────────────────────────────────────┘
```

### Backend Implementation
```go
// Handler
func LinkExistingGoogleAccount(c echo.Context) error {
    req := new(dto.LinkExistingAccountRequest)
    c.Bind(req)
    
    response, err := services.LinkExistingGoogleAccount(req)
    return c.JSON(http.StatusOK, response)
}

// Service
func LinkExistingGoogleAccount(req *dto.LinkExistingAccountRequest) (*dto.LinkExistingAccountResponse, error) {
    // 1. Verify both tokens
    anonUserId, err := auth.GetUserIdFromToken(req.AnonymousIdToken)
    googleUserId, err := auth.GetUserIdFromToken(req.GoogleIdToken)
    
    // 2. Verify they match the provided userIds
    if anonUserId != req.AnonymousUserId || googleUserId != req.GoogleUserId {
        return nil, errors.New("user mismatch")
    }
    
    // 3. Merge user data
    err = MergeUserData(req.AnonymousUserId, req.GoogleUserId)
    
    // 4. Get merged user
    userStore := stores.NewUserStore()
    user, err := userStore.GetUser(req.GoogleUserId)
    
    // 5. Generate new JWT for Google user
    jwtToken, err := auth.CreateToken(req.GoogleUserId, deviceId)
    
    return &dto.LinkExistingAccountResponse{
        User:          user,
        AuthToken:     jwtToken,
        FirebaseToken: "",
        MergedData: map[string]interface{}{
            "accountsMigrated":      true,
            "transactionsMigrated":  true,
            "categoriesMigrated":    true,
            "paymentSourcesMigrated": true,
        },
    }, nil
}

// Helper function
func MergeUserData(sourceUserId, targetUserId string) error {
    // Use Firestore transactions for atomic operations
    
    // 1. Migrate accounts
    accountStore := stores.NewAccountStore()
    accounts, err := accountStore.GetAccountsByUserId(sourceUserId)
    for _, account := range accounts {
        account.UserId = targetUserId
        accountStore.UpdateAccount(account)
    }
    
    // 2. Migrate transactions
    transactionStore := stores.NewTransactionStore()
    transactions, err := transactionStore.GetTransactionsByUserId(sourceUserId)
    for _, transaction := range transactions {
        transaction.UserId = targetUserId
        transactionStore.UpdateTransaction(transaction)
    }
    
    // 3. Migrate categories
    categoryStore := stores.NewCategoryStore()
    categories, err := categoryStore.GetCategoriesByUserId(sourceUserId)
    for _, category := range categories {
        category.UserId = targetUserId
        categoryStore.UpdateCategory(category)
    }
    
    // 4. Migrate payment sources
    paymentSourceStore := stores.NewPaymentSourceStore()
    paymentSources, err := paymentSourceStore.GetPaymentSourcesByUserId(sourceUserId)
    for _, ps := range paymentSources {
        ps.UserId = targetUserId
        paymentSourceStore.UpdatePaymentSource(ps)
    }
    
    // 5. Migrate devices
    deviceStore := stores.NewDeviceStore()
    devices, err := deviceStore.GetDevicesByUserId(sourceUserId)
    for _, device := range devices {
        device.UserId = targetUserId
        deviceStore.UpdateDevice(device)
    }
    
    return nil
}
```

---

## Comparison Table

| Aspect | Scenario 1 (New) | Scenario 2 (Existing) |
|--------|------------------|----------------------|
| **Initial State** | Anonymous user, new Google account | Anonymous user, Google account with data |
| **Firebase Link** | Success | Error: credential-already-in-use |
| **Client Action** | Call backend directly | Handle error, sign out, sign in, call backend |
| **Backend Endpoint** | POST /auth/link-account | POST /auth/link-existing-account |
| **Data Migration** | None | Merge all data from anonymous to Google |
| **User Experience** | Simple, one step | Complex, requires re-authentication |
| **Result** | Email updated | All data merged, user switched to Google account |

---

## Error Handling

### Scenario 1 Errors
- Invalid tokens
- Expired tokens
- Firebase linking errors
- Email update failures

### Scenario 2 Errors
- Invalid tokens
- Expired tokens
- Data migration failures
- Foreign key constraint violations
- Firebase user update failures

---

## Security Considerations

1. **Token Verification:** Always verify both tokens on backend
2. **User Ownership:** Ensure user owns both accounts
3. **Data Integrity:** Use transactions for atomic operations
4. **Audit Logging:** Log all linking operations
5. **Rate Limiting:** Consider rate limiting linking attempts
6. **Email Verification:** Consider verifying email ownership

---

## Testing Checklist

### Scenario 1 Tests
- [ ] Create anonymous user
- [ ] Get Google OAuth credentials
- [ ] Call link-account endpoint
- [ ] Verify user email updated
- [ ] Verify JWT token returned
- [ ] Verify Firebase user email updated

### Scenario 2 Tests
- [ ] Create anonymous user (User A)
- [ ] Create Google user (User B) with data
- [ ] Try to link User A with User B's Google account
- [ ] Verify error handling
- [ ] Call link-existing-account endpoint
- [ ] Verify data merged correctly
- [ ] Verify all foreign keys updated
- [ ] Verify JWT token returned for User B
- [ ] Verify User A's data now under User B

---

**Reference:** See `FIREBASE_AUTH_LINKING_PLAN.md` for complete implementation guide

