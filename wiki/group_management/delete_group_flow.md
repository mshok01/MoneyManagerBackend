# Delete Group Flow

This document describes the flow for deleting a group in the system, including inputs, outputs, authorization checks, and related cleanup operations.

## Overview

The delete group flow allows users to remove a group from the system. This is implemented as a soft delete, where the group is marked as inactive and its data is cleared rather than being completely removed from the database.

## API Endpoint

- **Path**: `/api/v2/groups/{id}`
- **Method**: DELETE
- **Authentication**: Required (JWT token in Authorization header)
- **Path Parameters**:
  - `id`: The ID of the group to delete

## Authorization

Only group administrators have permission to delete a group. The system verifies that the requesting user is an admin of the group before proceeding with deletion.

## Flow Sequence

1. User sends DELETE request to `/api/v2/groups/{id}`
2. System extracts the user's person ID from the JWT token
3. System validates that the group ID is provided
4. System retrieves the group from the database
5. System checks if the requesting user is an admin of the group
6. If authorized, system performs soft delete of the group
7. System cleans up related resources (e.g., OnTheFlai instances)
8. System returns appropriate response based on the operation result

## Implementation Details

### Handler Layer (`handlers/groupsHandler.go`)

The handler receives the HTTP request, extracts parameters, and calls the service layer:

```go
func DeleteGroup(c echo.Context) error {
    personId := string(c.Get("personId").(string))
    id := c.Param("id")
    
    // Validate input
    if id == "" {
        return c.JSON(http.StatusBadRequest, map[string]string{
            "error": "Group id is required",
        })
    }
    
    // Call service layer
    deletedGroup, err, errorCode := services.DeleteGroup(id, personId)
    
    // Return appropriate response based on error code
    switch errorCode {
    case services.DELETE_GROUP_ERROR_NONE:
        return c.JSON(http.StatusOK, map[string]interface{}{
            "group":   deletedGroup,
            "success": true,
        })
    case services.DELETE_GROUP_ERROR_GROUP_NOT_FOUND:
        return c.JSON(http.StatusNotFound, map[string]interface{}{...})
    case services.DELETE_GROUP_ERROR_PERMISSION_DENIED:
        return c.JSON(http.StatusForbidden, map[string]interface{}{...})
    default:
        return c.JSON(http.StatusInternalServerError, map[string]interface{}{...})
    }
}
```

### Service Layer (`services/groupsService.go`)

The service layer contains the business logic for deleting a group:

```go
func DeleteGroup(id string, requestingPersonId string) (*models.Group, error, int) {
    // Get group
    g, err := repositories.GetGroup(id)
    if err != nil {
        return nil, err, DELETE_GROUP_ERROR_GROUP_NOT_FOUND
    }

    // Check authorization
    hasPermission, err := IsProfileValidAdmin(requestingPersonId, id)
    if err != nil || !hasPermission {
        return nil, errors.New("permission denied"), DELETE_GROUP_ERROR_PERMISSION_DENIED
    }

    // Delete group
    updatedGroup, err := stores.DeleteGroup(id)
    if err != nil {
        return nil, err, DELETE_GROUP_ERROR_FAILED_TO_DELETE
    }
    
    // Clean up related resources
    go func() {
        if err := DeleteOnTheFlai(id); err != nil {
            log.Errorf("Failed to delete OnTheFlai for group %s: %v", id, err)
        }
    }()
    
    return updatedGroup, nil, DELETE_GROUP_ERROR_NONE
}
```

### Store Layer (`stores/group.go`)

The store layer performs the actual database operations:

```go
func DeleteGroup(groupId string) (*models.Group, error) {
    return withLockedGroup(groupId, "DeleteGroup", func(group *models.Group) error {
        // Soft delete by marking as inactive and clearing data
        group.Status = conf.STATUS_INACTIVE
        group.Members = []string{}
        group.Admins = []string{}
        group.Languages = make(map[string]models.ProfileLanguageData)
        group.VoiceOptions = make(map[string]models.VoiceOptionData)
        group.V2VLanguages = make(map[string]models.ProfileLanguageData)
        group.MembersJoinedAt = []models.MemberJoinedAt{}
        group.MemberReadStatuses = []models.MemberReadStatus{}
        group.MarkAsReadSeqNums = make(map[string]int)
        return nil
    })
}
```

## Error Codes

```
DELETE_GROUP_ERROR_NONE              = 0
DELETE_GROUP_ERROR_NOT_SUPPORTED     = 1
DELETE_GROUP_ERROR_GROUP_NOT_FOUND   = 2
DELETE_GROUP_ERROR_FAILED_TO_DELETE  = 3
DELETE_GROUP_ERROR_PERMISSION_DENIED = 4

```

| Error Code | Description | HTTP Status |
|------------|-------------|-------------|
| DELETE_GROUP_ERROR_NONE | Success | 200 OK |
| DELETE_GROUP_ERROR_GROUP_NOT_FOUND | Group not found | 404 Not Found |
| DELETE_GROUP_ERROR_PERMISSION_DENIED | User not authorized | 403 Forbidden |
| DELETE_GROUP_ERROR_FAILED_TO_DELETE | Database operation failed | 500 Internal Server Error |
| DELETE_GROUP_ERROR_NOT_SUPPORTED | Not supported | 500 Internal Server Error |

## Response Format

### Success Response

```json
{
  "group": {
    "id": "group123",
    "name": "Example Group",
    "status": "inactive",
    "members": [],
    "admins": [],
    ...
  },
  "success": true
}
```

### Error Response

```json
{
  "error": "Error message",
  "code": 1001,
  "success": false
}
```

## Related Cleanup Operations

When a group is deleted, the following related resources are also cleaned up:

1. OnTheFlai instances associated with the group
2. Any pending dispatches for the group

## Sequence Diagram

```
sequenceDiagram
    participant Client
    participant Handler
    participant Service
    participant Store
    participant Redis
    participant Firestore
    
    Client->>Handler: DELETE /api/v2/groups/{id}
    Handler->>Service: DeleteGroup(id, personId)
    Service->>Store: GetGroup(id)
    Store->>Redis: Get group
    alt Group not in Redis
        Store->>Firestore: Get group
    end
    Store-->>Service: Return group
    
    Service->>Service: Check if user is admin
    alt User is not admin
        Service-->>Handler: Return permission denied
        Handler-->>Client: 403 Forbidden
    else User is admin
        Service->>Store: DeleteGroup(id)
        Store->>Redis: Mark group inactive, clear data
        Store-->>Service: Return updated group
        
        Service->>Service: DeleteOnTheFlai(id)
        Service-->>Handler: Return success
        Handler-->>Client: 200 OK with group data
    end
```
```

## Considerations and Limitations

1. This is a soft delete implementation - groups are marked as inactive rather than being completely removed from the database.
2. Only group administrators can delete groups.
3. Related resources like OnTheFlai instances are cleaned up asynchronously.
4. The deletion process is transactional and uses Redis locking to prevent race conditions.