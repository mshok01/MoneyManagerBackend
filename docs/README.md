# MoneyManager Backend Documentation

## Quick Start

**Start here**: [`CATEGORY_APIS.md`](./CATEGORY_APIS.md) - Complete Category APIs documentation with all endpoints, examples, and error handling.

---

## Category APIs Documentation

### Main Documentation
- **[CATEGORY_APIS.md](./CATEGORY_APIS.md)** ⭐ **START HERE**
  - Complete reference for all category endpoints
  - Create, Read, Update, Delete operations
  - Request/response examples
  - Error handling
  - Code examples (JavaScript, Python, cURL)

### API Endpoints Reference
- **[CREATE_CATEGORY_API_DOCUMENTATION.md](./CREATE_CATEGORY_API_DOCUMENTATION.md)**
  - Detailed POST /categories endpoint documentation
  
- **[DELETE_CATEGORY_API.md](./DELETE_CATEGORY_API.md)**
  - Detailed DELETE /categories/:id endpoint documentation
  
- **[UPDATE_CATEGORY_APIS.md](./UPDATE_CATEGORY_APIS.md)**
  - Detailed PATCH endpoints for all update operations

### Quick References
- **[CREATE_CATEGORY_API_REFERENCE.md](./CREATE_CATEGORY_API_REFERENCE.md)**
  - Quick reference for create endpoint
  
- **[DELETE_CATEGORY_API_REFERENCE.md](./DELETE_CATEGORY_API_REFERENCE.md)**
  - Quick reference for delete endpoint
  
- **[UPDATE_CATEGORY_QUICK_REFERENCE.md](./UPDATE_CATEGORY_QUICK_REFERENCE.md)**
  - Quick reference for all update endpoints

### Implementation Details
- **[IMPLEMENTATION_CHECKLIST.md](./IMPLEMENTATION_CHECKLIST.md)**
  - Complete implementation checklist
  - Testing recommendations
  - Deployment checklist
  
- **[IMPLEMENTATION_SUMMARY.md](./IMPLEMENTATION_SUMMARY.md)**
  - Summary of implementation
  
- **[IMPLEMENTATION_COMPLETE.md](./IMPLEMENTATION_COMPLETE.md)**
  - Completion status and details

- **[DELETE_CATEGORY_IMPLEMENTATION.md](./DELETE_CATEGORY_IMPLEMENTATION.md)**
  - Delete API implementation details
  
- **[UPDATE_CATEGORY_APIS_IMPLEMENTATION.md](./UPDATE_CATEGORY_APIS_IMPLEMENTATION.md)**
  - Update APIs implementation details

### Category Store Documentation
- **[CATEGORY_STORE.md](./CATEGORY_STORE.md)**
  - Category store layer documentation
  
- **[CATEGORY_STORE_COMPLETE_GUIDE.md](./CATEGORY_STORE_COMPLETE_GUIDE.md)**
  - Complete guide to category store
  
- **[CATEGORY_STORE_QUICK_REFERENCE.md](./CATEGORY_STORE_QUICK_REFERENCE.md)**
  - Quick reference for store operations
  
- **[CATEGORY_STORE_SUMMARY.md](./CATEGORY_STORE_SUMMARY.md)**
  - Summary of store implementation

### Feature Documentation
- **[VERSION_FIELD_IMPLEMENTATION.md](./VERSION_FIELD_IMPLEMENTATION.md)**
  - Version field implementation details
  
- **[VERSION_IMPLEMENTATION_SUMMARY.md](./VERSION_IMPLEMENTATION_SUMMARY.md)**
  - Version implementation summary
  
- **[AUTOMATIC_TIMESTAMPS.md](./AUTOMATIC_TIMESTAMPS.md)**
  - Automatic timestamp management
  
- **[API_KEY_AUTHENTICATION.md](./API_KEY_AUTHENTICATION.md)**
  - API Key authentication documentation

### Tools & Guides
- **[POSTMAN_CATEGORY_IMPORT_GUIDE.md](./POSTMAN_CATEGORY_IMPORT_GUIDE.md)**
  - Guide to import category APIs into Postman
  
- **[sample-categories.json](./sample-categories.json)**
  - Sample category data for testing

---

## API Endpoints Summary

| Method | Endpoint | Purpose |
|--------|----------|---------|
| POST | `/api/v1/categories` | Create a new category |
| DELETE | `/api/v1/categories/:id` | Delete (soft delete) a category |
| PATCH | `/api/v1/categories/:id/name` | Update category name |
| PATCH | `/api/v1/categories/:id/description` | Update category description |
| PATCH | `/api/v1/categories/:id/icon` | Update category icon |
| PATCH | `/api/v1/categories/:id/color` | Update category color |
| PATCH | `/api/v1/categories/:id/accessTo` | Update category access list |

