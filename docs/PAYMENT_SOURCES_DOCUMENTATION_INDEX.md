# Payment Sources API - Documentation Index

## Overview

Complete documentation for the Payment Sources API implementation. All endpoints require API Key authentication and follow the same patterns as the Categories API.

---

## Documentation Files

### 1. **PAYMENT_SOURCES_API.md** - Complete API Documentation
The comprehensive guide covering all Payment Sources endpoints with detailed examples.

**Contents:**
- Overview and base URLs
- Authentication methods
- Create Payment Source endpoint
- Delete Payment Source endpoint
- Update endpoints (name, description, icon, color, accessTo)
- Error handling
- Complete workflow examples
- Model structure
- Firestore collection information

**Best for:** Understanding the complete API structure and all available operations

---

### 2. **CREATE_PAYMENT_SOURCE_API_DOCUMENTATION.md** - Create Operation Details
Detailed documentation for creating payment sources.

**Contents:**
- Endpoint overview
- Request headers and body
- Request parameters with validation
- Success response format
- Error responses
- cURL examples (header auth, query param auth, minimal request)
- Response fields explanation
- Implementation details
- Firestore collection info

**Best for:** Creating new payment sources with detailed parameter information

---

### 3. **UPDATE_PAYMENT_SOURCE_APIS.md** - Update Operations Details
Comprehensive guide for all field update operations.

**Contents:**
- Update name endpoint
- Update description endpoint
- Update icon endpoint
- Update color endpoint
- Update accessTo endpoint
- Common response format
- Error responses
- Key features
- Implementation details
- Store methods used

**Best for:** Updating individual payment source fields

---

### 4. **DELETE_PAYMENT_SOURCE_API.md** - Delete Operation Details
Detailed documentation for deleting payment sources.

**Contents:**
- Endpoint overview
- Request format
- Response format
- cURL examples
- Error responses
- Access control explanation
- Soft delete behavior explanation
- Implementation details
- Workflow example

**Best for:** Understanding soft delete behavior and deletion process

---

### 5. **PAYMENT_SOURCES_API_QUICK_REFERENCE.md** - Quick Reference Guide
Quick lookup guide for common operations and examples.

**Contents:**
- Base URL
- Authentication
- API endpoints summary table
- Quick examples for all operations
- Request/response format
- Status codes
- Common errors and solutions
- Model fields reference
- Features list
- Firestore collections
- Related documentation links

**Best for:** Quick lookup and copy-paste examples

---

## API Endpoints Summary

| Method | Endpoint | Documentation |
|--------|----------|----------------|
| GET | `/api/v1/paymentSources/ping` | Health check |
| POST | `/api/v1/paymentSources` | [CREATE_PAYMENT_SOURCE_API_DOCUMENTATION.md](./CREATE_PAYMENT_SOURCE_API_DOCUMENTATION.md) |
| DELETE | `/api/v1/paymentSources/:id` | [DELETE_PAYMENT_SOURCE_API.md](./DELETE_PAYMENT_SOURCE_API.md) |
| PATCH | `/api/v1/paymentSources/:id/name` | [UPDATE_PAYMENT_SOURCE_APIS.md](./UPDATE_PAYMENT_SOURCE_APIS.md) |
| PATCH | `/api/v1/paymentSources/:id/description` | [UPDATE_PAYMENT_SOURCE_APIS.md](./UPDATE_PAYMENT_SOURCE_APIS.md) |
| PATCH | `/api/v1/paymentSources/:id/icon` | [UPDATE_PAYMENT_SOURCE_APIS.md](./UPDATE_PAYMENT_SOURCE_APIS.md) |
| PATCH | `/api/v1/paymentSources/:id/color` | [UPDATE_PAYMENT_SOURCE_APIS.md](./UPDATE_PAYMENT_SOURCE_APIS.md) |
| PATCH | `/api/v1/paymentSources/:id/accessTo` | [UPDATE_PAYMENT_SOURCE_APIS.md](./UPDATE_PAYMENT_SOURCE_APIS.md) |

---

## Quick Start

