#!/bin/bash

# Test script for Category API

BASE_URL="http://localhost:8080/api/v1"

echo "Testing Category API..."
echo ""

# Test 1: Ping endpoint
echo "Test 1: Ping endpoint"
curl -X GET "$BASE_URL/categories/ping"
echo ""
echo ""

# Test 2: Create category with all fields
echo "Test 2: Create category with all fields"
curl -X POST "$BASE_URL/categories" \
  -H "Content-Type: application/json" \
  -d '{
    "id": "cat_001",
    "name": "Food & Dining",
    "description": "Groceries, restaurants, takeout",
    "icon": "restaurant",
    "color": "red",
    "isDefault": false,
    "categoryType": 1,
    "accessTo": ["user1", "user2"]
  }'
echo ""
echo ""

# Test 3: Create category with minimal fields
echo "Test 3: Create category with minimal fields (auto-generate ID)"
curl -X POST "$BASE_URL/categories" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Transportation",
    "description": "Car, gas, public transport",
    "icon": "directions_car",
    "color": "blue",
    "isDefault": false,
    "categoryType": 1,
    "accessTo": []
  }'
echo ""
echo ""

# Test 4: Missing required field (should fail)
echo "Test 4: Missing required field - Name (should fail)"
curl -X POST "$BASE_URL/categories" \
  -H "Content-Type: application/json" \
  -d '{
    "icon": "restaurant",
    "color": "red",
    "isDefault": false,
    "categoryType": 1,
    "accessTo": []
  }'
echo ""
echo ""

# Test 5: Missing required field (should fail)
echo "Test 5: Missing required field - Icon (should fail)"
curl -X POST "$BASE_URL/categories" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Entertainment",
    "color": "purple",
    "isDefault": false,
    "categoryType": 1,
    "accessTo": []
  }'
echo ""

