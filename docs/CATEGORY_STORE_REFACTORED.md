# CategoryStore - Refactored with withLockedCategory Helper

## Overview

The CategoryStore has been refactored to use a generic `withLockedCategory` helper method that eliminates code duplication and provides a clean, consistent pattern for all category operations.

## The withLockedCategory Helper

### Purpose

The `withLockedCategory` method encapsulates the common pattern of:
1. Acquiring a per-category lock
2. Fetching the current category from Firestore
3. Applying a modification function
4. Updating the timestamp
5. Saving the modified category
6. Releasing the lock

### Signature

```go
func (cs *CategoryStore) withLockedCategory(
    categoryID string,
    operationName string,
    fn func(*models.Category) error,
) (*models.Category, error)
```

### Parameters

- **categoryID**: The ID of the category to operate on
- **operationName**: A descriptive name for the operation (used in logging)
- **fn**: A function that modifies the category object

### Returns

- **\*models.Category**: The updated category object
- **error**: Error if any step fails

### How It Works

```
1. Validate inputs (categoryID, operationName, fn)
   ↓
2. Acquire per-category lock
   ↓
3. Fetch category from Firestore
   ↓
4. Apply modification function (fn)
   ↓
5. Update UpdatedAt timestamp
   ↓
6. Save category to Firestore
   ↓
7. Release lock
   ↓
8. Return updated category
```

## Refactored Field Update Methods

All field update methods now use `withLockedCategory`, making them clean and concise:

### UpdateCategoryName

```go
func (cs *CategoryStore) UpdateCategoryName(categoryID string, name string) (*models.Category, error) {
    if name == "" {
        return nil, errors.New("category name cannot be empty")
    }

    return cs.withLockedCategory(categoryID, "UpdateCategoryName", func(category *models.Category) error {
        category.Name = name
        return nil
    })
}
```

### UpdateCategoryDescription

```go
func (cs *CategoryStore) UpdateCategoryDescription(categoryID string, description string) (*models.Category, error) {
    return cs.withLockedCategory(categoryID, "UpdateCategoryDescription", func(category *models.Category) error {
        category.Description = description
        return nil
    })
}
```

### UpdateCategoryIcon

```go
func (cs *CategoryStore) UpdateCategoryIcon(categoryID string, icon string) (*models.Category, error) {
    return cs.withLockedCategory(categoryID, "UpdateCategoryIcon", func(category *models.Category) error {
        category.Icon = icon
        return nil
    })
}
```

### UpdateCategoryColor

```go
func (cs *CategoryStore) UpdateCategoryColor(categoryID string, color string) (*models.Category, error) {
    return cs.withLockedCategory(categoryID, "UpdateCategoryColor", func(category *models.Category) error {
        category.Color = color
        return nil
    })
}
```

### UpdateCategoryIsDefault

```go
func (cs *CategoryStore) UpdateCategoryIsDefault(categoryID string, isDefault bool) (*models.Category, error) {
    return cs.withLockedCategory(categoryID, "UpdateCategoryIsDefault", func(category *models.Category) error {
        category.IsDefault = isDefault
        return nil
    })
}
```

### UpdateCategoryIsActive

```go
func (cs *CategoryStore) UpdateCategoryIsActive(categoryID string, isActive int) (*models.Category, error) {
    if isActive < 0 || isActive > 1 {
        return nil, errors.New("isActive must be 0 or 1")
    }

    return cs.withLockedCategory(categoryID, "UpdateCategoryIsActive", func(category *models.Category) error {
        category.IsActive = isActive
        return nil
    })
}
```

### UpdateCategoryAccessTo

```go
func (cs *CategoryStore) UpdateCategoryAccessTo(categoryID string, accessTo []string) (*models.Category, error) {
    return cs.withLockedCategory(categoryID, "UpdateCategoryAccessTo", func(category *models.Category) error {
        category.AccessTo = accessTo
        return nil
    })
}
```

## Benefits of This Approach

### 1. **DRY Principle** (Don't Repeat Yourself)
- ✅ Eliminates duplicate locking code
- ✅ Eliminates duplicate fetch/save code
- ✅ Single source of truth for the operation pattern

### 2. **Consistency**
- ✅ All operations follow the same pattern
- ✅ Guaranteed timestamp updates
- ✅ Consistent error handling and logging

