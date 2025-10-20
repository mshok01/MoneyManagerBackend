# Accounts API Documentation

## Overview
The Accounts API provides endpoints for managing accounts, including creating, updating, deleting accounts, and managing members and admins. All endpoints require API key authentication via the `X-API-Key` header.

## Base URL
```
/api/v1/accounts
```

## Authentication
All endpoints require the `X-API-Key` header:
```
X-API-Key: <your-api-key>
```

Additionally, the `user_id` is extracted from the request context (set by the authentication middleware).

---

## 1. Create Account

**Endpoint:** `POST /api/v1/accounts`

**Description:** Creates a new account with the authenticated user as both member and admin.

**Request Body:**
```json
{
  "name": "My Account",
  "description": "Account description",
  "pic": "https://example.com/pic.jpg",
  "baseCurrency": "USD",
  "baseCurrencyName": "US Dollar",
  "accountType": 1
}
```

**Request Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | string | Yes | Account name (1-50 characters) |
| description | string | No | Account description (max 200 characters) |
| pic | string | No | Profile picture URL |
| baseCurrency | string | Yes | Currency code (3 characters, e.g., USD, EUR) |
| baseCurrencyName | string | Yes | Currency name (e.g., US Dollar) |
| accountType | integer | No | Account type identifier |

**Response (201 Created):**
```json
{
  "id": "account-uuid",
  "name": "My Account",
  "description": "Account description",
  "pic": "https://example.com/pic.jpg",
  "isActive": 1,
  "createdBy": "user-uuid",
  "createdAt": 1697000000000,
  "updatedAt": 1697000000000,
  "members": ["user-uuid"],
  "admins": ["user-uuid"],
  "baseCurrency": "USD",
  "baseCurrencyName": "US Dollar",
  "accountType": 1,
  "membersJoinedAt": {
    "user-uuid": 1697000000000
  },
  "version": 1
}
```

**Error Responses:**
- `400 Bad Request` - Missing required fields
- `401 Unauthorized` - Missing or invalid API key
- `500 Internal Server Error` - Server error

---

## 2. Update Account

**Endpoint:** `PUT /api/v1/accounts/:id`

**Description:** Updates general account information. Only admins can update.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |

**Request Body:**
```json
{
  "name": "Updated Account Name",
  "description": "Updated description",
  "pic": "https://example.com/new-pic.jpg",
  "accountType": 2
}
```

**Request Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | string | No | New account name |
| description | string | No | New description |
| pic | string | No | New profile picture URL |
| accountType | integer | No | New account type |

**Response (200 OK):**
Returns updated account object (same structure as Create Account response)

**Error Responses:**
- `400 Bad Request` - Invalid request
- `401 Unauthorized` - Missing or invalid API key
- `403 Forbidden` - User is not an admin
- `500 Internal Server Error` - Server error

---

## 3. Delete Account

**Endpoint:** `DELETE /api/v1/accounts/:id`

**Description:** Marks an account as inactive (soft delete). Only the account creator can delete. All sensitive fields are cleared.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |

**Response (200 OK):**
```json
{
  "message": "Account deleted successfully"
}
```

**Error Responses:**
- `401 Unauthorized` - Missing or invalid API key
- `403 Forbidden` - User is not the account creator
- `500 Internal Server Error` - Server error

---

## 4. Update Profile Picture

**Endpoint:** `PATCH /api/v1/accounts/:id/pic`

**Description:** Updates the account profile picture. Only admins can update.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |

**Request Body:**
```json
{
  "pic": "https://example.com/new-pic.jpg"
}
```

**Request Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| pic | string | Yes | New profile picture URL |

**Response (200 OK):**
Returns updated account object

**Error Responses:**
- `400 Bad Request` - Missing pic field
- `401 Unauthorized` - Missing or invalid API key
- `403 Forbidden` - User is not an admin
- `500 Internal Server Error` - Server error

---

## 5. Update Account Name

**Endpoint:** `PATCH /api/v1/accounts/:id/name`

**Description:** Updates the account name. Only admins can update.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |

**Request Body:**
```json
{
  "name": "New Account Name"
}
```

**Request Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| name | string | Yes | New account name |

**Response (200 OK):**
Returns updated account object

**Error Responses:**
- `400 Bad Request` - Missing or empty name
- `401 Unauthorized` - Missing or invalid API key
- `403 Forbidden` - User is not an admin
- `500 Internal Server Error` - Server error

---

## 6. Update Account Description

**Endpoint:** `PATCH /api/v1/accounts/:id/description`

**Description:** Updates the account description. Only admins can update.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |

**Request Body:**
```json
{
  "description": "New account description"
}
```

**Request Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| description | string | No | New description (max 200 characters) |

**Response (200 OK):**
Returns updated account object

**Error Responses:**
- `401 Unauthorized` - Missing or invalid API key
- `403 Forbidden` - User is not an admin
- `500 Internal Server Error` - Server error

---

## 7. Add Member

**Endpoint:** `POST /api/v1/accounts/:id/members`

**Description:** Adds a new member to the account. Only admins can add members.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |

**Request Body:**
```json
{
  "userId": "new-member-uuid"
}
```

**Request Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| userId | string | Yes | User ID to add as member |

**Response (200 OK):**
Returns updated account object with new member added

**Error Responses:**
- `400 Bad Request` - Missing userId
- `401 Unauthorized` - Missing or invalid API key
- `403 Forbidden` - User is not an admin
- `500 Internal Server Error` - User already a member or server error

