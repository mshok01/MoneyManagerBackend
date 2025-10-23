#!/bin/bash

# User API Test Script
# Tests all user-related endpoints with JWT authentication

BASE_URL="http://localhost:8080/api/v1/users"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test counter
TESTS_PASSED=0
TESTS_FAILED=0

# Check if JWT token is provided
if [ -z "$JWT_TOKEN" ]; then
    echo -e "${RED}ERROR: JWT_TOKEN environment variable is not set${NC}"
    echo "Please set JWT_TOKEN to a valid Firebase ID token"
    echo "Example: export JWT_TOKEN='your-firebase-id-token'"
    echo ""
    echo "Note: The /ping endpoint can be tested without authentication"
    exit 1
fi

# Helper function to print test results
print_result() {
    if [ $1 -eq 0 ]; then
        echo -e "${GREEN}✓ PASS${NC}: $2"
        ((TESTS_PASSED++))
    else
        echo -e "${RED}✗ FAIL${NC}: $2"
        ((TESTS_FAILED++))
    fi
}

echo "=========================================="
echo "User API Test Suite (JWT Authentication)"
echo "=========================================="
echo ""

# Test 1: Health check (ping) - No authentication required
echo -e "${YELLOW}Test 1: Health Check (Ping)${NC}"
RESPONSE=$(curl -s -X GET "$BASE_URL/ping")
echo "Response: $RESPONSE"
[[ $RESPONSE == *"pong"* ]] && print_result 0 "Ping endpoint" || print_result 1 "Ping endpoint"
echo ""

# Test 2: Create user with all fields
echo -e "${YELLOW}Test 2: Create User (All Fields)${NC}"
CREATE_RESPONSE=$(curl -s -X POST "$BASE_URL" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "name": "John Doe",
    "currencyCode": "USD",
    "firebaseUID": "firebase_uid_123",
    "email": "john@example.com",
    "currencyName": "US Dollar",
    "profilePic": "https://example.com/pic.jpg"
  }')
echo "Response: $CREATE_RESPONSE"
USER_ID=$(echo $CREATE_RESPONSE | grep -o '"id":"[^"]*' | cut -d'"' -f4)
[[ ! -z "$USER_ID" ]] && print_result 0 "Create user with all fields" || print_result 1 "Create user with all fields"
echo "Created User ID: $USER_ID"
echo ""

# Test 3: Create user with mandatory fields only (no email)
echo -e "${YELLOW}Test 3: Create User (Mandatory Fields Only - No Email)${NC}"
CREATE_RESPONSE2=$(curl -s -X POST "$BASE_URL" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "name": "Jane Smith",
    "currencyCode": "EUR",
    "firebaseUID": "firebase_uid_456"
  }')
echo "Response: $CREATE_RESPONSE2"
USER_ID2=$(echo $CREATE_RESPONSE2 | grep -o '"id":"[^"]*' | cut -d'"' -f4)
[[ ! -z "$USER_ID2" ]] && print_result 0 "Create user with mandatory fields only" || print_result 1 "Create user with mandatory fields only"
echo "Created User ID: $USER_ID2"
echo ""

# Test 4: Get user
echo -e "${YELLOW}Test 4: Get User${NC}"
GET_RESPONSE=$(curl -s -X GET "$BASE_URL/$USER_ID" \
  -H "Authorization: Bearer $JWT_TOKEN")
echo "Response: $GET_RESPONSE"
[[ $GET_RESPONSE == *"$USER_ID"* ]] && print_result 0 "Get user" || print_result 1 "Get user"
echo ""

# Test 5: Update user (full update)
echo -e "${YELLOW}Test 5: Update User (Full Update)${NC}"
UPDATE_RESPONSE=$(curl -s -X PUT "$BASE_URL/$USER_ID" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "name": "John Updated",
    "email": "john.updated@example.com",
    "currencyCode": "GBP"
  }')
echo "Response: $UPDATE_RESPONSE"
[[ $UPDATE_RESPONSE == *"John Updated"* ]] && print_result 0 "Update user (full)" || print_result 1 "Update user (full)"
echo ""

# Test 6: Update user name
echo -e "${YELLOW}Test 6: Update User Name${NC}"
UPDATE_NAME=$(curl -s -X PATCH "$BASE_URL/$USER_ID/name" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "name": "John Doe Updated"
  }')
