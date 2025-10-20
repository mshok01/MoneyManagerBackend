# Category Field Update Methods

## Overview

The `CategoryStore` now provides individual methods to update specific category fields without modifying the entire category object. This allows for granular updates with proper locking and validation.

## Available Methods

### UpdateCategoryName(categoryID string, name string) error

Updates only the name field of a category.

**Parameters:**
- `categoryID`: The ID of the category to update
- `name`: The new name (cannot be empty)

**Returns:**
- `error`: Error if update fails, nil on success

**Example:**
```go
store := stores.NewCategoryStore()
err := store.UpdateCategoryName("cat_001", "New Category Name")
if err != nil {
    log.Error("Failed to update category name:", err)
}
```

**Validation:**
- ✅ Category ID cannot be empty
- ✅ Name cannot be empty

---

### UpdateCategoryDescription(categoryID string, description string) error

Updates only the description field of a category.

**Parameters:**
- `categoryID`: The ID of the category to update
- `description`: The new description (can be empty)

**Returns:**
- `error`: Error if update fails, nil on success

**Example:**
```go
store := stores.NewCategoryStore()
err := store.UpdateCategoryDescription("cat_001", "Updated description")
if err != nil {
    log.Error("Failed to update category description:", err)
}
```

**Validation:**
- ✅ Category ID cannot be empty

---

### UpdateCategoryIcon(categoryID string, icon string) error

Updates only the icon field of a category.

**Parameters:**
- `categoryID`: The ID of the category to update
- `icon`: The new icon (can be empty)

**Returns:**
- `error`: Error if update fails, nil on success

**Example:**
```go
store := stores.NewCategoryStore()
err := store.UpdateCategoryIcon("cat_001", "🍔")
if err != nil {
    log.Error("Failed to update category icon:", err)
}
```

**Validation:**
- ✅ Category ID cannot be empty

---

### UpdateCategoryColor(categoryID string, color string) error

Updates only the color field of a category.

**Parameters:**
- `categoryID`: The ID of the category to update
- `color`: The new color (can be empty)

**Returns:**
- `error`: Error if update fails, nil on success

**Example:**
```go
store := stores.NewCategoryStore()
err := store.UpdateCategoryColor("cat_001", "#FF5733")
if err != nil {
    log.Error("Failed to update category color:", err)
}
```

**Validation:**
- ✅ Category ID cannot be empty

---

### UpdateCategoryIsDefault(categoryID string, isDefault bool) error

Updates only the isDefault field of a category.

**Parameters:**
- `categoryID`: The ID of the category to update
- `isDefault`: Boolean indicating if this is a default category

**Returns:**
- `error`: Error if update fails, nil on success

**Example:**
```go
store := stores.NewCategoryStore()
err := store.UpdateCategoryIsDefault("cat_001", true)
if err != nil {
    log.Error("Failed to update category isDefault:", err)
}
```

**Validation:**
- ✅ Category ID cannot be empty

---

### UpdateCategoryIsActive(categoryID string, isActive int) error

Updates only the isActive field of a category.

**Parameters:**
- `categoryID`: The ID of the category to update
- `isActive`: Integer value (0 = inactive, 1 = active)

**Returns:**
- `error`: Error if update fails, nil on success

**Example:**
```go
store := stores.NewCategoryStore()
err := store.UpdateCategoryIsActive("cat_001", 1)
if err != nil {
    log.Error("Failed to update category isActive:", err)
}
```

**Validation:**
- ✅ Category ID cannot be empty
- ✅ isActive must be 0 or 1

---

### UpdateCategoryAccessTo(categoryID string, accessTo []string) error

Updates only the accessTo field of a category.

**Parameters:**
- `categoryID`: The ID of the category to update
- `accessTo`: Slice of user IDs who have access to this category

**Returns:**
- `error`: Error if update fails, nil on success

**Example:**
```go
store := stores.NewCategoryStore()
accessList := []string{"user1", "user2", "user3"}
err := store.UpdateCategoryAccessTo("cat_001", accessList)
if err != nil {
    log.Error("Failed to update category accessTo:", err)
}
```

**Validation:**
- ✅ Category ID cannot be empty

---

## Thread Safety

All field update methods are **fully thread-safe**:
- ✅ Per-category locking ensures only one operation per category at a time
- ✅ Multiple categories can be updated concurrently
- ✅ No race conditions or data corruption

## Error Handling

All methods return errors for:

| Error | Cause |
|-------|-------|
| "category ID cannot be empty" | Empty category ID provided |
| "category name cannot be empty" | Empty name provided to UpdateCategoryName |
| "isActive must be 0 or 1" | Invalid isActive value provided |
| Firestore errors | Database operation failures |

## Usage Patterns

### Single Field Update

```go
store := stores.NewCategoryStore()

// Update just the name
err := store.UpdateCategoryName("cat_001", "New Name")

// Update just the color
err = store.UpdateCategoryColor("cat_001", "#FF5733")

// Update just the icon
err = store.UpdateCategoryIcon("cat_001", "🍔")
```

### Multiple Field Updates (Sequential)

```go
store := stores.NewCategoryStore()

// Update multiple fields one by one
err := store.UpdateCategoryName("cat_001", "New Name")
if err != nil {
    log.Error("Failed to update name:", err)
}

err = store.UpdateCategoryColor("cat_001", "#FF5733")
if err != nil {
    log.Error("Failed to update color:", err)
}

err = store.UpdateCategoryIcon("cat_001", "🍔")
if err != nil {
    log.Error("Failed to update icon:", err)
}
```

### Concurrent Updates on Different Categories

```go
store := stores.NewCategoryStore()

// These run concurrently without blocking each other
go store.UpdateCategoryName("cat_001", "Name 1")
go store.UpdateCategoryName("cat_002", "Name 2")
go store.UpdateCategoryName("cat_003", "Name 3")
```

## Performance Considerations

- **Lock Contention**: Minimal - only affects operations on the same category
- **Database Calls**: One call per field update (efficient)
- **Memory**: No additional memory overhead
- **Scalability**: Excellent - supports concurrent updates on different categories

## Comparison: Full Update vs Field Update

### Full Update (UpdateCategory)
```go
// Requires fetching, modifying, and saving entire object
category, _ := store.GetCategory("cat_001")
category.Name = "New Name"
category.Color = "#FF5733"
store.UpdateCategory(category)
```

### Field Update (UpdateCategoryName, UpdateCategoryColor)
```go
// Direct field updates without fetching entire object
store.UpdateCategoryName("cat_001", "New Name")
store.UpdateCategoryColor("cat_001", "#FF5733")
```

**Benefits of Field Updates:**
- ✅ More efficient - no need to fetch entire object
- ✅ Cleaner code - single responsibility
- ✅ Better for partial updates
- ✅ Reduced network traffic

## Notes

- **createdAt and updatedAt**: These fields are NOT updated by these methods (as requested)
- **CategoryType**: Cannot be updated (immutable field)
- **CreatedBy**: Cannot be updated (immutable field)
- **ID**: Cannot be updated (immutable field)

These immutable fields ensure data integrity and prevent accidental modifications to critical category metadata.

