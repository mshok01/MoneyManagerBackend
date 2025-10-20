# Create Payment Source API Documentation

## Endpoint Overview

**Method**: `POST`
**Path**: `/api/v1/paymentSources`
**Base URL**: `http://localhost:8080` (development)
**Authentication**: API Key (Required)
**Content-Type**: `application/json`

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
POST /api/v1/paymentSources HTTP/1.1
Host: localhost:8080
Content-Type: application/json
X-API-Key: 60FDDA
```

### Request Body

```json
{
  "name": "Credit Card",
  "description": "My primary credit card",
  "icon": "💳",
  "color": "#FF5733",
  "isDefault": false,
  "createdBy": "user_001",
  "accessTo": ["user_001", "user_002"]
}
```

### Request Parameters

| Field | Type | Required | Validation | Description |
|-------|------|----------|-----------|-------------|
| id | string | No | - | Payment source ID (auto-generated if not provided) |
| name | string | Yes | min=1, max=100 | Payment source name |
| description | string | No | - | Payment source description |
| icon | string | No | - | Icon emoji or identifier |
| color | string | No | - | Color code (e.g., #FF5733) |
| isDefault | boolean | No | - | Whether it's the default payment source |
| createdBy | string | No | - | User ID creating this payment source |
| accessTo | array | No | - | List of user IDs with access |

## Response

### Success Response (201 Created)

```json
{
  "id": "iEoUcwwyTy-15UHAO1Yq2Q",
  "name": "Credit Card",
  "description": "My primary credit card",
  "icon": "💳",
  "color": "#FF5733",
  "isActive": 1,
  "createdBy": "user_001",
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "accessTo": ["user_001", "user_002"],
  "isDefault": false,
  "version": 1
}
```

### Missing API Key (401 Unauthorized)

```json
{
  "message": "Missing API key"
}
```

### Invalid Request Body (400 Bad Request)

```json
{
  "error": "Invalid request body"
}
```

### Missing Required Field (400 Bad Request)

```json
{
  "error": "Name is required"
}
```

### Server Error (500 Internal Server Error)

```json
{
  "error": "Error message describing what went wrong"
}
```

## cURL Examples

### Using Header Authentication

```bash
curl -X POST http://localhost:8080/api/v1/paymentSources \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Credit Card",
    "description": "My primary credit card",
    "icon": "💳",
    "color": "#FF5733",
    "isDefault": false,
    "createdBy": "user_001",
    "accessTo": ["user_001", "user_002"]
  }'
```

### Using Query Parameter Authentication

```bash
curl -X POST "http://localhost:8080/api/v1/paymentSources?api_key=60FDDA" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Debit Card",
    "description": "Bank debit card",
    "icon": "🏧",
    "color": "#4CAF50",
    "isDefault": false,
    "createdBy": "user_001",
    "accessTo": ["user_001"]
  }'
```

### Minimal Request (Only Required Fields)

```bash
curl -X POST http://localhost:8080/api/v1/paymentSources \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Digital Wallet"
  }'
```

## Response Fields

| Field | Type | Description |
|-------|------|-------------|
| id | string | Unique identifier for the payment source |
| name | string | Payment source name |
| description | string | Payment source description |
| icon | string | Icon emoji or identifier |
| color | string | Color code |
| isActive | integer | 1 for active, 0 for inactive |
| createdBy | string | User ID who created the payment source |
| createdAt | integer | Creation timestamp in milliseconds |
| updatedAt | integer | Last update timestamp in milliseconds |
| accessTo | array | List of user IDs with access |
| isDefault | boolean | Whether it's the default payment source |
| version | integer | Version number (starts at 1) |

## Implementation Details

### Backend Files
1. **dto/paymentSourceDTO.go** - PaymentSourceCreateRequest DTO
2. **models/paymentSource.go** - PaymentSource model
3. **handlers/paymentSourcesHandler.go** - CreatePaymentSource handler
4. **services/paymentSourcesService.go** - CreatePaymentSource service
5. **stores/paymentSource.go** - SavePaymentSource store method

### Firestore Collection
- Local: `_local_paymentSources`
- Production: `_prod_paymentSources`

### Features
- Auto-generated ID if not provided
- Automatic timestamps (createdAt, updatedAt)
- Version field initialized to 1
- IsActive defaults to 1 (active)
- AccessTo defaults to empty array if not provided