echo "Response: $UPDATE_NAME"
[[ $UPDATE_NAME == *"John Doe Updated"* ]] && print_result 0 "Update user name" || print_result 1 "Update user name"
echo ""

# Test 7: Update user email
echo -e "${YELLOW}Test 7: Update User Email${NC}"
UPDATE_EMAIL=$(curl -s -X PATCH "$BASE_URL/$USER_ID/email" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "email": "newemail@example.com"
  }')
echo "Response: $UPDATE_EMAIL"
[[ $UPDATE_EMAIL == *"newemail@example.com"* ]] && print_result 0 "Update user email" || print_result 1 "Update user email"
echo ""

# Test 8: Update user profile picture
echo -e "${YELLOW}Test 8: Update User Profile Picture${NC}"
UPDATE_PIC=$(curl -s -X PATCH "$BASE_URL/$USER_ID/profilePic" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "profilePic": "https://example.com/newpic.jpg"
  }')
echo "Response: $UPDATE_PIC"
[[ $UPDATE_PIC == *"newpic.jpg"* ]] && print_result 0 "Update user profile picture" || print_result 1 "Update user profile picture"
echo ""

# Test 9: Update user currency
echo -e "${YELLOW}Test 9: Update User Currency${NC}"
UPDATE_CURRENCY=$(curl -s -X PATCH "$BASE_URL/$USER_ID/currency" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "currencyCode": "JPY",
    "currencyName": "Japanese Yen"
  }')
echo "Response: $UPDATE_CURRENCY"
[[ $UPDATE_CURRENCY == *"JPY"* ]] && print_result 0 "Update user currency" || print_result 1 "Update user currency"
echo ""

# Test 10: Update user Firebase UID
echo -e "${YELLOW}Test 10: Update User Firebase UID${NC}"
UPDATE_FIREBASE=$(curl -s -X PATCH "$BASE_URL/$USER_ID/firebaseUID" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "firebaseUID": "new_firebase_uid_789"
  }')
echo "Response: $UPDATE_FIREBASE"
[[ $UPDATE_FIREBASE == *"new_firebase_uid_789"* ]] && print_result 0 "Update user Firebase UID" || print_result 1 "Update user Firebase UID"
echo ""

# Test 11: Validation - Missing mandatory field (currencyCode)
echo -e "${YELLOW}Test 11: Validation - Missing CurrencyCode${NC}"
VALIDATION_RESPONSE=$(curl -s -X POST "$BASE_URL" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "name": "Test User",
    "firebaseUID": "firebase_uid_test"
  }')
echo "Response: $VALIDATION_RESPONSE"
[[ $VALIDATION_RESPONSE == *"error"* ]] && print_result 0 "Validation - missing currencyCode" || print_result 1 "Validation - missing currencyCode"
echo ""

# Test 12: Delete user
echo -e "${YELLOW}Test 12: Delete User${NC}"
DELETE_RESPONSE=$(curl -s -X DELETE "$BASE_URL/$USER_ID2" \
  -H "Authorization: Bearer $JWT_TOKEN")
echo "Response: $DELETE_RESPONSE"
[[ $DELETE_RESPONSE == *"deleted successfully"* ]] && print_result 0 "Delete user" || print_result 1 "Delete user"
echo ""

# Test 13: Verify deletion
echo -e "${YELLOW}Test 13: Verify User Deletion${NC}"
VERIFY_RESPONSE=$(curl -s -X GET "$BASE_URL/$USER_ID2" \
  -H "Authorization: Bearer $JWT_TOKEN")
echo "Response: $VERIFY_RESPONSE"
[[ $VERIFY_RESPONSE == *"error"* ]] && print_result 0 "Verify user deletion" || print_result 1 "Verify user deletion"
echo ""

# Summary
echo "=========================================="
echo "Test Summary"
echo "=========================================="
echo -e "${GREEN}Passed: $TESTS_PASSED${NC}"
echo -e "${RED}Failed: $TESTS_FAILED${NC}"
echo "Total: $((TESTS_PASSED + TESTS_FAILED))"
echo "=========================================="

if [ $TESTS_FAILED -eq 0 ]; then
    exit 0
else
    exit 1
fi

