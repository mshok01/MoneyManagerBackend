# Device API Documentation

## Overview
The Device API provides endpoints for managing device information in the Money Manager application. All endpoints require API key authentication.

## Base URL
```
http://localhost:8080/api/v1/devices
```

## Authentication
All endpoints (except `/ping`) require the `X-API-Key` header:
```
X-API-Key: 60FDDA
```

## Field Requirements

### Add Device API (POST /devices)
**Mandatory Fields:** userId, fcmToken, appVersion, appBuildNumber
**Optional Fields:** id, platformType, os, osVersion, countryCode, countryName, deviceManufacturer, langCode, timezone, timezoneOffset

### Specific Update APIs (PATCH endpoints)
**All fields in the request body are mandatory** - Each specific update endpoint requires all fields in its request body to be provided. For example:
- `PATCH /devices/:id/version` requires both appVersion AND appBuildNumber
- `PATCH /devices/:id/country` requires both countryCode AND countryName
- `PATCH /devices/:id/lastOpenedAt` requires lastOpenedAt timestamp

## Endpoints

### 1. Ping
**Endpoint:** `GET /devices/ping`

**Description:** Health check endpoint

**Response:**
```json
{
  "message": "pong! from devices service"
}
```

---

### 2. Add Device
**Endpoint:** `POST /devices`

**Description:** Register a new device

**Request Body:**
```json
{
  "id": "device_id_optional",
  "platformType": "android",
  "os": "Android",
  "osVersion": "13",
  "countryCode": "US",
  "countryName": "United States",
  "appVersion": "1.0.0",
  "appBuildNumber": 100,
  "deviceManufacturer": "Samsung",
  "langCode": "en",
  "timezone": "America/New_York",
  "timezoneOffset": -300,
  "fcmToken": "fcm_token_12345",
  "userId": "user_001"
}
```

**Mandatory Fields:** userId, fcmToken, appVersion, appBuildNumber

**Optional Fields:** id, platformType, os, osVersion, countryCode, countryName, deviceManufacturer, langCode, timezone, timezoneOffset

**Response:** Device object with generated ID and timestamps

---

### 3. Update Device
**Endpoint:** `PUT /devices/:id`

**Description:** Update complete device information

**Request Body:**
```json
{
  "userId": "user_001",
  "platformType": "android",
  "os": "Android",
  "osVersion": "14",
  "countryCode": "CA",
  "countryName": "Canada",
  "appVersion": "1.1.0",
  "appBuildNumber": 101,
  "deviceManufacturer": "Samsung Galaxy",
  "langCode": "fr",
  "timezone": "America/Toronto",
  "timezoneOffset": -300,
  "fcmToken": "fcm_token_updated"
}
```

**Required Fields:** userId

**Response:** Updated device object

---

### 4. Delete Device
**Endpoint:** `DELETE /devices/:id`

**Description:** Delete a device

**Request Body:**
```json
{
  "userId": "user_001"
}
```

**Required Fields:** userId

**Response:**
```json
{
  "message": "Device deleted successfully"
}
```

---

### 5. Update Version and Build Number
**Endpoint:** `PATCH /devices/:id/version`

**Description:** Update app version and build number

**Request Body:**
```json
{
  "userId": "user_001",
  "appVersion": "1.2.0",
  "appBuildNumber": 102
}
```

**Required Fields:** userId, appVersion, appBuildNumber

**Response:** Updated device object

---

### 6. Update FCM Token
**Endpoint:** `PATCH /devices/:id/fcmToken`

**Description:** Update Firebase Cloud Messaging token

**Request Body:**
```json
{
  "userId": "user_001",
  "fcmToken": "new_fcm_token"
}
```

**Required Fields:** userId, fcmToken

**Response:** Updated device object

---

### 7. Update Language Code
**Endpoint:** `PATCH /devices/:id/langCode`

**Description:** Update device language code

**Request Body:**
```json
{
  "userId": "user_001",
  "langCode": "es"
}
```

**Required Fields:** userId, langCode

**Response:** Updated device object

---

### 8. Update Device Details
**Endpoint:** `PATCH /devices/:id/details`

**Description:** Update device details (manufacturer, platformType, os, osVersion)

**Request Body:**
```json
{
  "userId": "user_001",
  "deviceManufacturer": "Samsung Galaxy S21",
  "platformType": "android",
  "os": "Android",
  "osVersion": "14"
}
```

**Required Fields:** userId

**Response:** Updated device object

---

### 9. Update Country Details
**Endpoint:** `PATCH /devices/:id/country`

**Description:** Update country code and country name

**Request Body:**
```json
{
  "userId": "user_001",
  "countryCode": "GB",
  "countryName": "United Kingdom"
}
```

**Required Fields:** userId, countryCode, countryName

**Note:** Both countryCode and countryName must be provided together

**Response:** Updated device object

---

### 10. Update Last Opened At
**Endpoint:** `PATCH /devices/:id/lastOpenedAt`

**Description:** Update the last time device was opened

**Request Body:**
```json
{
  "userId": "user_001",
  "lastOpenedAt": 1760960931000
}
```

**Required Fields:** userId, lastOpenedAt (milliseconds since epoch)

**Response:** Updated device object

---

## Device Model

```json
{
  "id": "device_id",
  "platformType": "android",
  "os": "Android",
  "osVersion": "13",
  "countryCode": "US",
  "countryName": "United States",
  "createdAt": 1760960929876,
  "updatedAt": 1760960931654,
  "userId": "user_001",
  "lastOpenedAt": 1760960931000,
  "appVersion": "1.2.0",
  "appBuildNumber": 102,
  "deviceManufacturer": "Samsung",
  "langCode": "en",
  "timezone": "America/New_York",
  "timezoneOffset": -300,
  "fcmToken": "fcm_token_12345",
  "version": 8
}
```

## Error Responses

### Missing API Key
```json
{
  "message": "Missing API key"
}
```

### Invalid API Key
```json
{
  "message": "Invalid API key"
}
```

### Missing Required Field
```json
{
  "error": "FieldName is required"
}
```

### Internal Server Error
```json
{
  "error": "Failed to [operation]"
}
```

## Testing

Run the test script to verify all endpoints:
```bash
bash tests/test_device_api.sh
```

## Implementation Details

- All timestamps are in milliseconds since epoch (UTC)
- Device IDs are auto-generated if not provided
- Version field is incremented on each update
- UpdatedAt timestamp is automatically set on each update
- All operations are atomic and thread-safe

