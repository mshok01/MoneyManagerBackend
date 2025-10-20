# CategoryStore - Complete Guide

## Overview

The CategoryStore is a production-ready data access layer for categories with:
- ✅ Per-category locking (only one operation per category at a time)
- ✅ Thread-safe concurrent operations
- ✅ Clean, DRY code using the `withLockedCategory` helper pattern
- ✅ Comprehensive error handling and logging
- ✅ Automatic timestamp management

## Architecture

```
CategoryStore
├── Core Methods
│   ├── SaveCategory()
│   ├── GetCategory()
│   ├── UpdateCategory()
│   ├── DeleteCategory()
│   └── ExistsCategory()
├── Field Update Methods
│   ├── UpdateCategoryName()
│   ├── UpdateCategoryDescription()
│   ├── UpdateCategoryIcon()
│   ├── UpdateCategoryColor()
│   ├── UpdateCategoryIsDefault()
│   ├── UpdateCategoryIsActive()
│   └── UpdateCategoryAccessTo()
└── Helper Methods
    ├── getCategoryLock()
    └── withLockedCategory()
```

## Core Methods

### SaveCategory(category *models.Category) error

Saves a new category to Firestore.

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

Retrieves a category from Firestore.

```go
category, err := store.GetCategory("cat_001")
if err != nil {
    log.Error("Failed to get category:", err)
}
```

### UpdateCategory(category *models.Category) error

Updates an entire category object.

```go
category.Name = "Updated Name"
err := store.UpdateCategory(category)
```

### DeleteCategory(categoryID string) error

Deletes a category from Firestore.

```go
err := store.DeleteCategory("cat_001")
```

### ExistsCategory(categoryID string) bool

Checks if a category exists.

```go
exists := store.ExistsCategory("cat_001")
```

## Field Update Methods

All field update methods use the `withLockedCategory` helper and return the updated category:

### UpdateCategoryName(categoryID, name) (*Category, error)
```go
category, err := store.UpdateCategoryName("cat_001", "New Name")
```

### UpdateCategoryDescription(categoryID, description) (*Category, error)
```go
category, err := store.UpdateCategoryDescription("cat_001", "New description")
```

### UpdateCategoryIcon(categoryID, icon) (*Category, error)
```go
category, err := store.UpdateCategoryIcon("cat_001", "🍔")
```

### UpdateCategoryColor(categoryID, color) (*Category, error)
```go
category, err := store.UpdateCategoryColor("cat_001", "#FF5733")
```

### UpdateCategoryIsDefault(categoryID, isDefault) (*Category, error)
```go
category, err := store.UpdateCategoryIsDefault("cat_001", true)
```

### UpdateCategoryIsActive(categoryID, isActive) (*Category, error)
```go
category, err := store.UpdateCategoryIsActive("cat_001", 1)
```

### UpdateCategoryAccessTo(categoryID, accessTo) (*Category, error)
```go
accessList := []string{"user1", "user2"}
category, err := store.UpdateCategoryAccessTo("cat_001", accessList)
```

## The withLockedCategory Helper

### Purpose

Encapsulates the complete operation lifecycle:
1. Acquire per-category lock
2. Fetch category from Firestore
3. Apply modification function
4. Update UpdatedAt timestamp
5. Save to Firestore
6. Release lock

### Signature

```go
func (cs *CategoryStore) withLockedCategory(
    categoryID string,
    operationName string,
    fn func(*models.Category) error,
) (*models.Category, error)
```

### Usage

```go
// Simple field update
category, err := cs.withLockedCategory(categoryID, "UpdateName", func(cat *models.Category) error {
    cat.Name = "New Name"
    return nil
})

// Multiple fields
category, err := cs.withLockedCategory(categoryID, "UpdateDetails", func(cat *models.Category) error {
    cat.Name = "New Name"
    cat.Color = "#FF5733"
    cat.Icon = "🍔"
    return nil
})

// With validation
category, err := cs.withLockedCategory(categoryID, "UpdateWithValidation", func(cat *models.Category) error {
    if len(name) > 100 {
        return errors.New("name too long")
    }
    cat.Name = name
    return nil
})
```

