# Payment Sources API - Complete Documentation

## Table of Contents
1. [Overview](#overview)
2. [Authentication](#authentication)
3. [Create Payment Source](#create-payment-source)
4. [Delete Payment Source](#delete-payment-source)
5. [Update Payment Source Name](#update-payment-source-name)
6. [Update Payment Source Description](#update-payment-source-description)
7. [Update Payment Source Icon](#update-payment-source-icon)
8. [Update Payment Source Color](#update-payment-source-color)
9. [Update Payment Source AccessTo](#update-payment-source-accessto)
10. [Error Handling](#error-handling)
11. [Examples](#examples)

---

## Overview

The Payment Sources APIs provide complete CRUD operations for managing payment sources (credit cards, bank accounts, digital wallets, etc.). All endpoints require API Key authentication and verify user access before allowing operations.

### Base URL
- **Development**: `http://localhost:8080/api/v1`
- **Production**: `https://api.moneymanager.com/api/v1`

### Authentication
All endpoints require API Key authentication via:
- Header: `X-API-Key: YOUR_API_KEY`
- Query Parameter: `?api_key=YOUR_API_KEY`

---

## Authentication

### API Key Header (Recommended)
```
X-API-Key: 60FDDA
```

### API Key Query Parameter (Alternative)
```
?api_key=60FDDA
```

---

## Create Payment Source

### Endpoint
```
POST /api/v1/paymentSources
```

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
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| id | string | No | Payment source ID (auto-generated if not provided) |
| name | string | Yes | Payment source name (1-100 characters) |
| description | string | No | Payment source description |
| icon | string | No | Icon emoji or identifier |
| color | string | No | Color code (e.g., #FF5733) |
| isDefault | boolean | No | Whether it's the default payment source |
| createdBy | string | No | User ID creating this payment source |
| accessTo | array | No | List of user IDs with access |

### Response (201 Created)
```json
{
  "id": "ps_001",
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

---

## Delete Payment Source

### Endpoint
```
DELETE /api/v1/paymentSources/:id
```

### Request
```bash
curl -X DELETE http://localhost:8080/api/v1/paymentSources/ps_001 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001"
  }'
```

### Request Body
```json
{
  "userId": "user_001"
}
```

### Response (200 OK)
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

**Note**: Delete marks the payment source as inactive (isActive=0) rather than permanently deleting it.

---

## Update Payment Source Name

### Endpoint
```
PATCH /api/v1/paymentSources/:id/name
```

### Request
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/name \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "name": "Primary Credit Card"
  }'
```

### Request Body
```json
{
  "userId": "user_001",
  "name": "Primary Credit Card"
}
```

### Response (200 OK)
Returns updated payment source with incremented version.

---

## Update Payment Source Description

### Endpoint
```
PATCH /api/v1/paymentSources/:id/description
```

### Request Body
```json
{
  "userId": "user_001",
  "description": "My main credit card for expenses"
}
```

---

## Update Payment Source Icon

### Endpoint
```
PATCH /api/v1/paymentSources/:id/icon
```

### Request Body
```json
{
  "userId": "user_001",
  "icon": "🏦"
}
```

---

## Update Payment Source Color

### Endpoint
```
PATCH /api/v1/paymentSources/:id/color
```

### Request Body
```json
{
  "userId": "user_001",
  "color": "#0066FF"
}
```

---

## Update Payment Source AccessTo

### Endpoint
```
PATCH /api/v1/paymentSources/:id/accessTo
```

### Request Body
```json
{
  "userId": "user_001",
  "accessTo": ["user_001", "user_002", "user_003"]
}
```

---

## Error Handling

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

---

## Examples

### Complete Workflow Example

#### 1. Create a Payment Source
```bash
curl -X POST http://localhost:8080/api/v1/paymentSources \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Debit Card",
    "description": "Bank debit card",
    "icon": "🏧",
    "color": "#4CAF50",
    "createdBy": "user_001",
    "accessTo": ["user_001"]
  }'
```

#### 2. Update the Name
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/name \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "name": "Primary Debit Card"
  }'
```

#### 3. Update the Color
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/color \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "color": "#2196F3"
  }'
```

#### 4. Share with Another User
```bash
curl -X PATCH http://localhost:8080/api/v1/paymentSources/ps_001/accessTo \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "accessTo": ["user_001", "user_002"]
  }'
```

#### 5. Delete the Payment Source
```bash
curl -X DELETE http://localhost:8080/api/v1/paymentSources/ps_001 \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001"
  }'
```

---

## Model Structure

```go
type PaymentSource struct {
    ID          string   `json:"id"`           // Unique identifier
    Name        string   `json:"name"`         // Payment source name
    Description string   `json:"description"` // Payment source description
    Icon        string   `json:"icon"`         // Icon identifier
    Color       string   `json:"color"`        // Color code/name
    IsActive    int      `json:"isActive"`     // 1 for active, 0 for inactive
    CreatedBy   string   `json:"createdBy"`    // User who created the payment source
    CreatedAt   int64    `json:"createdAt"`    // Creation timestamp (milliseconds)
    UpdatedAt   int64    `json:"updatedAt"`    // Last update timestamp (milliseconds)
    AccessTo    []string `json:"accessTo"`     // List of user IDs with access
    IsDefault   bool     `json:"isDefault"`    // Whether it's the default payment source
    Version     int      `json:"version"`      // Version number for optimistic locking
}
```

---

## Firestore Collection

- **Local Development**: `_local_paymentSources`
- **Production**: `_prod_paymentSources`