---

## Key Features

✅ **Access Control** - Only users in `accessTo` list can modify  
✅ **Version Tracking** - Auto-incremented on each update  
✅ **Timestamp Management** - `updatedAt` auto-updated  
✅ **Per-Category Locking** - Prevents race conditions  
✅ **Soft Delete** - Categories marked inactive, not permanently deleted  
✅ **Comprehensive Logging** - Debug and info level logging  
✅ **Error Handling** - Proper HTTP status codes  

---

## Authentication

All endpoints require API Key authentication:

```
X-API-Key: 60FDDA
```

Or as query parameter:
```
?api_key=60FDDA
```

---

## Quick Examples

### Create Category
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Groceries",
    "categoryType": 0,
    "accessTo": ["user_001"]
  }'
```

### Update Category Name
```bash
curl -X PATCH http://localhost:8080/api/v1/categories/cat_001/name \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001", "name": "New Name"}'
```

### Delete Category
```bash
curl -X DELETE http://localhost:8080/api/v1/categories/cat_001 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{"userId": "user_001"}'
```

---

## HTTP Status Codes

| Code | Meaning |
|------|---------|
| 200 | Success |
| 201 | Created |
| 400 | Bad request (missing required fields) |
| 403 | Forbidden (user not authorized) |
| 500 | Internal server error |

---

## Architecture

### Layered Architecture
1. **Handler Layer** - HTTP request handling
2. **Service Layer** - Business logic and access control
3. **Store Layer** - Data access with locking
4. **Database Layer** - Firestore operations

### Key Components
- **Per-Category Locking** - Prevents race conditions
- **Version Management** - Optimistic locking support
- **Timestamp Management** - Automatic timestamp updates
- **Access Control** - User-based access verification

---

## Testing

### Manual Testing
1. Use cURL commands from examples
2. Use Postman (see POSTMAN_CATEGORY_IMPORT_GUIDE.md)
3. Use JavaScript/Python examples from CATEGORY_APIS.md

### Automated Testing
- See IMPLEMENTATION_CHECKLIST.md for test recommendations
- Test successful operations
- Test access denied scenarios
- Test missing required fields
- Test version increment
- Test timestamp updates

---

## Deployment

Before deploying:
1. Review IMPLEMENTATION_CHECKLIST.md
2. Run all tests
3. Verify no compilation errors
4. Test with local Firestore (_local_ prefix)
5. Test with production Firestore
6. Verify API Key authentication
7. Verify access control
8. Get code review approval

---

## File Organization

```
docs/
├── README.md (this file)
├── CATEGORY_APIS.md (⭐ START HERE)
├── API Documentation/
│   ├── CREATE_CATEGORY_API_DOCUMENTATION.md
│   ├── DELETE_CATEGORY_API.md
│   └── UPDATE_CATEGORY_APIS.md
├── Quick References/
│   ├── CREATE_CATEGORY_API_REFERENCE.md
│   ├── DELETE_CATEGORY_API_REFERENCE.md
│   └── UPDATE_CATEGORY_QUICK_REFERENCE.md
├── Implementation/
│   ├── IMPLEMENTATION_CHECKLIST.md
│   ├── IMPLEMENTATION_SUMMARY.md
│   ├── DELETE_CATEGORY_IMPLEMENTATION.md
│   └── UPDATE_CATEGORY_APIS_IMPLEMENTATION.md
├── Store Layer/
│   ├── CATEGORY_STORE.md
│   ├── CATEGORY_STORE_COMPLETE_GUIDE.md
│   ├── CATEGORY_STORE_QUICK_REFERENCE.md
│   └── CATEGORY_STORE_SUMMARY.md
├── Features/
│   ├── VERSION_FIELD_IMPLEMENTATION.md
│   ├── AUTOMATIC_TIMESTAMPS.md
│   └── API_KEY_AUTHENTICATION.md
└── Tools/
    ├── POSTMAN_CATEGORY_IMPORT_GUIDE.md
    └── sample-categories.json
```

---

## Support

For questions or issues:
1. Check CATEGORY_APIS.md for API reference
2. Check IMPLEMENTATION_CHECKLIST.md for troubleshooting
3. Review error handling section in CATEGORY_APIS.md
4. Check logs for detailed error messages

---

## Version History

- **v1.0** - Initial implementation with Create, Delete, and Update endpoints
- All endpoints include access control, version tracking, and timestamp management

