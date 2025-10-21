# Firebase Auth Linking - Implementation Summary

## Planning Complete ✅

A comprehensive plan has been created for implementing Firebase authentication linking in MManager, allowing anonymous users to add Google backup accounts.

## Key Documents Created

1. **FIREBASE_AUTH_LINKING_PLAN.md** - Complete implementation guide with:
   - Use case scenarios
   - Backend API specifications
   - Data merge strategy
   - Security considerations
   - Testing plan

## Two Main Scenarios

### Scenario 1: New Google Account (First Time)
- User links Google account for the first time
- Firebase automatically links the accounts
- Backend updates user email and generates new JWT token
- **Endpoint:** `POST /auth/link-account`

### Scenario 2: Existing Google Account (Already Has User Data)
- User tries to link with Google account that already has user data
- Firebase throws `credential-already-in-use` error
- Client handles error by:
  1. Getting fresh tokens from both accounts
  2. Signing out from anonymous account
  3. Signing in with Google account
  4. Calling backend to merge data
- **Endpoint:** `POST /auth/link-existing-account`

## Backend Implementation Checklist

### Phase 2: Backend APIs
- [ ] Create DTOs for linking requests/responses
- [ ] Add middleware functions for token extraction
- [ ] Implement `LinkNewGoogleAccount` service method
- [ ] Implement `LinkExistingGoogleAccount` service method
- [ ] Implement `MergeUserData` service method
- [ ] Create handlers for both endpoints
- [ ] Add routes to server
- [ ] Write unit tests
- [ ] Write integration tests

### Phase 3: Client-Side Implementation
- [ ] Update Firebase Authentication Helper
- [ ] Add `linkNewGoogleAccount` method
- [ ] Add `linkExistingGoogleAccount` method
- [ ] Add error handling for linking errors
- [ ] Update Backup Account screen UI
- [ ] Implement token refresh logic
- [ ] Add user feedback/notifications

### Phase 4: Testing & Documentation
- [ ] Test new account linking flow
- [ ] Test existing account linking flow
- [ ] Test data migration
- [ ] Test error scenarios
- [ ] Update API documentation
- [ ] Create testing guide

## Data Migration Strategy

When merging anonymous account to Google account, the following data is migrated:
- User record (email updated)
- All accounts
- All transactions
- All categories
- All payment sources
- All devices

## API Endpoints

### 1. Link New Google Account
```
POST /auth/link-account
Content-Type: application/json

{
  "anonymousIdToken": "...",
  "googleIdToken": "...",
  "googleEmail": "user@gmail.com"
}

Response:
{
  "user": { ... },
  "authToken": "...",
  "firebaseToken": "..."
}
```

### 2. Link Existing Google Account
```
POST /auth/link-existing-account
Content-Type: application/json

{
  "anonymousIdToken": "...",
  "googleIdToken": "...",
  "anonymousUserId": "...",
  "googleUserId": "..."
}

Response:
{
  "user": { ... },
  "authToken": "...",
  "firebaseToken": "...",
  "mergedData": { ... }
}
```

## Key Implementation Details

### Token Verification
- Both tokens must be valid and not expired
- Extract userId from custom claims
- Extract Firebase UID from token
- Verify token ownership

### Data Consistency
- Use Firestore transactions for data migration
- Ensure no data loss
- Validate all foreign key updates
- Log all operations

### Error Handling
- Handle Firebase linking errors gracefully
- Provide clear error messages to client
- Log errors for debugging
- Rollback on failure

## Security Considerations

1. **Token Validation:** Always verify both tokens on backend
2. **User Verification:** Ensure user owns both accounts
3. **Data Integrity:** Use transactions for atomic operations
4. **Audit Logging:** Log all linking operations
5. **Rate Limiting:** Consider rate limiting linking attempts

## References

- **GlibChat Implementation:** `GlibChat/lib/firebase/firebase_authentication_helper.dart`
  - Lines 287-303: `signInGoogle` method
  - Lines 450-524: Error handling for credential conflicts
  - Lines 526-542: `_getGoogleOAuthCredential` method

- **Current Backend:**
  - `MoneyManagerBackend/services/authService.go` - Anonymous auth flow
  - `MoneyManagerBackend/middleware/auth.go` - Token verification
  - `MoneyManagerBackend/firebase_utils/firebase_utils.go` - Firebase utilities

## Next Steps

1. **Review Plan:** Review the detailed plan in `FIREBASE_AUTH_LINKING_PLAN.md`
2. **Start Backend:** Begin Phase 2 implementation with DTOs and middleware
3. **Test APIs:** Create test scripts for both endpoints
4. **Implement Client:** Update Flutter app with linking logic
5. **End-to-End Testing:** Test complete flows with real Firebase

## Questions to Consider

1. Should we support account unlinking?
2. Should we allow multiple backup accounts?
3. How should we handle data conflicts during merge?
4. Should we keep or delete the anonymous account after linking?
5. Should we implement Apple linking in the same phase?

## Estimated Timeline

- **Backend APIs:** 2-3 days
- **Client Implementation:** 2-3 days
- **Testing & Debugging:** 1-2 days
- **Total:** 5-8 days

---

**Status:** Planning Complete ✅
**Next Phase:** Backend Implementation
**Last Updated:** 2025-10-20

