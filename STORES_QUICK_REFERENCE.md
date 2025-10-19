# Stores Quick Reference Guide

## Store Initialization

```go
// Create store instances
userStore := stores.NewUserStore()
accountStore := stores.NewAccountStore()
deviceStore := stores.NewDeviceStore()
paymentSourceStore := stores.NewPaymentSourceStore()
transactionStore := stores.NewTransactionStore()
categoryStore := stores.NewCategoryStore()
```

## Core Methods (Available on All Stores)

### Save
```go
err := userStore.SaveUser(user)
err := accountStore.SaveAccount(account)
err := deviceStore.SaveDevice(device)
err := paymentSourceStore.SavePaymentSource(paymentSource)
err := transactionStore.SaveTransaction(transaction)
```

### Get
```go
user, err := userStore.GetUser("user_001")
account, err := accountStore.GetAccount("acc_001")
device, err := deviceStore.GetDevice("dev_001")
paymentSource, err := paymentSourceStore.GetPaymentSource("ps_001")
transaction, err := transactionStore.GetTransaction("txn_001")
```

### Update
```go
err := userStore.UpdateUser(user)
err := accountStore.UpdateAccount(account)
err := deviceStore.UpdateDevice(device)
err := paymentSourceStore.UpdatePaymentSource(paymentSource)
err := transactionStore.UpdateTransaction(transaction)
```

### Delete
```go
err := userStore.DeleteUser("user_001")
err := accountStore.DeleteAccount("acc_001")
err := deviceStore.DeleteDevice("dev_001")
err := paymentSourceStore.DeletePaymentSource("ps_001")
err := transactionStore.DeleteTransaction("txn_001")
```

### Exists
```go
exists := userStore.ExistsUser("user_001")
exists := accountStore.ExistsAccount("acc_001")
exists := deviceStore.ExistsDevice("dev_001")
exists := paymentSourceStore.ExistsPaymentSource("ps_001")
exists := transactionStore.ExistsTransaction("txn_001")
```

## Field Update Methods

### UserStore
```go
user, err := userStore.UpdateUserName("user_001", "New Name")
user, err := userStore.UpdateUserEmail("user_001", "new@email.com")
user, err := userStore.UpdateUserProfilePic("user_001", "pic_url")
user, err := userStore.UpdateUserCurrency("user_001", "USD", "US Dollar")
user, err := userStore.UpdateUserIsActive("user_001", 1)
```

### AccountStore
```go
account, err := accountStore.UpdateAccountName("acc_001", "New Name")
account, err := accountStore.UpdateAccountDescription("acc_001", "Description")
account, err := accountStore.UpdateAccountPic("acc_001", "pic_url")
account, err := accountStore.UpdateAccountIsActive("acc_001", 1)
account, err := accountStore.UpdateAccountMembers("acc_001", []string{"user1", "user2"})
account, err := accountStore.UpdateAccountAdmins("acc_001", []string{"user1"})
account, err := accountStore.UpdateAccountBaseCurrency("acc_001", "USD", "US Dollar")
```

### DeviceStore
```go
device, err := deviceStore.UpdateDeviceFCMToken("dev_001", "fcm_token")
device, err := deviceStore.UpdateDeviceLastOpenedAt("dev_001", time.Now().UnixMilli())
device, err := deviceStore.UpdateDeviceAppVersion("dev_001", "1.0.0", 100)
```

### PaymentSourceStore
```go
ps, err := paymentSourceStore.UpdatePaymentSourceName("ps_001", "New Name")
ps, err := paymentSourceStore.UpdatePaymentSourceDescription("ps_001", "Description")
ps, err := paymentSourceStore.UpdatePaymentSourceIcon("ps_001", "icon_url")
ps, err := paymentSourceStore.UpdatePaymentSourceColor("ps_001", "#FF0000")
ps, err := paymentSourceStore.UpdatePaymentSourceIsActive("ps_001", 1)
ps, err := paymentSourceStore.UpdatePaymentSourceIsDefault("ps_001", true)
ps, err := paymentSourceStore.UpdatePaymentSourceAccessTo("ps_001", []string{"user1", "user2"})
```

