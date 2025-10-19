# Stores Implementation Guide

## Overview

The `stores` package provides thread-safe data access layer with per-entity locking. Currently implemented:

- **CategoryStore** (`stores/category.go`): Thread-safe category operations with per-category locking

## CategoryStore Implementation

### Key Features

✅ **Per-Category Locking**: Only one operation per category ID at a time  
✅ **Thread-Safe**: Multiple goroutines can safely access different categories  
✅ **No Deadlocks**: Consistent lock ordering prevents deadlocks  
✅ **Concurrent Operations**: Different categories can be operated on simultaneously  
✅ **Comprehensive Logging**: All operations are logged for debugging  

### Architecture

```
CategoryStore
├── globalMutex (sync.RWMutex)
│   └── Protects the categoryLocks map
└── categoryLocks (map[string]*sync.Mutex)
    ├── Category A Lock
    ├── Category B Lock
    └── Category C Lock
```

### Methods

| Method | Purpose | Thread-Safe |
|--------|---------|-------------|
| `SaveCategory()` | Create/save a category | ✅ Yes |
| `GetCategory()` | Retrieve a category | ✅ Yes |
| `UpdateCategory()` | Update a category | ✅ Yes |
| `DeleteCategory()` | Delete a category | ✅ Yes |
| `ExistsCategory()` | Check if category exists | ✅ Yes |

### Usage Example

```go
package main

import (
    "github.com/moneymanager/moneymanager-backend/stores"
    "github.com/moneymanager/moneymanager-backend/models"
)

// Create store instance (typically done once at startup)
var categoryStore = stores.NewCategoryStore()

func main() {
    // Save a category
    category := &models.Category{
        ID:           "cat_001",
        Name:         "Food & Dining",
        CategoryType: 0,
        CreatedBy:    "user123",
        IsActive:     1,
    }
    
    err := categoryStore.SaveCategory(category)
    if err != nil {
        log.Error("Failed to save category:", err)
    }
    
    // Retrieve the category
    retrieved, err := categoryStore.GetCategory("cat_001")
    if err != nil {
        log.Error("Failed to get category:", err)
    }
    
    // Update the category
    retrieved.Name = "Updated Name"
    err = categoryStore.UpdateCategory(retrieved)
    if err != nil {
        log.Error("Failed to update category:", err)
    }
    
    // Check if exists
    exists := categoryStore.ExistsCategory("cat_001")
    
    // Delete the category
    err = categoryStore.DeleteCategory("cat_001")
    if err != nil {
        log.Error("Failed to delete category:", err)
    }
}
```

## Locking Mechanism Explained

### Why Per-Category Locking?

1. **Prevents Race Conditions**: Ensures data consistency for each category
2. **Allows Concurrency**: Different categories can be accessed simultaneously
3. **Prevents Deadlocks**: Consistent lock ordering (global → per-category)
4. **Scalable**: Performance doesn't degrade with more categories

### Lock Acquisition Flow

```
1. Request arrives for Category A
2. Acquire globalMutex (read/write lock)
3. Check if Category A lock exists
4. If not, create new lock for Category A
5. Release globalMutex
6. Acquire Category A lock
7. Perform operation (Save/Get/Update/Delete)
8. Release Category A lock
```

### Concurrent Access Example

```
Time  Thread 1              Thread 2              Thread 3
 1    Lock Category A       -                     -
 2    Save Category A       Lock Category B       -
 3    Save Category A       Save Category B       Lock Category C
 4    Unlock Category A     Save Category B       Get Category C
 5    -                     Unlock Category B     Get Category C
 6    -                     -                     Unlock Category C
```

All three operations happen concurrently without blocking each other!

## Integration with Services

### Current Architecture

```
Handler (HTTP)
    ↓
Service (Business Logic)
    ↓
Store (Data Access with Locking)
    ↓
glibdb (Firestore Client)
```

### Recommended Integration

Update `services/categoriesService.go` to use the store:

```go
package services

import (
    "github.com/moneymanager/moneymanager-backend/stores"
    "github.com/moneymanager/moneymanager-backend/models"
)

var categoryStore = stores.NewCategoryStore()

func CreateCategory(req *dto.CategoryCreateRequest) (*models.Category, error) {
    // ... validation and model creation ...
    
    category := &models.Category{
        // ... populate fields ...
    }
    
    // Use store instead of direct glibdb call
    err := categoryStore.SaveCategory(category)
    if err != nil {
        return nil, err
    }
    
    return category, nil
}
```

## Error Handling

All store methods return errors for:

| Error | Cause |
|-------|-------|
| "category cannot be nil" | Nil category passed to Save/Update |
| "category ID cannot be empty" | Empty ID in category or method parameter |
| Firestore errors | Database operation failures |

## Performance Characteristics

- **Lock Acquisition**: O(1) - constant time
- **Lock Lookup**: O(1) - hash map lookup
- **Memory**: O(n) where n = number of unique categories accessed
- **Concurrency**: Excellent - scales with number of categories

## Best Practices

1. **Create Once**: Initialize store once at application startup
2. **Reuse Instance**: Pass store to services/handlers
3. **Error Handling**: Always check returned errors
4. **Logging**: Store provides comprehensive logging
5. **Timeouts**: Consider adding context timeouts for long operations

## Future Enhancements

- [ ] Add operation timeouts
- [ ] Implement lock cleanup for deleted categories
- [ ] Add metrics for lock contention
- [ ] Support batch operations
- [ ] Add cache layer
- [ ] Implement similar stores for other entities (Account, Transaction, etc.)