### 1. First Time Setup
- Read: [PAYMENT_SOURCES_API.md](./PAYMENT_SOURCES_API.md) - Overview section
- Read: [PAYMENT_SOURCES_API_QUICK_REFERENCE.md](./PAYMENT_SOURCES_API_QUICK_REFERENCE.md) - Quick Examples

### 2. Creating Payment Sources
- Read: [CREATE_PAYMENT_SOURCE_API_DOCUMENTATION.md](./CREATE_PAYMENT_SOURCE_API_DOCUMENTATION.md)
- Copy example from [PAYMENT_SOURCES_API_QUICK_REFERENCE.md](./PAYMENT_SOURCES_API_QUICK_REFERENCE.md)

### 3. Updating Payment Sources
- Read: [UPDATE_PAYMENT_SOURCE_APIS.md](./UPDATE_PAYMENT_SOURCE_APIS.md)
- Copy example from [PAYMENT_SOURCES_API_QUICK_REFERENCE.md](./PAYMENT_SOURCES_API_QUICK_REFERENCE.md)

### 4. Deleting Payment Sources
- Read: [DELETE_PAYMENT_SOURCE_API.md](./DELETE_PAYMENT_SOURCE_API.md)
- Copy example from [PAYMENT_SOURCES_API_QUICK_REFERENCE.md](./PAYMENT_SOURCES_API_QUICK_REFERENCE.md)

### 5. Troubleshooting
- Check [PAYMENT_SOURCES_API_QUICK_REFERENCE.md](./PAYMENT_SOURCES_API_QUICK_REFERENCE.md) - Common Errors section
- Check [PAYMENT_SOURCES_API.md](./PAYMENT_SOURCES_API.md) - Error Handling section

---

## Key Features

✅ **Auto-generated IDs** - Payment source IDs are auto-generated if not provided  
✅ **Timestamps** - Automatic createdAt and updatedAt timestamps  
✅ **Versioning** - Version field increments on each update  
✅ **Access Control** - User must be in accessTo list to modify  
✅ **Soft Delete** - Delete marks payment source as inactive (isActive=0)  
✅ **Field-level Updates** - Update individual fields without affecting others  
✅ **Locking** - Per-payment-source locking prevents concurrent modifications  
✅ **API Key Auth** - All endpoints require API Key authentication  

---

## Authentication

All endpoints require API Key authentication:

### Header Method (Recommended)
```
X-API-Key: 60FDDA
```

### Query Parameter Method
```
?api_key=60FDDA
```

---

## Model Structure

```go
type PaymentSource struct {
    ID          string   `json:"id"`           // Unique identifier
    Name        string   `json:"name"`         // Payment source name
    Description string   `json:"description"` // Description
    Icon        string   `json:"icon"`         // Icon emoji
    Color       string   `json:"color"`        // Color code
    IsActive    int      `json:"isActive"`     // 1=active, 0=inactive
    CreatedBy   string   `json:"createdBy"`    // Creator user ID
    CreatedAt   int64    `json:"createdAt"`    // Creation timestamp (ms)
    UpdatedAt   int64    `json:"updatedAt"`    // Update timestamp (ms)
    AccessTo    []string `json:"accessTo"`     // User IDs with access
    IsDefault   bool     `json:"isDefault"`    // Default payment source
    Version     int      `json:"version"`      // Version number
}
```

---

## Firestore Collections

- **Local Development**: `_local_paymentSources`
- **Production**: `_prod_paymentSources`

---

## Related Documentation

- [Categories API Documentation](./CATEGORY_APIS.md) - Similar API pattern
- [API Key Authentication](./API_KEY_AUTHENTICATION.md) - Authentication details
- [Automatic Timestamps](./AUTOMATIC_TIMESTAMPS.md) - Timestamp behavior

---

## Implementation Files

### Backend Code
- `dto/paymentSourceDTO.go` - Request DTOs
- `models/paymentSource.go` - Data model
- `handlers/paymentSourcesHandler.go` - HTTP handlers
- `services/paymentSourcesService.go` - Business logic
- `stores/paymentSource.go` - Data access layer

### Test Files
- `test_payment_sources_api.sh` - API test script

---

## Support

For issues or questions:
1. Check the relevant documentation file
2. Review the Quick Reference guide
3. Check Common Errors section
4. Review implementation files for details

