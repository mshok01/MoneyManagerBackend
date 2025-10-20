#!/bin/bash

# Test Payment Sources API
# This script tests all payment sources endpoints similar to categories

BASE_URL="http://localhost:8080/api/v1"
API_KEY="60FDDA"

echo "=== Testing Payment Sources API ==="
echo ""

# Test 1: Ping endpoint
echo "1. Testing Ping endpoint..."
curl -X GET "$BASE_URL/paymentSources/ping" \
  -H "Content-Type: application/json"
echo ""
echo ""

# Test 2: Create Payment Source
echo "2. Creating a payment source..."
CREATE_RESPONSE=$(curl -s -X POST "$BASE_URL/paymentSources" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "name": "Credit Card",
    "description": "My primary credit card",
    "icon": "💳",
    "color": "#FF5733",
    "isDefault": false,
    "createdBy": "user_001",
    "accessTo": ["user_001", "user_002"]
  }')

echo "$CREATE_RESPONSE" | jq .
PAYMENT_SOURCE_ID=$(echo "$CREATE_RESPONSE" | jq -r '.id')
echo "Created Payment Source ID: $PAYMENT_SOURCE_ID"
echo ""

# Test 3: Update Payment Source Name
echo "3. Updating payment source name..."
curl -s -X PATCH "$BASE_URL/paymentSources/$PAYMENT_SOURCE_ID/name" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "name": "Primary Credit Card"
  }' | jq .
echo ""

# Test 4: Update Payment Source Description
echo "4. Updating payment source description..."
curl -s -X PATCH "$BASE_URL/paymentSources/$PAYMENT_SOURCE_ID/description" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "description": "My main credit card for expenses"
  }' | jq .
echo ""

# Test 5: Update Payment Source Icon
echo "5. Updating payment source icon..."
curl -s -X PATCH "$BASE_URL/paymentSources/$PAYMENT_SOURCE_ID/icon" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "icon": "🏦"
  }' | jq .
echo ""

# Test 6: Update Payment Source Color
echo "6. Updating payment source color..."
curl -s -X PATCH "$BASE_URL/paymentSources/$PAYMENT_SOURCE_ID/color" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "color": "#0066FF"
  }' | jq .
echo ""

# Test 7: Update Payment Source AccessTo
echo "7. Updating payment source accessTo..."
curl -s -X PATCH "$BASE_URL/paymentSources/$PAYMENT_SOURCE_ID/accessTo" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001",
    "accessTo": ["user_001", "user_002", "user_003"]
  }' | jq .
echo ""

# Test 8: Delete Payment Source
echo "8. Deleting payment source..."
curl -s -X DELETE "$BASE_URL/paymentSources/$PAYMENT_SOURCE_ID" \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "userId": "user_001"
  }' | jq .
echo ""

echo "=== All tests completed ==="

