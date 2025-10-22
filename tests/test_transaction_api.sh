#!/bin/bash

# Transaction API Test Script
# Tests all 8 transaction endpoints
# NOTE: All transaction endpoints now require JWT authentication (Bearer token)
# instead of API Key authentication

BASE_URL="http://localhost:8080/api/v1"

# To get a JWT token, you need to:
# 1. Authenticate with Firebase to get an ID token
# 2. Pass the ID token as Bearer token in Authorization header
#
# For testing, you can get a token from the client app or use Firebase CLI:
# firebase auth:export tokens.json --project=your-project-id
#
# Then use: JWT_TOKEN="your-firebase-id-token"
JWT_TOKEN="${JWT_TOKEN:-}"

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test counter
TESTS_PASSED=0
TESTS_FAILED=0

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

# Helper function to make API calls with JWT authentication
api_call() {
    local method=$1
    local endpoint=$2
    local data=$3

    if [ -z "$data" ]; then
        curl -s -X "$method" "$BASE_URL$endpoint" \
          -H "Content-Type: application/json" \
          -H "Authorization: Bearer $JWT_TOKEN"
    else
        curl -s -X "$method" "$BASE_URL$endpoint" \
          -H "Content-Type: application/json" \
          -H "Authorization: Bearer $JWT_TOKEN" \
          -d "$data"
    fi
}

echo "=========================================="
echo "Transaction API Tests"
echo "=========================================="

# Check if JWT token is provided
if [ -z "$JWT_TOKEN" ]; then
    echo -e "${RED}ERROR: JWT_TOKEN environment variable is not set${NC}"
    echo "Please set JWT_TOKEN to a valid Firebase ID token"
    echo "Example: export JWT_TOKEN='your-firebase-id-token'"
    exit 1
fi

# Test 1: Add Transaction with mandatory fields
echo -e "\n${YELLOW}Test 1: Add Transaction (Mandatory Fields)${NC}"
RESPONSE=$(curl -s -X POST "$BASE_URL/transactions" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -d '{
    "categoryId": "cat_001",
    "paymentSourceId": "ps_001",
    "amount": 100.50,
    "type": "expense",
    "createdBy": "user_001"
  }')

TRANSACTION_ID=$(echo $RESPONSE | grep -o '"id":"[^"]*' | cut -d'"' -f4)
if [ ! -z "$TRANSACTION_ID" ]; then
    print_result 0 "Add transaction with mandatory fields"
    echo "  Transaction ID: $TRANSACTION_ID"
else
    print_result 1 "Add transaction with mandatory fields"
    echo "  Response: $RESPONSE"
fi

# Test 2: Add Transaction with optional fields
echo -e "\n${YELLOW}Test 2: Add Transaction (With Optional Fields)${NC}"
RESPONSE=$(api_call POST "/transactions" '{
    "accountId": "acc_001",
    "categoryId": "cat_002",
    "paymentSourceId": "ps_002",
    "amount": 250.75,
    "description": "Grocery shopping",
    "type": "expense",
    "transactionDate": 1697000000000,
    "isActive": 1,
    "createdBy": "user_002"
  }')

TRANSACTION_ID_2=$(echo $RESPONSE | grep -o '"id":"[^"]*' | cut -d'"' -f4)
if [ ! -z "$TRANSACTION_ID_2" ]; then
    print_result 0 "Add transaction with optional fields"
    echo "  Transaction ID: $TRANSACTION_ID_2"
else
    print_result 1 "Add transaction with optional fields"
    echo "  Response: $RESPONSE"
fi

# Test 3: Add Transaction - Missing mandatory field (categoryId)
echo -e "\n${YELLOW}Test 3: Add Transaction - Missing CategoryID (Should Fail)${NC}"
RESPONSE=$(api_call POST "/transactions" '{
    "paymentSourceId": "ps_001",
    "amount": 100,
    "type": "expense",
    "createdBy": "user_001"
  }')

if echo $RESPONSE | grep -q "CategoryID is required"; then
    print_result 0 "Validation: CategoryID is required"
else
    print_result 1 "Validation: CategoryID is required"
fi

# Test 4: Add Transaction - Missing mandatory field (amount)
echo -e "\n${YELLOW}Test 4: Add Transaction - Missing Amount (Should Fail)${NC}"
RESPONSE=$(api_call POST "/transactions" '{
    "categoryId": "cat_001",
    "paymentSourceId": "ps_001",
    "type": "expense",
    "createdBy": "user_001"
  }')

