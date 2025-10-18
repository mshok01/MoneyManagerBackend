# TransferAccountDetails Transaction Implementation

## Overview

The `TransferAccountDetails` function has been enhanced to follow transaction protocol using Firestore transactions. This ensures atomicity - if any operation fails during the account transfer process, all changes are automatically rolled back.

## Problem Statement

Previously, the `TransferAccountDetails` function performed multiple database operations sequentially:
1. Update multiple profiles' `PersonId`
2. Update device's `PersonId`

If any operation failed (e.g., device update), the previous operations (profile updates) would remain committed, leaving the system in an inconsistent state.

## Solution

### Transaction Implementation

The function now uses Firestore's `RunTransaction` method to ensure all operations are atomic:

```go
err := glibdb.Client.RunTransaction(ctx, func(ctx context.Context, tx *firestore.Transaction) error {
    // Update all profiles within the transaction
    for i := 0; i < len(profiles); i++ {
        profiles[i].PersonId = person.Id
        profiles[i].UpdatedAt = utils.CurrentMilliseconds()
        profiles[i].Version += 1

        profileRef := glibdb.Client.Collection(glibdb.GetCollectionName(conf.TABLE_PROFILES)).Doc(profiles[i].Id)
        err := tx.Set(profileRef, profiles[i])
        if err != nil {
            return err // This will cause the entire transaction to rollback
        }
    }

    // Update device within the transaction
    device.PersonId = person.Id
    device.UpdatedAt = utils.CurrentMilliseconds()

    deviceRef := glibdb.Client.Collection(glibdb.GetCollectionName(conf.TABLE_DEVICES)).Doc(device.Id)
    err := tx.Set(deviceRef, device)
    if err != nil {
        return err // This will cause the entire transaction to rollback
    }

    return nil
})
```

### Key Benefits

1. **Atomicity**: Either all operations succeed, or none do
2. **Consistency**: The system remains in a consistent state even if failures occur
3. **Isolation**: Concurrent operations don't interfere with each other
4. **Durability**: Once committed, changes are permanent

### Architecture

The implementation is split into helper functions for better maintainability:

1. **`transferAccountDetailsWithTransaction`**: Handles the core transaction logic
2. **`updateCacheAfterTransfer`**: Updates Redis cache after successful transaction
3. **`TransferAccountDetails`**: Main function that orchestrates the process

### Error Handling

The function maintains the same error codes as before:
- `TRANSFER_DETAILS_ERROR_NONE`: Success
- `TRANSFER_DETAILS_ERROR_FIREUUID_NOTFOUND`: Firebase UUID not found
- `TRANSFER_DETAILS_ERROR_ANONYMOUSE_PERSON_NOTFOUND`: Anonymous person not found
- `TRANSFER_DETAILS_ERROR_DEVICE_NOTFOUND`: Device not found or transaction failed

### Cache Management

After a successful transaction:
1. Redis cache is updated asynchronously in a goroutine
2. Profile and device data are cached with appropriate TTL
3. Person device cache is cleared to force refresh

### Testing

Comprehensive tests have been added to verify:
1. **Successful transfers**: All data is correctly updated
2. **Transaction rollback**: Failed operations don't leave partial updates
3. **Data persistence**: Changes are properly saved to Firestore

## Usage Example

```go
person, device, profiles, errorCode, err := services.TransferAccountDetails(
    fireUUID,
    anonymousPersonId,
    deviceId,
)

if err != nil {
    // Handle error - no partial updates will have occurred
    log.Errorf("Transfer failed: %v", err)
    return
}

if errorCode != services.TRANSFER_DETAILS_ERROR_NONE {
    // Handle specific error cases
    switch errorCode {
    case services.TRANSFER_DETAILS_ERROR_FIREUUID_NOTFOUND:
        // Handle Firebase UUID not found
    case services.TRANSFER_DETAILS_ERROR_DEVICE_NOTFOUND:
        // Handle device not found or transaction failure
    // ... other cases
    }
    return
}

// Success - all operations completed atomically
log.Infof("Transfer completed successfully")
```

## Performance Considerations

1. **Transaction Limits**: Firestore transactions have a 10MB limit and 500 document limit
2. **Retry Logic**: Firestore automatically retries transactions on conflicts
3. **Async Cache Updates**: Redis updates happen asynchronously to avoid blocking the response

## Future Enhancements

1. **Batch Operations**: For large numbers of profiles, consider batching
2. **Monitoring**: Add metrics for transaction success/failure rates
3. **Rollback Notifications**: Consider notifying clients of rollback events

## Related Files

- `glibchat-backend/services/personsService.go`: Main implementation
- `glibchat-backend/tests/transferAccountDetails_test.go`: Test suite
- `glibchat-backend/glibdb/glibdb.go`: Database transaction utilities
