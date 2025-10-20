# Delete Payment Source API Documentation

## Endpoint Overview

**Method**: `DELETE`
**Path**: `/api/v1/paymentSources/:id`
**Base URL**: `http://localhost:8080` (development)
**Authentication**: API Key (Required)
**Content-Type**: `application/json`

## Overview

The Delete Payment Source endpoint marks a payment source as inactive (soft delete) rather than permanently removing it from the database. This preserves historical data and allows for recovery if needed.

## Authentication

### API Key Header (Recommended)
```
X-API-Key: 60FDDA
```

### API Key Query Parameter (Alternative)
```
?api_key=60FDDA
```

## Request

### Request Headers

```http
DELETE /api/v1/paymentSources/:id HTTP/1.1
Host: localhost:8080
Content-Type: application/json
X-API-Key: 60FDDA
```

### Request Body

```json
{
  "userId": "user_001"
}
```

### Request Parameters

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | Yes | Payment source ID (in URL path) |
| userId | string | Yes | User ID performing the deletion |

## Response

### Success Response (200 OK)

```json
{
  "id": "ps_001",
  "name": "Credit Card",
  "description": "My primary credit card",
  "icon": "💳",
  "color": "#FF5733",
  "isActive": 0,
  "createdBy": "user_001",
  "createdAt": 1697750400000,
  "updatedAt": 1697750401000,
  "accessTo": ["user_001", "user_002"],
  "isDefault": false,
  "version": 2
}
```

**Note**: The `isActive` field is set to 0 (inactive) to indicate the payment source has been deleted.

## cURL Examples

### Using Header Authentication

```bash
curl -X DELETE http://localhost:8080/api/v1/paymentSources/ps_001 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001"
  }'
```

### Using Query Parameter Authentication

```bash
curl -X DELETE "http://localhost:8080/api/v1/paymentSources/ps_001?api_key=60FDDA" \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user_001"
  }'
```

## Error Responses

### Missing API Key (401 Unauthorized)

```json
{
  "message": "Missing API key"
}
```

### Missing Payment Source ID (400 Bad Request)

```json
{
  "error": "Payment source ID is required"
}
```

### Invalid Request Body (400 Bad Request)

```json
{
  "error": "Invalid request body"
}
```

### Missing UserID (400 Bad Request)

```json
{
  "error": "UserID is required"
}
```

### User Access Denied (500 Internal Server Error)

```json
{
  "error": "user does not have access to this payment source"
}
```

### Payment Source Not Found (500 Internal Server Error)

```json
{
  "error": "payment source not found"
}
```

## Access Control

The user performing the deletion must be in the payment source's `accessTo` list. If the user is not authorized, the API will return an error.

### Example: Unauthorized User

```bash
curl -X DELETE http://localhost:8080/api/v1/paymentSources/ps_001 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_999"
  }'
```

Response:
```json
{
  "error": "user does not have access to this payment source"
}
```

## Soft Delete Behavior

The Delete Payment Source API implements a **soft delete** pattern:

1. **Not Permanently Deleted** - Data remains in Firestore
2. **Marked as Inactive** - `isActive` field set to 0
3. **Recoverable** - Can be reactivated if needed
4. **Historical Data Preserved** - Timestamps and version history maintained
5. **Version Incremented** - Version number increases on deletion

### Before Deletion
```json
{
  "id": "ps_001",
  "name": "Credit Card",
  "isActive": 1,
  "version": 1,
  "updatedAt": 1697750400000
}
```

### After Deletion
```json
{
  "id": "ps_001",
  "name": "Credit Card",
  "isActive": 0,
  "version": 2,
  "updatedAt": 1697750401000
}
```

## Implementation Details

### Backend Files
1. **handlers/paymentSourcesHandler.go** - DeletePaymentSource handler
2. **services/paymentSourcesService.go** - DeletePaymentSource service
3. **stores/paymentSource.go** - UpdatePaymentSource store method

### Firestore Collection
- Local: `_local_paymentSources`
- Production: `_prod_paymentSources`

### Features
- Soft delete (marks as inactive)
- Access control verification
- Version tracking
- Automatic timestamp updates
- Per-resource locking for concurrency safety

## Workflow Example

### 1. Create a Payment Source
```bash
curl -X POST http://localhost:8080/api/v1/paymentSources \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Credit Card",
    "createdBy": "user_001",
    "accessTo": ["user_001"]
  }'
```

Response: `id: ps_001, isActive: 1, version: 1`

### 2. Delete the Payment Source
```bash
curl -X DELETE http://localhost:8080/api/v1/paymentSources/ps_001 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001"
  }'
```

Response: `isActive: 0, version: 2`

