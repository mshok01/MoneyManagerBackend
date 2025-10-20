# Device API - Optional Fields Update

## Overview

Updated the Device API to properly handle optional fields. The key principle is:

- **Add Device API (POST)**: Only 4 mandatory fields (userId, fcmToken, appVersion, appBuildNumber)
- **Specific Update APIs (PATCH)**: All fields in the request are mandatory
- **General Update API (PUT)**: Flexible like Add Device

---

## Changes Made

### 1. DTOs Updated (MoneyManagerBackend/dto/deviceDTO.go)

#### AddDeviceRequest
- **Mandatory**: userId, fcmToken, appVersion, appBuildNumber
- **Optional**: id, platformType, os, osVersion, countryCode, countryName, deviceManufacturer, langCode, timezone, timezoneOffset

#### UpdateVersionBuildRequest
- **Mandatory**: userId, appVersion, appBuildNumber (reverted from optional)

#### UpdateCountryDetailsRequest
- **Mandatory**: userId, countryCode, countryName (reverted from optional)

#### UpdateLastOpenedAtRequest
- **Mandatory**: userId, lastOpenedAt (reverted from optional)

### 2. Handlers Updated (MoneyManagerBackend/handlers/devicesHandler.go)

#### AddDevice Handler
- Only validates 4 mandatory fields
- Allows optional fields to be empty strings or zero values

#### UpdateVersionAndBuildNumber Handler
- Validates all 3 fields are provided
- Returns error if appBuildNumber is 0

#### UpdateCountryDetails Handler
- Validates all 3 fields are provided
- Returns error if countryCode or countryName is empty

#### UpdateLastOpenedAt Handler
- Validates all 2 fields are provided
- Returns error if lastOpenedAt is 0

### 3. Services Updated (MoneyManagerBackend/services/devicesService.go)

#### UpdateVersionAndBuildNumber Service
- Simplified to use store method directly
- No optional field handling

#### UpdateCountryDetails Service
- Simplified to use store method directly
- No optional field handling

#### UpdateLastOpenedAt Service
- Simplified to use store method directly
- No optional field handling

---

## Validation Rules

### Add Device (POST /devices)
```
✓ userId is required
✓ fcmToken is required
✓ appVersion is required
✓ appBuildNumber is required (must be > 0)
✓ All other fields are optional
```

### Update Version (PATCH /devices/:id/version)
```
✓ userId is required
✓ appVersion is required
✓ appBuildNumber is required (must be > 0)
```

### Update FCM Token (PATCH /devices/:id/fcmToken)
```
✓ userId is required
✓ fcmToken is required
```

### Update Language Code (PATCH /devices/:id/langCode)
```
✓ userId is required
✓ langCode is required
```

### Update Device Details (PATCH /devices/:id/details)
```
✓ userId is required
✓ All other fields are optional
```

### Update Country Details (PATCH /devices/:id/country)
```
✓ userId is required
✓ countryCode is required
✓ countryName is required
```

### Update Last Opened At (PATCH /devices/:id/lastOpenedAt)
```
✓ userId is required
✓ lastOpenedAt is required (must be > 0)
```

### Update Device (PUT /devices/:id)
```
✓ userId is required
✓ All other fields are optional
```

### Delete Device (DELETE /devices/:id)
```
✓ userId is required
```

---

## Test Results

All tests passing:
- ✅ Add device with only mandatory fields
- ✅ Add device with all fields
- ✅ Add device with some optional fields
- ✅ Update version with both fields required
- ✅ Update version fails without appBuildNumber
- ✅ Update country with both fields required
- ✅ Update country fails without countryName
- ✅ Update lastOpenedAt with timestamp required
- ✅ Update lastOpenedAt fails without timestamp
- ✅ All 12 comprehensive tests passing

---

## Files Modified

1. **MoneyManagerBackend/dto/deviceDTO.go**
   - Updated DTOs to reflect correct field requirements

2. **MoneyManagerBackend/handlers/devicesHandler.go**
   - Updated validation logic for all handlers

3. **MoneyManagerBackend/services/devicesService.go**
   - Simplified service methods to remove optional field handling

4. **MoneyManagerBackend/docs/DEVICE_API.md**
   - Updated documentation with field requirements

5. **MoneyManagerBackend/docs/DEVICE_API_FIELD_REQUIREMENTS.md** (NEW)
   - Comprehensive guide for all field requirements

---

## Rationale

The design follows these principles:

1. **Add Device**: Minimal required fields to allow flexible device registration
2. **Specific Updates**: All fields mandatory to ensure complete data updates
3. **General Update**: Flexible like Add Device for partial updates
4. **Consistency**: userId always required for authorization/tracking

This approach balances flexibility for initial device creation with strictness for specific updates.

