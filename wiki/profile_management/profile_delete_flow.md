# Profile Delete Flow Documentation

## Overview
This document outlines the comprehensive profile deletion process, including security considerations, data consistency measures, error handling, and compliance requirements.

## Current Implementation

### API Endpoint
- **Endpoint**: `DELETE /profiles/{id}`
- **Handler**: `profilesHandler.DeleteProfile`
- **Service**: `profilesService.DeleteProfile`
- **Store**: `stores.DeleteProfile`

### High-Level Flow
1. Client calls profile delete API with profile ID
2. Backend validates request and retrieves profile
3. Backend performs comprehensive cleanup operations
4. Backend responds with deletion status

## Detailed Backend Process

### 1. Profile Validation & Retrieval
- Check if profile belongs to person

### 2. Data Cleanup Operations

#### 2.1 Profile Data Cleanup
- **Status Update**: Mark profile status as INACTIVE
- **Personal Data Removal**:
  - Remove personId from profile
  - Clear name (rename to "Deleted User" for message history)
  - Clear profile picture URL and remove from storage
  - Clear public profileId and release friendly ID
  - Clear blurHash
  - Reset location access groupIds
  - Clear push notification rules
- **Storage Updates**: Update both Redis and Firestore

#### 2.2 Group Management
- **Exit All Groups**: Remove profile from all group memberships
- **Admin Rights**: Remove admin privileges from all groups
- **Group Messages**: Create system messages for user exit events
- **Voice Options**: Remove voice settings from groups

#### 2.3 Associated Data Cleanup
- **Pins**: Delete all pins created by the profile (non-critical, async operation)
- **Messages**: Preserve message history
- **Redis Cache**: Remove profile from person's profile list
- **Friendly ID**: Release public profile ID for reuse


#### Critical Operations (Must Succeed)
1. **Group Exits**: Essential for data consistency and user experience
2. **Friendly ID Release**: Prevents ID conflicts and enables reuse
3. **Database Profile Deletion**: Core operation that must complete

#### Non-Critical Operations (Can Fail Without Blocking)
1. **Pin Deletion**: User-generated content that doesn't affect core functionality
2. **Media Storage Cleanup**: Can be retried later via cleanup jobs
3. **Cache Invalidation**: System can handle stale cache entries

#### Implementation Strategy
- **Critical operations**: Use transactions with rollback capability
- **Non-critical operations**: Execute asynchronously with retry mechanisms
- **Separation of concerns**: Don't let non-critical failures block critical operations

### Error Codes
- `PROFILE_DELETE_ERROR_NONE = 0`: Complete success
- `PROFILE_DELETE_ERROR_FAILED_TO_GET_PROFILE = 1`: Profile not found
- `PROFILE_DELETE_ERROR_PERSON_NOT_FOUND = 2`: Associated person not found
- `PROFILE_DELETE_ERROR_FAILED_TO_DELETE_PROFILE = 3`: Database deletion failed
- `PROFILE_DELETE_ERROR_PARTIAL_GROUP_EXIT = 4`: Profile deleted but some group exits failed
