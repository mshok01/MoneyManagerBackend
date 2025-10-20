# Device API Quick Reference

## Base URL
```
http://localhost:8080/api/v1/devices
```

## Authentication
```
Header: X-API-Key: 60FDDA
```

## Quick Examples

### 1. Add Device
```bash
curl -X POST http://localhost:8080/api/v1/devices \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "platformType": "android",
    "os": "Android",
    "osVersion": "13",
    "countryCode": "US",
    "countryName": "United States",
    "appVersion": "1.0.0",
    "appBuildNumber": 100,
    "deviceManufacturer": "Samsung",
    "langCode": "en",
    "fcmToken": "fcm_token_12345",
    "userId": "user_001"
  }'
```

### 2. Update Device
```bash
curl -X PUT http://localhost:8080/api/v1/devices/device_id \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "appVersion": "1.1.0",
    "appBuildNumber": 101
  }'
```

### 3. Update FCM Token
```bash
curl -X PATCH http://localhost:8080/api/v1/devices/device_id/fcmToken \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "fcmToken": "new_fcm_token"
  }'
```

### 4. Update Language Code
```bash
curl -X PATCH http://localhost:8080/api/v1/devices/device_id/langCode \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "langCode": "es"
  }'
```

### 5. Update Version and Build
```bash
curl -X PATCH http://localhost:8080/api/v1/devices/device_id/version \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "appVersion": "1.2.0",
    "appBuildNumber": 102
  }'
```

### 6. Update Device Details
```bash
curl -X PATCH http://localhost:8080/api/v1/devices/device_id/details \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "deviceManufacturer": "Samsung Galaxy",
    "platformType": "android",
    "os": "Android",
    "osVersion": "14"
  }'
```

### 7. Update Country Details
```bash
curl -X PATCH http://localhost:8080/api/v1/devices/device_id/country \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "countryCode": "CA",
    "countryName": "Canada"
  }'
```

### 8. Update Last Opened At
```bash
curl -X PATCH http://localhost:8080/api/v1/devices/device_id/lastOpenedAt \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001",
    "lastOpenedAt": 1760960931000
  }'
```

### 9. Delete Device
```bash
curl -X DELETE http://localhost:8080/api/v1/devices/device_id \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "userId": "user_001"
  }'
```

## Required Fields by Endpoint

### Add Device (POST)
- platformType ✓
- os ✓
- osVersion ✓
- countryCode ✓
- countryName ✓
- appVersion ✓
- appBuildNumber ✓
- deviceManufacturer ✓
- langCode ✓
- fcmToken ✓
- userId ✓

### Update Device (PUT)
- userId ✓

### Update Version (PATCH /version)
- userId ✓
- appVersion ✓
- appBuildNumber ✓

### Update FCM Token (PATCH /fcmToken)
- userId ✓
- fcmToken ✓

### Update Language Code (PATCH /langCode)
- userId ✓
- langCode ✓

### Update Device Details (PATCH /details)
- userId ✓

### Update Country Details (PATCH /country)
- userId ✓
- countryCode ✓
- countryName ✓

### Update Last Opened At (PATCH /lastOpenedAt)
- userId ✓
- lastOpenedAt ✓

### Delete Device (DELETE)
- userId ✓

## Response Format

Success (2xx):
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

Error (4xx/5xx):
```json
{
  "error": "Error message"
}
```

## Testing
```bash
bash MoneyManagerBackend/tests/test_device_api.sh
```

## Files Modified/Created

### Created
- `MoneyManagerBackend/dto/deviceDTO.go` - DTOs
- `MoneyManagerBackend/handlers/devicesHandler.go` - Handlers (updated)
- `MoneyManagerBackend/services/devicesService.go` - Services (updated)
- `MoneyManagerBackend/tests/test_device_api.sh` - Test script
- `MoneyManagerBackend/docs/DEVICE_API.md` - API documentation
- `MoneyManagerBackend/docs/DEVICE_API_IMPLEMENTATION_SUMMARY.md` - Implementation summary

### Modified
- `MoneyManagerBackend/stores/device.go` - Added 3 new methods
- `MoneyManagerBackend/server.go` - Added 9 routes