## Thread Safety

### Per-Category Locking

```
Thread 1: Update Category A    ─────────────────────
Thread 2: Update Category B    ─────────────────────  (runs concurrently)
Thread 3: Update Category C    ─────────────────────  (runs concurrently)

But:

Thread 1: Update Category A    ─────────────────────
Thread 2: Update Category A    ────────────────────  (waits for Thread 1)
Thread 3: Update Category A    ────────────────────  (waits for Thread 2)
```

### Guarantees

✅ **Race Condition Free** - Multiple goroutines can safely call methods  
✅ **Deadlock Free** - Consistent lock ordering  
✅ **Concurrent Operations** - Different categories run in parallel  
✅ **Sequential Operations** - Same category operations are serialized  

## Error Handling

All methods validate inputs and return meaningful errors:

| Error | Cause |
|-------|-------|
| "category ID cannot be empty" | Empty category ID |
| "category name cannot be empty" | Empty name (UpdateCategoryName) |
| "isActive must be 0 or 1" | Invalid isActive value |
| Firestore errors | Database operation failures |

## Logging

All operations are logged:
- **DEBUG**: Operation start and completion
- **INFO**: Successful operations
- **ERROR**: Operation failures with details

Example:
```
DEBUG: Starting operation 'UpdateCategoryName' for category ID: cat_001
INFO: Operation 'UpdateCategoryName' completed successfully for category cat_001
```

## Immutable Fields

These fields **cannot** be updated:
- ❌ ID
- ❌ CategoryType
- ❌ CreatedBy
- ❌ CreatedAt
- ❌ UpdatedAt (automatically updated)

## Usage Patterns

### Singleton Pattern (Recommended)

```go
// In main.go or initialization
var categoryStore = stores.NewCategoryStore()

// Use throughout application
func someHandler(c echo.Context) error {
    category, err := categoryStore.GetCategory("cat_001")
    // ...
}
```

### Per-Request Pattern

```go
func someHandler(c echo.Context) error {
    store := stores.NewCategoryStore()
    category, err := store.GetCategory("cat_001")
    // ...
}
```

## Performance

- **Lock Acquisition**: O(1) - constant time
- **Lock Lookup**: O(1) - hash map lookup
- **Memory**: O(n) where n = unique categories accessed
- **Concurrency**: Excellent - scales with number of categories

## Adding New Methods

To add a new field update method:

```go
func (cs *CategoryStore) UpdateCategoryNewField(categoryID string, newField string) (*models.Category, error) {
    // Add field-specific validation
    if newField == "" {
        return nil, errors.New("newField cannot be empty")
    }

    // Use the helper
    return cs.withLockedCategory(categoryID, "UpdateCategoryNewField", func(category *models.Category) error {
        category.NewField = newField
        return nil
    })
}
```

## Integration with Services

```go
// In services/categoriesService.go
var categoryStore = stores.NewCategoryStore()

func UpdateCategoryName(categoryID, newName string) (*models.Category, error) {
    return categoryStore.UpdateCategoryName(categoryID, newName)
}

func UpdateCategoryColor(categoryID, newColor string) (*models.Category, error) {
    return categoryStore.UpdateCategoryColor(categoryID, newColor)
}
```

## Build Status

✅ **Successful** - All methods compile without errors

## Summary

The CategoryStore provides a complete, production-ready API for category operations with:
- **Clean Code**: DRY principle with withLockedCategory helper
- **Thread Safety**: Per-category locking
- **Consistency**: All operations follow the same pattern
- **Extensibility**: Easy to add new methods
- **Reliability**: Comprehensive error handling and logging
- **Performance**: Excellent scalability with concurrent operations

Ready for production use!