if echo $RESPONSE | grep -q "Amount must be greater than 0"; then
    print_result 0 "Validation: Amount must be > 0"
else
    print_result 1 "Validation: Amount must be > 0"
fi

# Test 5: Update Transaction (Full Update)
echo -e "\n${YELLOW}Test 5: Update Transaction (Full Update)${NC}"
RESPONSE=$(api_call PUT "/transactions/$TRANSACTION_ID" '{
    "createdBy": "user_001",
    "categoryId": "cat_003",
    "amount": 150.00,
    "description": "Updated transaction"
  }')

if echo $RESPONSE | grep -q '"categoryId":"cat_003"'; then
    print_result 0 "Update transaction (full update)"
else
    print_result 1 "Update transaction (full update)"
fi

# Test 6: Update Category ID
echo -e "\n${YELLOW}Test 6: Update Category ID${NC}"
RESPONSE=$(api_call PATCH "/transactions/$TRANSACTION_ID/categoryId" '{
    "createdBy": "user_001",
    "categoryId": "cat_004"
  }')

if echo $RESPONSE | grep -q '"categoryId":"cat_004"'; then
    print_result 0 "Update category ID"
else
    print_result 1 "Update category ID"
fi

# Test 7: Update Amount
echo -e "\n${YELLOW}Test 7: Update Amount${NC}"
RESPONSE=$(api_call PATCH "/transactions/$TRANSACTION_ID/amount" '{
    "createdBy": "user_001",
    "amount": 200.00
  }')

if echo $RESPONSE | grep -q '"amount":200'; then
    print_result 0 "Update amount"
else
    print_result 1 "Update amount"
fi

# Test 8: Update Description
echo -e "\n${YELLOW}Test 8: Update Description${NC}"
RESPONSE=$(api_call PATCH "/transactions/$TRANSACTION_ID/description" '{
    "createdBy": "user_001",
    "description": "New description"
  }')

if echo $RESPONSE | grep -q '"description":"New description"'; then
    print_result 0 "Update description"
else
    print_result 1 "Update description"
fi

# Test 9: Update Type
echo -e "\n${YELLOW}Test 9: Update Type${NC}"
RESPONSE=$(api_call PATCH "/transactions/$TRANSACTION_ID/type" '{
    "createdBy": "user_001",
    "type": "income"
  }')

if echo $RESPONSE | grep -q '"type":"income"'; then
    print_result 0 "Update type"
else
    print_result 1 "Update type"
fi

# Test 10: Update Transaction Date
echo -e "\n${YELLOW}Test 10: Update Transaction Date${NC}"
RESPONSE=$(api_call PATCH "/transactions/$TRANSACTION_ID/transactionDate" '{
    "createdBy": "user_001",
    "transactionDate": 1698000000000
  }')

if echo $RESPONSE | grep -q '"transactionDate":1698000000000'; then
    print_result 0 "Update transaction date"
else
    print_result 1 "Update transaction date"
fi

# Test 11: Authorization Check - Update with wrong user
echo -e "\n${YELLOW}Test 11: Authorization Check - Update with Wrong User${NC}"
RESPONSE=$(api_call PATCH "/transactions/$TRANSACTION_ID/amount" '{
    "createdBy": "user_999",
    "amount": 500.00
  }')

if echo $RESPONSE | grep -q "user does not have permission"; then
    print_result 0 "Authorization check: Prevent unauthorized update"
else
    print_result 1 "Authorization check: Prevent unauthorized update"
fi

# Test 12: Delete Transaction
echo -e "\n${YELLOW}Test 12: Delete Transaction${NC}"
RESPONSE=$(api_call DELETE "/transactions/$TRANSACTION_ID" '{
    "createdBy": "user_001"
  }')

if echo $RESPONSE | grep -q "Transaction deleted successfully"; then
    print_result 0 "Delete transaction"
else
    print_result 1 "Delete transaction"
fi

# Test 13: Verify Transaction is Deleted
echo -e "\n${YELLOW}Test 13: Verify Transaction is Deleted${NC}"
RESPONSE=$(api_call PATCH "/transactions/$TRANSACTION_ID/amount" '{
    "createdBy": "user_001",
    "amount": 100.00
  }')

if echo $RESPONSE | grep -q "error"; then
    print_result 0 "Verify transaction is deleted"
else
    print_result 1 "Verify transaction is deleted"
fi

# Summary
echo -e "\n=========================================="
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