---

## 8. Add Admin

**Endpoint:** `POST /api/v1/accounts/:id/admins`

**Description:** Promotes a member to admin. Only admins can promote. User must already be a member.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |

**Request Body:**
```json
{
  "userId": "member-uuid"
}
```

**Request Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| userId | string | Yes | User ID to promote to admin |

**Response (200 OK):**
Returns updated account object with user promoted to admin

**Error Responses:**
- `400 Bad Request` - Missing userId
- `401 Unauthorized` - Missing or invalid API key
- `403 Forbidden` - User is not an admin
- `500 Internal Server Error` - User not a member, already admin, or server error

---

## 9. Remove Member

**Endpoint:** `DELETE /api/v1/accounts/:id/members/:userId`

**Description:** Removes a member from the account. Only admins can remove. Cannot remove the account creator.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |
| userId | string | User ID to remove |

**Response (200 OK):**
Returns updated account object with member removed

**Error Responses:**
- `401 Unauthorized` - Missing or invalid API key
- `403 Forbidden` - User is not an admin
- `500 Internal Server Error` - Cannot remove creator or server error

---

## 10. Remove Admin

**Endpoint:** `DELETE /api/v1/accounts/:id/admins/:userId`

**Description:** Removes admin privileges from a user. Only admins can remove. Cannot remove the account creator or the last admin.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |
| userId | string | User ID to remove from admins |

**Response (200 OK):**
Returns updated account object with user removed from admins

**Error Responses:**
- `401 Unauthorized` - Missing or invalid API key
- `403 Forbidden` - User is not an admin
- `500 Internal Server Error` - Cannot remove creator, last admin, or server error

---

## 11. Exit Account

**Endpoint:** `DELETE /api/v1/accounts/:id/exit`

**Description:** Allows a member to exit/leave an account. Cannot exit if user is the account creator.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |

**Response (200 OK):**
```json
{
  "message": "Successfully exited account"
}
```

**Error Responses:**
- `401 Unauthorized` - Missing or invalid API key
- `500 Internal Server Error` - User not a member, is creator, or server error

---

## 12. Update Currency

**Endpoint:** `PATCH /api/v1/accounts/:id/currency`

**Description:** Updates the account base currency. Only admins can update.

**Path Parameters:**
| Parameter | Type | Description |
|-----------|------|-------------|
| id | string | Account ID |

**Request Body:**
```json
{
  "baseCurrency": "EUR",
  "baseCurrencyName": "Euro"
}
```

**Request Fields:**
| Field | Type | Required | Description |
|-------|------|----------|-------------|
| baseCurrency | string | Yes | Currency code (3 characters) |
| baseCurrencyName | string | Yes | Currency name |

**Response (200 OK):**
Returns updated account object with new currency

**Error Responses:**
- `400 Bad Request` - Missing required fields
- `401 Unauthorized` - Missing or invalid API key
- `403 Forbidden` - User is not an admin
- `500 Internal Server Error` - Server error

---

## Common Response Fields

All successful responses include the following account object fields:

| Field | Type | Description |
|-------|------|-------------|
| id | string | Unique account identifier |
| name | string | Account name |
| description | string | Account description |
| pic | string | Profile picture URL |
| isActive | integer | 1 = active, 0 = inactive |
| createdBy | string | User ID of account creator |
| createdAt | integer | Creation timestamp (milliseconds) |
| updatedAt | integer | Last update timestamp (milliseconds) |
| members | array | List of member user IDs |
| admins | array | List of admin user IDs |
| baseCurrency | string | Base currency code |
| baseCurrencyName | string | Base currency name |
| accountType | integer | Account type identifier |
| membersJoinedAt | object | Map of user IDs to join timestamps |
| version | integer | Record version for optimistic locking |

---

## Status Codes

| Code | Meaning |
|------|---------|
| 200 | OK - Request successful |
| 201 | Created - Resource created successfully |
| 400 | Bad Request - Invalid request parameters |
| 401 | Unauthorized - Missing or invalid API key |
| 403 | Forbidden - User lacks required permissions |
| 500 | Internal Server Error - Server error |

---

## Authorization Rules

### Admin-Only Operations
- Update Account
- Update Profile Picture
- Update Account Name
- Update Account Description
- Add Member
- Add Admin
- Remove Member
- Remove Admin
- Update Currency

### Creator-Only Operations
- Delete Account

### Any Member Can
- Exit Account

### Creator Cannot
- Be removed as a member
- Be removed as an admin
- Exit the account

### Last Admin Cannot
- Be removed as an admin

---

## Example Usage

### Create Account
```bash
curl -X POST http://localhost:8080/api/v1/accounts \
  -H "X-API-Key: your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My Shared Account",
    "description": "Shared expenses",
    "baseCurrency": "USD",
    "baseCurrencyName": "US Dollar"
  }'
```

### Add Member
```bash
curl -X POST http://localhost:8080/api/v1/accounts/account-id/members \
  -H "X-API-Key: your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "new-member-id"
  }'
```

### Update Account Name
```bash
curl -X PATCH http://localhost:8080/api/v1/accounts/account-id/name \
  -H "X-API-Key: your-api-key" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Updated Account Name"
  }'
```

### Exit Account
```bash
curl -X DELETE http://localhost:8080/api/v1/accounts/account-id/exit \
  -H "X-API-Key: your-api-key"
```

