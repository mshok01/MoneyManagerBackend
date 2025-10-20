#!/bin/bash

# Test script for Device API

BASE_URL="http://localhost:8080/api/v1"
API_KEY="60FDDA"

echo "Testing Device API..."
echo ""

# Test 1: Ping endpoint
echo "Test 1: Ping endpoint"
curl -X GET "$BASE_URL/devices/ping"
echo ""
echo ""

# Test 2: Add device with all fields
echo "Test 2: Add device with all fields"
DEVICE_ID=$(uuidgen | tr '[:upper:]' '[:lower:]')
curl -X POST "$BASE_URL/devices" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d "{
    \"id\": \"$DEVICE_ID\",
    \"platformType\": \"android\",
    \"os\": \"Android\",
    \"osVersion\": \"13\",
    \"countryCode\": \"US\",
    \"countryName\": \"United States\",
    \"appVersion\": \"1.0.0\",
    \"appBuildNumber\": 100,
    \"deviceManufacturer\": \"Samsung\",
    \"langCode\": \"en\",
    \"timezone\": \"America/New_York\",
    \"timezoneOffset\": -300,
    \"fcmToken\": \"fcm_token_12345\",
    \"userId\": \"user_001\"
  }"
echo ""
echo ""

# Test 3: Add device with minimal fields (auto-generate ID)
echo "Test 3: Add device with minimal fields (auto-generate ID)"
curl -X POST "$BASE_URL/devices" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "platformType": "ios",
    "os": "iOS",
    "osVersion": "16",
    "countryCode": "GB",
    "countryName": "United Kingdom",
    "appVersion": "1.0.0",
    "appBuildNumber": 100,
    "deviceManufacturer": "Apple",
    "langCode": "en",
    "fcmToken": "fcm_token_67890",
    "userId": "user_002"
  }'
echo ""
echo ""

# Test 4: Missing required field (should fail)
echo "Test 4: Missing required field - platformType (should fail)"
curl -X POST "$BASE_URL/devices" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "os": "Android",
    "osVersion": "13",
    "countryCode": "US",
    "countryName": "United States",
    "appVersion": "1.0.0",
    "appBuildNumber": 100,
    "deviceManufacturer": "Samsung",
    "langCode": "en",
    "fcmToken": "fcm_token_test",
    "userId": "user_003"
  }'
echo ""
echo ""

# Test 5: Update device
echo "Test 5: Update device"
curl -X PUT "$BASE_URL/devices/$DEVICE_ID" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "appVersion": "1.1.0",
    "appBuildNumber": 101,
    "langCode": "es"
  }'
echo ""
echo ""

# Test 6: Update FCM Token
echo "Test 6: Update FCM Token"
curl -X PATCH "$BASE_URL/devices/$DEVICE_ID/fcmToken" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "fcmToken": "fcm_token_updated_12345"
  }'
echo ""
echo ""

# Test 7: Update Language Code
echo "Test 7: Update Language Code"
curl -X PATCH "$BASE_URL/devices/$DEVICE_ID/langCode" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "langCode": "fr"
  }'
echo ""
echo ""

# Test 8: Update Version and Build Number
echo "Test 8: Update Version and Build Number"
curl -X PATCH "$BASE_URL/devices/$DEVICE_ID/version" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "appVersion": "1.2.0",
    "appBuildNumber": 102
  }'
echo ""
echo ""

# Test 9: Update Device Details
echo "Test 9: Update Device Details"
curl -X PATCH "$BASE_URL/devices/$DEVICE_ID/details" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "deviceManufacturer": "Samsung Galaxy",
    "platformType": "android",
    "os": "Android",
    "osVersion": "14"
  }'
echo ""
echo ""

# Test 10: Update Country Details
echo "Test 10: Update Country Details"
curl -X PATCH "$BASE_URL/devices/$DEVICE_ID/country" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "countryCode": "CA",
    "countryName": "Canada"
  }'
echo ""
echo ""

# Test 11: Update Last Opened At
echo "Test 11: Update Last Opened At"
TIMESTAMP=$(date +%s)000
curl -X PATCH "$BASE_URL/devices/$DEVICE_ID/lastOpenedAt" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d "{
    \"userId\": \"user_001\",
    \"lastOpenedAt\": $TIMESTAMP
  }"
echo ""
echo ""

# Test 12: Delete device
echo "Test 12: Delete device"
curl -X DELETE "$BASE_URL/devices/$DEVICE_ID" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001"
  }'
echo ""
echo ""

echo "Device API tests completed!"

