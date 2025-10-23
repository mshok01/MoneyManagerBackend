# User API Documentation

## Overview
Complete API reference for all user-related endpoints. All endpoints (except `/ping`) require JWT authentication via Bearer token.

## Base URL
```
http://localhost:8080/api/v1/users
```

## Authentication
All endpoints (except `/ping`) require JWT authentication via Bearer token:
```
Authorization: Bearer <firebase-id-token>
```

**Note:** The `/ping` endpoint is public and requires no authentication.

---

## 1. Create User
**Endpoint:** `POST /users`

**Purpose:** Create a new user

**Mandatory Fields:**
- `name` (string) - User name
- `currencyCode` (string) - Currency code (e.g., "USD", "EUR")
- `firebaseUID` (string) - Firebase authentication UID

**Optional Fields:**
- `id` (string) - Auto-generated if not provided
- `email` (string) - User email
- `profilePic` (string) - Profile picture URL
- `currencyName` (string) - Currency name
- `isActive` (int) - 0, 1, or 2 (defaults to 1)

**Request Example:**
```bash
curl -X POST "http://localhost:8080/api/v1/users" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <firebase-id-token>" \
  -d '{
    "name": "John Doe",
    "currencyCode": "USD",
    "firebaseUID": "firebase_uid_123",
    "email": "john@example.com",
    "currencyName": "US Dollar",
    "profilePic": "https://example.com/pic.jpg"
  }'
```

**Response (201 Created):**
```json
{
  "id": "user_abc123",
  "name": "John Doe",
  "email": "john@example.com",
  "profilePic": "https://example.com/pic.jpg",
  "currencyCode": "USD",
  "currencyName": "US Dollar",
  "isActive": 1,
  "createdAt": 1697000000000,
  "updatedAt": 1697000000000,
  "firebaseUID": "firebase_uid_123",
  "version": 1
}
```

---

## 2. Get User
**Endpoint:** `GET /users/:id`

**Purpose:** Retrieve a user by ID

**Request Example:**
```bash
curl -X GET "http://localhost:8080/api/v1/users/user_abc123" \
  -H "Authorization: Bearer <firebase-id-token>"
```

**Response (200 OK):** User object

---

## 3. Update User (Full Update)
**Endpoint:** `PUT /users/:id`

**Purpose:** Update entire user

**Optional Fields:**
- `name` (string)
- `email` (string)
- `profilePic` (string)
- `currencyCode` (string)
- `currencyName` (string)
- `firebaseUID` (string)
- `isActive` (int)

**Request Example:**
```bash
curl -X PUT "http://localhost:8080/api/v1/users/user_abc123" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <firebase-id-token>" \
  -d '{
    "name": "Jane Doe",
    "email": "jane@example.com",
    "currencyCode": "EUR"
  }'
```

**Response (200 OK):** Updated user object

---

## 4. Delete User
**Endpoint:** `DELETE /users/:id`

**Purpose:** Permanently delete user from Firestore

**Request Example:**
```bash
curl -X DELETE "http://localhost:8080/api/v1/users/user_abc123" \
  -H "X-API-Key: 60FDDA"
```

**Response (200 OK):**
```json
{
  "message": "User deleted successfully"
}
```

---

## 5. Update User Name
**Endpoint:** `PATCH /users/:id/name`

**Purpose:** Update only the user name

**Mandatory Fields:**
- `name` (string) - New user name

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_abc123/name" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Jane Doe"
  }'
```

**Response (200 OK):** Updated user object

---

## 6. Update User Email
**Endpoint:** `PATCH /users/:id/email`

**Purpose:** Update only the user email

**Mandatory Fields:**
- `email` (string) - New email address

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_abc123/email" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "email": "newemail@example.com"
  }'
```

**Response (200 OK):** Updated user object

---

## 7. Update User Profile Picture
**Endpoint:** `PATCH /users/:id/profilePic`

**Purpose:** Update only the profile picture

**Optional Fields:**
- `profilePic` (string) - Profile picture URL

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_abc123/profilePic" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "profilePic": "https://example.com/newpic.jpg"
  }'
```

**Response (200 OK):** Updated user object

---

## 8. Update User Currency
**Endpoint:** `PATCH /users/:id/currency`

**Purpose:** Update only the currency

**Mandatory Fields:**
- `currencyCode` (string) - Currency code

**Optional Fields:**
- `currencyName` (string) - Currency name

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_abc123/currency" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "currencyCode": "EUR",
    "currencyName": "Euro"
  }'
```

**Response (200 OK):** Updated user object

---

## 9. Update User Firebase UID
**Endpoint:** `PATCH /users/:id/firebaseUID`

**Purpose:** Update only the Firebase UID

**Mandatory Fields:**
- `firebaseUID` (string) - New Firebase UID

**Request Example:**
```bash
curl -X PATCH "http://localhost:8080/api/v1/users/user_abc123/firebaseUID" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "firebaseUID": "new_firebase_uid_456"
  }'
```

**Response (200 OK):** Updated user object

---

## Error Responses

### 400 Bad Request
```json
{
  "error": "Name is required"
}
```

### 500 Internal Server Error
```json
{
  "error": "Failed to create user"
}
```

---

## Field Validation Rules

| Field | Type | Mandatory | Validation |
|-------|------|-----------|-----------|
| id | string | No | Auto-generated if not provided |
| name | string | Yes (Create) | Non-empty, max 100 chars |
| email | string | No | Any string |
| profilePic | string | No | Any string |
| currencyCode | string | Yes (Create) | Non-empty string |
| currencyName | string | No | Any string |
| firebaseUID | string | Yes (Create) | Non-empty string |
| isActive | int | No | 0, 1, or 2 |

---

## Timestamps

- **createdAt**: Auto-set on creation (milliseconds since epoch, UTC)
- **updatedAt**: Auto-updated on every modification (milliseconds since epoch, UTC)

---

## Version Tracking

Each user has a `version` field that auto-increments on every update. This helps track changes and detect concurrent modifications.