### 3. **Maintainability**
- ✅ Changes to the operation pattern only need to be made once
- ✅ Easier to add new field update methods
- ✅ Cleaner, more readable code

### 4. **Extensibility**
- ✅ Easy to add new field update methods
- ✅ Easy to add complex operations that modify multiple fields
- ✅ Easy to add validation logic

### 5. **Reduced Code Size**
- ✅ ~70% reduction in field update method code
- ✅ Each method is now 5-10 lines instead of 20-30 lines

## Usage Examples

### Simple Field Update

```go
store := stores.NewCategoryStore()

// Update name
category, err := store.UpdateCategoryName("cat_001", "New Name")
if err != nil {
    log.Error("Failed to update name:", err)
}
```

### Complex Operation (Multiple Fields)

You can easily create complex operations by modifying multiple fields in the function:

```go
// Example: Update multiple fields at once
category, err := cs.withLockedCategory(categoryID, "UpdateCategoryDetails", func(cat *models.Category) error {
    cat.Name = "New Name"
    cat.Color = "#FF5733"
    cat.Icon = "🍔"
    cat.Description = "Updated description"
    return nil
})
```

### Operation with Validation

```go
// Example: Update with custom validation
category, err := cs.withLockedCategory(categoryID, "UpdateCategoryWithValidation", func(cat *models.Category) error {
    if len(name) > 100 {
        return errors.New("name too long")
    }
    cat.Name = name
    return nil
})
```

## Return Value Change

**Before:**
```go
err := store.UpdateCategoryName("cat_001", "New Name")
```

**After:**
```go
category, err := store.UpdateCategoryName("cat_001", "New Name")
```

Now all field update methods return the updated category object, which is useful for:
- Confirming the update was successful
- Getting the updated timestamp
- Chaining operations
- Returning the updated object to the client

## Thread Safety

✅ **Fully Thread-Safe**
- Per-category locking ensures only one operation per category
- Multiple categories can be operated on concurrently
- No race conditions or deadlocks

## Error Handling

The `withLockedCategory` helper validates:
- ✅ Category ID is not empty
- ✅ Operation name is not empty
- ✅ Operation function is not nil

Individual methods validate their specific parameters:
- ✅ Name cannot be empty (UpdateCategoryName)
- ✅ IsActive must be 0 or 1 (UpdateCategoryIsActive)

## Logging

All operations are logged with the operation name:
- **DEBUG**: Operation start
- **INFO**: Operation success
- **ERROR**: Operation failure with details

Example log output:
```
DEBUG: Starting operation 'UpdateCategoryName' for category ID: cat_001
INFO: Operation 'UpdateCategoryName' completed successfully for category cat_001
```

## Adding New Field Update Methods

To add a new field update method, simply:

```go
// UpdateCategoryNewField updates only the newField of a category
func (cs *CategoryStore) UpdateCategoryNewField(categoryID string, newField string) (*models.Category, error) {
    // Add any field-specific validation here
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

That's it! No need to duplicate locking, fetching, or saving logic.

## Comparison: Before vs After

### Before (Duplicated Code)
```go
func (cs *CategoryStore) UpdateCategoryName(categoryID string, name string) error {
    if categoryID == "" {
        return errors.New("category ID cannot be empty")
    }
    if name == "" {
        return errors.New("category name cannot be empty")
    }

    lock := cs.getCategoryLock(categoryID)
    lock.Lock()
    defer lock.Unlock()

    log.Debugf("Updating category name for ID: %s", categoryID)

    err := glibdb.UpdateFieldByID(conf.TABLE_CATEGORIES, categoryID, "name", name)
    if err != nil {
        log.Errorf("Error updating category name %s: %v", categoryID, err)
        return err
    }

    log.Infof("Category %s name updated successfully", categoryID)
    return nil
}
```

### After (Clean and DRY)
```go
func (cs *CategoryStore) UpdateCategoryName(categoryID string, name string) (*models.Category, error) {
    if name == "" {
        return nil, errors.New("category name cannot be empty")
    }

    return cs.withLockedCategory(categoryID, "UpdateCategoryName", func(category *models.Category) error {
        category.Name = name
        return nil
    })
}
```

## Build Status

✅ **Successful** - All methods compile without errors

