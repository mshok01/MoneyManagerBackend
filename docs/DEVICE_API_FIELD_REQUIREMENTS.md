# Device API - Field Requirements

## Summary

The Device APIs follow a specific pattern for field requirements:

1. **Add Device API (POST /devices)** - Only 4 mandatory fields
2. **Specific Update APIs (PATCH endpoints)** - All fields in request are mandatory

---

## Add Device API - POST /devices

### Mandatory Fields (Must be provided)
- `userId` - User identifier
- `fcmToken` - Firebase Cloud Messaging token
- `appVersion` - Application version (e.g., "1.0.0")
- `appBuildNumber` - Application build number (e.g., 100)

### Optional Fields (Can be omitted)
- `id` - Device ID (auto-generated if not provided)
- `platformType` - Device platform (e.g., "android", "ios")
- `os` - Operating system (e.g., "Android", "iOS")
- `osVersion` - OS version (e.g., "13", "16")
- `countryCode` - Country code (e.g., "US", "CA")
- `countryName` - Country name (e.g., "United States", "Canada")
- `deviceManufacturer` - Device manufacturer (e.g., "Samsung", "Apple")
- `langCode` - Language code (e.g., "en", "es", "fr")
- `timezone` - Timezone (e.g., "America/New_York")
- `timezoneOffset` - Timezone offset in minutes (e.g., -300)

### Example Request
```json
{
  "userId": "user_001",
  "fcmToken": "fcm_token_12345",
  "appVersion": "1.0.0",
  "appBuildNumber": 100
}
```

---

## Update Version and Build Number - PATCH /devices/:id/version

### Mandatory Fields (All must be provided)
- `userId` - User identifier
- `appVersion` - New application version
- `appBuildNumber` - New application build number

### Example Request
```json
{
  "userId": "user_001",
  "appVersion": "1.2.0",
  "appBuildNumber": 102
}
```

---

## Update FCM Token - PATCH /devices/:id/fcmToken

### Mandatory Fields (All must be provided)
- `userId` - User identifier
- `fcmToken` - New FCM token

### Example Request
```json
{
  "userId": "user_001",
  "fcmToken": "new_fcm_token_12345"
}
```

---

## Update Language Code - PATCH /devices/:id/langCode

### Mandatory Fields (All must be provided)
- `userId` - User identifier
- `langCode` - New language code

### Example Request
```json
{
  "userId": "user_001",
  "langCode": "es"
}
```

---

## Update Device Details - PATCH /devices/:id/details

### Mandatory Fields
- `userId` - User identifier

### Optional Fields (Can be omitted)
- `deviceManufacturer` - Device manufacturer
- `platformType` - Device platform
- `os` - Operating system
- `osVersion` - OS version

### Example Request
```json
{
  "userId": "user_001",
  "deviceManufacturer": "Samsung Galaxy",
  "platformType": "android",
  "os": "Android",
  "osVersion": "14"
}
```

---

## Update Country Details - PATCH /devices/:id/country

### Mandatory Fields (All must be provided)
- `userId` - User identifier
- `countryCode` - Country code
- `countryName` - Country name

### Example Request
```json
{
  "userId": "user_001",
  "countryCode": "CA",
  "countryName": "Canada"
}
```

---

## Update Last Opened At - PATCH /devices/:id/lastOpenedAt

### Mandatory Fields (All must be provided)
- `userId` - User identifier
- `lastOpenedAt` - Timestamp in milliseconds since epoch

### Example Request
```json
{
  "userId": "user_001",
  "lastOpenedAt": 1760961600000
}
```

---

## Update Device - PUT /devices/:id

### Mandatory Fields
- `userId` - User identifier

### Optional Fields (Can be omitted)
- `platformType` - Device platform
- `os` - Operating system
- `osVersion` - OS version
- `countryCode` - Country code
- `countryName` - Country name
- `appVersion` - Application version
- `appBuildNumber` - Application build number
- `deviceManufacturer` - Device manufacturer
- `langCode` - Language code
- `timezone` - Timezone
- `timezoneOffset` - Timezone offset
- `fcmToken` - FCM token

### Example Request
```json
{
  "userId": "user_001",
  "appVersion": "1.1.0",
  "appBuildNumber": 101,
  "langCode": "es"
}
```

---

## Delete Device - DELETE /devices/:id

### Mandatory Fields
- `userId` - User identifier

### Example Request
```json
{
  "userId": "user_001"
}
```

---

## Key Principles

1. **Add Device API** - Flexible with only 4 mandatory fields to allow clients to provide minimal information
2. **Specific Update APIs** - Strict validation to ensure clients provide all necessary data for the specific update operation
3. **General Update API (PUT)** - Flexible like Add Device, allowing partial updates
4. **All APIs** - Require userId for authorization/tracking purposes

