#!/bin/bash

# Test script for Device API with optional fields
# Tests that only mandatory fields (userId, fcmToken, appVersion, appBuildNumber) are required

BASE_URL="http://localhost:8080/api/v1"
API_KEY="60FDDA"

echo "Testing Device API with Optional Fields..."
echo ""

# Test 1: Add device with ONLY mandatory fields
echo "Test 1: Add device with ONLY mandatory fields (userId, fcmToken, appVersion, appBuildNumber)"
RESPONSE=$(curl -s -X POST "$BASE_URL/devices" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "fcmToken": "fcm_token_minimal",
    "appVersion": "1.0.0",
    "appBuildNumber": 100
  }')
echo "$RESPONSE"
DEVICE_ID=$(echo "$RESPONSE" | grep -o '"id":"[^"]*' | cut -d'"' -f4)
echo "Device ID: $DEVICE_ID"
echo ""
echo ""

# Test 2: Add device with some optional fields
echo "Test 2: Add device with some optional fields (platformType, os, osVersion)"
curl -s -X POST "$BASE_URL/devices" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_002",
    "fcmToken": "fcm_token_partial",
    "appVersion": "1.0.0",
    "appBuildNumber": 100,
    "platformType": "android",
    "os": "Android",
    "osVersion": "13"
  }' | jq '.'
echo ""
echo ""

# Test 3: Add device missing mandatory field (fcmToken) - should fail
echo "Test 3: Add device missing mandatory field (fcmToken) - should fail"
curl -s -X POST "$BASE_URL/devices" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_003",
    "appVersion": "1.0.0",
    "appBuildNumber": 100
  }' | jq '.'
echo ""
echo ""

# Test 4: Add device missing mandatory field (appVersion) - should fail
echo "Test 4: Add device missing mandatory field (appVersion) - should fail"
curl -s -X POST "$BASE_URL/devices" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_004",
    "fcmToken": "fcm_token_test",
    "appBuildNumber": 100
  }' | jq '.'
echo ""
echo ""

# Test 5: Add device missing mandatory field (appBuildNumber) - should fail
echo "Test 5: Add device missing mandatory field (appBuildNumber) - should fail"
curl -s -X POST "$BASE_URL/devices" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_005",
    "fcmToken": "fcm_token_test",
    "appVersion": "1.0.0"
  }' | jq '.'
echo ""
echo ""

# Test 6: Add device missing mandatory field (userId) - should fail
echo "Test 6: Add device missing mandatory field (userId) - should fail"
curl -s -X POST "$BASE_URL/devices" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "fcmToken": "fcm_token_test",
    "appVersion": "1.0.0",
    "appBuildNumber": 100
  }' | jq '.'
echo ""
echo ""

# Test 7: Update device with optional fields only
echo "Test 7: Update device with optional fields only (countryCode, countryName)"
curl -s -X PUT "$BASE_URL/devices/$DEVICE_ID" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "countryCode": "US",
    "countryName": "United States"
  }' | jq '.'
echo ""
echo ""

# Test 8: Update version with optional appBuildNumber
echo "Test 8: Update version with optional appBuildNumber (only appVersion)"
curl -s -X PATCH "$BASE_URL/devices/$DEVICE_ID/version" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "appVersion": "1.1.0"
  }' | jq '.'
echo ""
echo ""

# Test 9: Update version with both appVersion and appBuildNumber
echo "Test 9: Update version with both appVersion and appBuildNumber"
curl -s -X PATCH "$BASE_URL/devices/$DEVICE_ID/version" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "appVersion": "1.2.0",
    "appBuildNumber": 102
  }' | jq '.'
echo ""
echo ""

# Test 10: Update country details with optional fields
echo "Test 10: Update country details with optional fields (only countryCode)"
curl -s -X PATCH "$BASE_URL/devices/$DEVICE_ID/country" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "countryCode": "CA"
  }' | jq '.'
echo ""
echo ""

# Test 11: Update last opened at with optional field
echo "Test 11: Update last opened at with optional field (only userId)"
curl -s -X PATCH "$BASE_URL/devices/$DEVICE_ID/lastOpenedAt" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001"
  }' | jq '.'
echo ""
echo ""

echo "Device API optional fields tests completed!"

