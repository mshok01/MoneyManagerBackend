# Update Payment Source and Category API - Quick Reference

## New Endpoints

| Resource | Method | Endpoint | Auth |
|----------|--------|----------|------|
| Payment Source | PUT | `/api/v1/paymentSources/:id` | JWT |
| Category | PUT | `/api/v1/categories/:id` | JWT |

## Request Format

Both endpoints accept the same request structure:

```json
{
  "userId": "required_user_id",
  "name": "optional_name",
  "description": "optional_description",
  "icon": "optional_icon",
  "color": "optional_color",
  "accessTo": ["optional", "user", "ids"]
}
```

**Note**: Only `userId` is required. All other fields are optional.

## Response Format

Both endpoints return the complete updated resource:

```json
{
  "id": "resource_id",
  "name": "name",
  "description": "description",
  "icon": "icon",
  "color": "color",
  "isActive": 1,
  "createdBy": "creator_id",
  "createdAt": 1697750400000,
  "updatedAt": 1697750402000,
  "accessTo": ["user_ids"],
  "isDefault": false,
  "version": 5
}
```

## Examples

### Update Payment Source Name Only

```bash
curl -X PUT http://localhost:8080/api/v1/paymentSources/ps_001 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT>" \
  -d '{"userId": "user_001", "name": "New Name"}'
```

### Update Payment Source Multiple Fields

```bash
curl -X PUT http://localhost:8080/api/v1/paymentSources/ps_001 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT>" \
  -d '{
    "userId": "user_001",
    "name": "Credit Card",
    "description": "Primary card",
    "color": "#FF5733"
  }'
```

### Update Category Name and Icon

```bash
curl -X PUT http://localhost:8080/api/v1/categories/cat_001 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT>" \
  -d '{
    "userId": "user_001",
    "name": "Groceries",
    "icon": "🛒"
  }'
```

### Update Category Access List

```bash
curl -X PUT http://localhost:8080/api/v1/categories/cat_001 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <JWT>" \
  -d '{
    "userId": "user_001",
    "accessTo": ["user_001", "user_002", "user_003"]
  }'
```

## Client Usage (Flutter)

### Payment Source

```dart
// Update payment source
final updatedPaymentSource = await PaymentSourceApiService.instance.updatePaymentSource(
  paymentSourceId: 'ps_001',
  userId: 'user_001',
  name: 'New Name',
  color: '#FF5733',
);
```

### Category

```dart
// Update category
final updatedCategory = await CategoryApiService.instance.updateCategory(
  categoryId: 'cat_001',
  userId: 'user_001',
  name: 'New Name',
  icon: '🛒',
);
```

## Key Features

✅ **Selective Updates**: Only update the fields you need
✅ **Atomic Operations**: All fields updated together with single version increment
✅ **User Access Control**: Verifies user has access before updating
✅ **Offline-First**: Client updates locally first, syncs asynchronously
✅ **Backward Compatible**: Existing PATCH endpoints still work

## Error Handling

| Status | Meaning |
|--------|---------|
| 200 | Success |
| 400 | Bad request (missing userId or invalid body) |
| 401 | Unauthorized (missing/invalid JWT) |
| 403 | Forbidden (user doesn't have access) |
| 500 | Server error |

## Migration from Individual PATCH Endpoints

**Old Way** (3 API calls):
```dart
await updatePaymentSourceName(...);
await updatePaymentSourceColor(...);
await updatePaymentSourceDescription(...);
```

**New Way** (1 API call):
```dart
await updatePaymentSource(
  name: 'New Name',
  color: '#FF5733',
  description: 'New description',
);
```

