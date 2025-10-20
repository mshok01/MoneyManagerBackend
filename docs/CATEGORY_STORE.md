# Category Store Documentation

## Overview

The `CategoryStore` in `stores/category.go` handles all storage and retrieval operations for categories with **per-category locking** to ensure thread-safe operations. Only one operation can happen for a particular category ID at a time.

## Architecture

### Locking Mechanism

The store uses a two-level locking strategy:

1. **Global Mutex** (`globalMutex`): Protects the map of category locks
2. **Per-Category Mutex** (`categoryLocks`): Individual locks for each category ID

This ensures:
- ✅ Thread-safe access to the lock map
- ✅ Only one operation per category ID at a time
- ✅ Multiple categories can be operated on concurrently
- ✅ No deadlocks or race conditions

### Lock Flow

```
Request for Category A
    ↓
Acquire Global Lock (read/write to lock map)
    ↓
Get/Create Category A's Lock
    ↓
Release Global Lock
    ↓
Acquire Category A's Lock
    ↓
Perform Operation (Save/Get/Update/Delete)
    ↓
Release Category A's Lock
```

## API Methods

### SaveCategory(category *models.Category) error

Saves a new category to Firestore with locking.

**Parameters:**
- `category`: The category object to save

**Returns:**
- `error`: Error if save fails, nil on success

**Example:**
```go
store := stores.NewCategoryStore()
category := &models.Category{
    ID:           "cat_001",
    Name:         "Food & Dining",
    CategoryType: 0,
    CreatedBy:    "user123",
    IsActive:     1,
}
err := store.SaveCategory(category)
```

### GetCategory(categoryID string) (*models.Category, error)

Retrieves a category from Firestore with locking.

**Parameters:**
- `categoryID`: The ID of the category to retrieve

**Returns:**
- `*models.Category`: The retrieved category
- `error`: Error if retrieval fails

**Example:**
```go
store := stores.NewCategoryStore()
category, err := store.GetCategory("cat_001")
if err != nil {
    log.Error("Failed to get category:", err)
}
```

### UpdateCategory(category *models.Category) error

Updates an existing category in Firestore with locking.

**Parameters:**
- `category`: The category object with updated values

**Returns:**
- `error`: Error if update fails, nil on success

**Example:**
```go
store := stores.NewCategoryStore()
category.Name = "Updated Name"
err := store.UpdateCategory(category)
```

### DeleteCategory(categoryID string) error

Deletes a category from Firestore with locking.

**Parameters:**
- `categoryID`: The ID of the category to delete

**Returns:**
- `error`: Error if deletion fails, nil on success

**Example:**
```go
store := stores.NewCategoryStore()
err := store.DeleteCategory("cat_001")
```

### ExistsCategory(categoryID string) bool

Checks if a category exists in Firestore with locking.

**Parameters:**
- `categoryID`: The ID of the category to check

**Returns:**
- `bool`: True if category exists, false otherwise

**Example:**
```go
store := stores.NewCategoryStore()
exists := store.ExistsCategory("cat_001")
```

## Usage Pattern

### Singleton Pattern (Recommended)

Create a global instance of CategoryStore in your application:

```go
// In main.go or initialization file
var categoryStore *stores.CategoryStore

func init() {
    categoryStore = stores.NewCategoryStore()
}

// Use throughout the application
func someHandler(c echo.Context) error {
    category, err := categoryStore.GetCategory("cat_001")
    // ...
}
```

### Per-Request Pattern

Create a new instance for each request (less efficient):

```go
func someHandler(c echo.Context) error {
    store := stores.NewCategoryStore()
    category, err := store.GetCategory("cat_001")
    // ...
}
```

## Thread Safety Guarantees

✅ **Race Condition Free**: Multiple goroutines can safely call store methods  
✅ **Deadlock Free**: Locks are acquired in a consistent order  
✅ **Concurrent Operations**: Different categories can be operated on simultaneously  
✅ **Sequential Operations**: Same category operations are serialized  

## Error Handling

All methods return errors for:
- Nil category objects
- Empty category IDs
- Firestore operation failures

**Example:**
```go
err := store.SaveCategory(nil)
// Returns: "category cannot be nil"

err := store.GetCategory("")
// Returns: "category ID cannot be empty"
```

## Logging

All operations are logged at appropriate levels:
- **DEBUG**: Operation start and completion
- **INFO**: Successful operations
- **ERROR**: Operation failures with details

## Performance Considerations

- **Lock Contention**: Minimal - only affects operations on the same category
- **Memory**: Locks are created on-demand and never removed (acceptable for typical use)
- **Scalability**: Excellent - supports concurrent operations on different categories

## Future Enhancements

- Add lock timeout to prevent indefinite waits
- Implement lock cleanup for deleted categories
- Add metrics/monitoring for lock contention
- Support batch operations with multi-category locking

