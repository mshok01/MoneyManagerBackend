# CategoryStore - Quick Reference

## All Available Methods

### Core Operations

| Method | Purpose | Thread-Safe |
|--------|---------|-------------|
| `SaveCategory(category)` | Create/save a category | ✅ Yes |
| `GetCategory(id)` | Retrieve a category | ✅ Yes |
| `UpdateCategory(category)` | Update entire category | ✅ Yes |
| `DeleteCategory(id)` | Delete a category | ✅ Yes |
| `ExistsCategory(id)` | Check if category exists | ✅ Yes |

### Field Update Operations

| Method | Field | Type | Validation |
|--------|-------|------|-----------|
| `UpdateCategoryName(id, name)` | name | string | Cannot be empty |
| `UpdateCategoryDescription(id, desc)` | description | string | Can be empty |
| `UpdateCategoryIcon(id, icon)` | icon | string | Can be empty |
| `UpdateCategoryColor(id, color)` | color | string | Can be empty |
| `UpdateCategoryIsDefault(id, bool)` | isDefault | bool | - |
| `UpdateCategoryIsActive(id, int)` | isActive | int | Must be 0 or 1 |
| `UpdateCategoryAccessTo(id, list)` | accessTo | []string | Can be empty |

## Quick Examples

### Create a Category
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

### Get a Category
```go
category, err := store.GetCategory("cat_001")
```

### Update Entire Category
```go
category.Name = "Updated Name"
err := store.UpdateCategory(category)
```

### Update Single Field - Name
```go
err := store.UpdateCategoryName("cat_001", "New Name")
```

### Update Single Field - Color
```go
err := store.UpdateCategoryColor("cat_001", "#FF5733")
```

### Update Single Field - Icon
```go
err := store.UpdateCategoryIcon("cat_001", "🍔")
```

### Update Single Field - Description
```go
err := store.UpdateCategoryDescription("cat_001", "New description")
```

### Update Single Field - IsDefault
```go
err := store.UpdateCategoryIsDefault("cat_001", true)
```

### Update Single Field - IsActive
```go
err := store.UpdateCategoryIsActive("cat_001", 1)
```

### Update Single Field - AccessTo
```go
accessList := []string{"user1", "user2"}
err := store.UpdateCategoryAccessTo("cat_001", accessList)
```

### Delete a Category
```go
err := store.DeleteCategory("cat_001")
```

### Check if Category Exists
```go
exists := store.ExistsCategory("cat_001")
```

## Error Handling Pattern

```go
store := stores.NewCategoryStore()

err := store.UpdateCategoryName("cat_001", "New Name")
if err != nil {
    log.Error("Failed to update category name:", err)
    // Handle error
}
```

## Thread Safety Guarantees

✅ **Race Condition Free** - Safe for concurrent goroutines  
✅ **Deadlock Free** - Consistent lock ordering  
✅ **Concurrent Operations** - Different categories run in parallel  
✅ **Sequential Operations** - Same category operations are serialized  

## Immutable Fields

These fields **cannot** be updated:
- ❌ ID
- ❌ CategoryType
- ❌ CreatedBy
- ❌ CreatedAt
- ❌ UpdatedAt

## Mutable Fields

These fields **can** be updated:
- ✅ Name (required, cannot be empty)
- ✅ Description (optional)
- ✅ Icon (optional)
- ✅ Color (optional)
- ✅ IsDefault (optional)
- ✅ IsActive (optional, 0 or 1)
- ✅ AccessTo (optional)

## Performance Tips

1. **Use field updates for partial changes**
   ```go
   // Good - only updates name
   store.UpdateCategoryName("cat_001", "New Name")
   
   // Less efficient - fetches and saves entire object
   cat, _ := store.GetCategory("cat_001")
   cat.Name = "New Name"
   store.UpdateCategory(cat)
   ```

2. **Batch updates on different categories**
   ```go
   // These run concurrently
   go store.UpdateCategoryName("cat_001", "Name 1")
   go store.UpdateCategoryName("cat_002", "Name 2")
   go store.UpdateCategoryName("cat_003", "Name 3")
   ```

3. **Sequential updates on same category**
   ```go
   // These are automatically serialized by locking
   store.UpdateCategoryName("cat_001", "Name")
   store.UpdateCategoryColor("cat_001", "#FF5733")
   store.UpdateCategoryIcon("cat_001", "🍔")
   ```

## Common Patterns

### Update Multiple Fields
```go
store := stores.NewCategoryStore()

// Update multiple fields
store.UpdateCategoryName("cat_001", "New Name")
store.UpdateCategoryColor("cat_001", "#FF5733")
store.UpdateCategoryIcon("cat_001", "🍔")
```

### Conditional Update
```go
if newName != "" {
    err := store.UpdateCategoryName("cat_001", newName)
}

if newColor != "" {
    err := store.UpdateCategoryColor("cat_001", newColor)
}
```

### Update with Validation
```go
if isActive < 0 || isActive > 1 {
    return errors.New("invalid isActive value")
}
err := store.UpdateCategoryIsActive("cat_001", isActive)
```

## Integration with Services

```go
// In services/categoriesService.go
var categoryStore = stores.NewCategoryStore()

func UpdateCategoryName(categoryID, newName string) error {
    return categoryStore.UpdateCategoryName(categoryID, newName)
}

func UpdateCategoryColor(categoryID, newColor string) error {
    return categoryStore.UpdateCategoryColor(categoryID, newColor)
}
```

## Build Status

✅ **Successful** - All methods compile without errors