### TransactionStore
```go
txn, err := transactionStore.UpdateTransactionAmount("txn_001", 150.50)
txn, err := transactionStore.UpdateTransactionDescription("txn_001", "Description")
txn, err := transactionStore.UpdateTransactionIsActive("txn_001", 1)
txn, err := transactionStore.UpdateTransactionCategoryID("txn_001", "cat_001")
txn, err := transactionStore.UpdateTransactionPaymentSourceID("txn_001", "ps_001")
txn, err := transactionStore.UpdateTransactionTransactionDate("txn_001", time.Now().UnixMilli())
```

### CategoryStore
```go
cat, err := categoryStore.UpdateCategoryName("cat_001", "New Name")
cat, err := categoryStore.UpdateCategoryDescription("cat_001", "Description")
cat, err := categoryStore.UpdateCategoryIcon("cat_001", "icon_url")
cat, err := categoryStore.UpdateCategoryColor("cat_001", "#FF0000")
cat, err := categoryStore.UpdateCategoryIsDefault("cat_001", true)
cat, err := categoryStore.UpdateCategoryIsActive("cat_001", 1)
cat, err := categoryStore.UpdateCategoryAccessTo("cat_001", []string{"user1", "user2"})
```

## Error Handling

```go
// All methods return error as second return value
user, err := userStore.GetUser("user_001")
if err != nil {
    log.Errorf("Failed to get user: %v", err)
    return err
}

// Field update methods also return the updated entity
updatedUser, err := userStore.UpdateUserName("user_001", "New Name")
if err != nil {
    log.Errorf("Failed to update user name: %v", err)
    return err
}
```

## Thread Safety

✅ **Safe for concurrent use**
- Multiple goroutines can access different entities simultaneously
- Same entity operations are serialized (one at a time)
- No race conditions or deadlocks

```go
// These run concurrently (safe)
go userStore.UpdateUserName("user_001", "Name1")
go userStore.UpdateUserName("user_002", "Name2")
go userStore.UpdateUserName("user_003", "Name3")

// These are serialized (safe)
go userStore.UpdateUserName("user_001", "Name1")
go userStore.UpdateUserName("user_001", "Name2")
go userStore.UpdateUserName("user_001", "Name3")
```

## Common Patterns

### Update Multiple Fields
```go
// Option 1: Use field update methods
user, _ := userStore.UpdateUserName("user_001", "New Name")
user, _ = userStore.UpdateUserEmail(user.ID, "new@email.com")

// Option 2: Get, modify, and save
user, _ := userStore.GetUser("user_001")
user.Name = "New Name"
user.Email = "new@email.com"
userStore.UpdateUser(user)
```

### Check and Update
```go
if userStore.ExistsUser("user_001") {
    user, err := userStore.UpdateUserName("user_001", "New Name")
    if err != nil {
        log.Errorf("Failed to update: %v", err)
    }
}
```

### Batch Operations
```go
users := []*models.User{user1, user2, user3}
for _, user := range users {
    err := userStore.SaveUser(user)
    if err != nil {
        log.Errorf("Failed to save user %s: %v", user.ID, err)
    }
}
```

## Performance Tips

1. **Use field update methods** when updating single fields (more efficient)
2. **Batch operations** when possible to reduce lock contention
3. **Check existence** before operations to avoid unnecessary errors
4. **Handle errors** properly to avoid silent failures

## Logging

All operations are logged:
- **DEBUG**: Operation start/completion
- **INFO**: Successful operations
- **ERROR**: Operation failures

Check logs for troubleshooting:
```
DEBUG: Starting operation 'UpdateUserName' for user ID: user_001
INFO: Operation 'UpdateUserName' completed successfully for user user_001
ERROR: Error saving user user_001 after operation 'UpdateUserName': connection timeout
```

## Summary

| Store | Core Methods | Field Updates | Total |
|-------|--------------|---------------|-------|
| User | 5 | 6 | 11 |
| Account | 5 | 8 | 13 |
| Device | 5 | 3 | 8 |
| PaymentSource | 5 | 8 | 13 |
| Transaction | 5 | 6 | 11 |
| Category | 5 | 7 | 12 |
| **Total** | **30** | **38** | **68** |

All stores are production-ready and fully thread-safe! ✅

