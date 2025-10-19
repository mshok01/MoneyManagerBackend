# Create Category API - Detailed Examples

## Table of Contents
1. [cURL Examples](#curl-examples)
2. [JavaScript/Fetch Examples](#javascriptfetch-examples)
3. [Python Examples](#python-examples)
4. [Go Examples](#go-examples)
5. [Postman Examples](#postman-examples)
6. [Real-World Scenarios](#real-world-scenarios)

## cURL Examples

### Example 1: Basic Expense Category
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Groceries",
    "categoryType": 0
  }'
```

**Response**:
```json
{
  "id": "cat_a1b2c3d4e5f6",
  "name": "Groceries",
  "description": "",
  "icon": "",
  "color": "",
  "categoryType": 0,
  "isDefault": false,
  "isActive": 1,
  "createdBy": "",
  "accessTo": null,
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "version": 1
}
```

### Example 2: Complete Category with All Fields
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Groceries",
    "description": "Food and groceries shopping",
    "icon": "🛒",
    "color": "#FF5733",
    "categoryType": 0,
    "isDefault": false,
    "createdBy": "user_001",
    "accessTo": ["user_001", "user_002"]
  }'
```

**Response**:
```json
{
  "id": "cat_x9y8z7w6v5u4",
  "name": "Groceries",
  "description": "Food and groceries shopping",
  "icon": "🛒",
  "color": "#FF5733",
  "categoryType": 0,
  "isDefault": false,
  "isActive": 1,
  "createdBy": "user_001",
  "accessTo": ["user_001", "user_002"],
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "version": 1
}
```

### Example 3: Income Category
```bash
curl -X POST http://localhost:8080/api/v1/categories \
  -H "Content-Type: application/json" \
  -H "X-API-Key: 60FDDA" \
  -d '{
    "name": "Salary",
    "description": "Monthly salary income",
    "icon": "💰",
    "color": "#27AE60",
    "categoryType": 1,
    "isDefault": true,
    "createdBy": "user_001",
    "accessTo": ["user_001"]
  }'
```

**Response**:
```json
{
  "id": "cat_m1n2o3p4q5r6",
  "name": "Salary",
  "description": "Monthly salary income",
  "icon": "💰",
  "color": "#27AE60",
  "categoryType": 1,
  "isDefault": true,
  "isActive": 1,
  "createdBy": "user_001",
  "accessTo": ["user_001"],
  "createdAt": 1697750400000,
  "updatedAt": 1697750400000,
  "version": 1
}
```

### Example 4: Using Query Parameter for API Key
```bash
curl -X POST "http://localhost:8080/api/v1/categories?api_key=60FDDA" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Entertainment",
    "categoryType": 0
  }'
```

## JavaScript/Fetch Examples

### Example 1: Basic Request
```javascript
const createCategory = async () => {
  const response = await fetch('http://localhost:8080/api/v1/categories', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-API-Key': '60FDDA'
    },
    body: JSON.stringify({
      name: 'Groceries',
      categoryType: 0
    })
  });

  const data = await response.json();
  console.log('Category created:', data);
  return data;
};
```

### Example 2: Complete Request with Error Handling
```javascript
const createCategory = async (categoryData) => {
  try {
    const response = await fetch('http://localhost:8080/api/v1/categories', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'X-API-Key': '60FDDA'
      },
      body: JSON.stringify(categoryData)
    });

    if (!response.ok) {
      const error = await response.json();
      throw new Error(error.error || error.message);
    }

    const category = await response.json();
    console.log('Category created successfully:', category);
    return category;
  } catch (error) {
    console.error('Error creating category:', error);
    throw error;
  }
};

// Usage
createCategory({
  name: 'Groceries',
  description: 'Food and groceries',
  icon: '🛒',
  color: '#FF5733',
  categoryType: 0,
  createdBy: 'user_001',
  accessTo: ['user_001']
});
```

### Example 3: Using Async/Await with Validation
```javascript
const createCategory = async (categoryData) => {
  // Validate required fields
  if (!categoryData.name) {
    throw new Error('Name is required');
  }
  if (categoryData.categoryType !== 0 && categoryData.categoryType !== 1) {
    throw new Error('CategoryType must be 0 or 1');
  }

  const response = await fetch('http://localhost:8080/api/v1/categories', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
      'X-API-Key': '60FDDA'
    },
    body: JSON.stringify(categoryData)
  });

  if (response.status === 201) {
    return await response.json();
  } else if (response.status === 401) {
    throw new Error('Invalid API key');
  } else if (response.status === 400) {
    const error = await response.json();
    throw new Error(error.error);
  } else {
    throw new Error('Failed to create category');
  }
};
```

## Python Examples

### Example 1: Basic Request
```python
import requests

response = requests.post(
  'http://localhost:8080/api/v1/categories',
  headers={
    'Content-Type': 'application/json',
    'X-API-Key': '60FDDA'
  },
  json={
    'name': 'Groceries',
    'categoryType': 0
  }
)

print(response.json())
```

### Example 2: Complete Request with Error Handling
```python
import requests
import json

def create_category(category_data):
    try:
        response = requests.post(
            'http://localhost:8080/api/v1/categories',
            headers={
                'Content-Type': 'application/json',
                'X-API-Key': '60FDDA'
            },
            json=category_data,
            timeout=5
        )
        
        if response.status_code == 201:
            return response.json()
        elif response.status_code == 401:
            raise Exception('Invalid API key')
        elif response.status_code == 400:
            error = response.json()
            raise Exception(error.get('error', 'Bad request'))
        else:
            raise Exception('Failed to create category')
    except requests.exceptions.RequestException as e:
        print(f'Request error: {e}')
        raise

# Usage
category = create_category({
    'name': 'Groceries',
    'description': 'Food and groceries',
    'icon': '🛒',
    'color': '#FF5733',
    'categoryType': 0,
    'createdBy': 'user_001',
    'accessTo': ['user_001']
})

print(json.dumps(category, indent=2))
```

## Go Examples

### Example 1: Basic Request
```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "io/ioutil"
    "net/http"
)

type CategoryRequest struct {
    Name         string   `json:"name"`
    CategoryType int      `json:"categoryType"`
}

func createCategory() {
    client := &http.Client{}
    
    data := CategoryRequest{
        Name:         "Groceries",
        CategoryType: 0,
    }
    
    jsonData, _ := json.Marshal(data)
    
    req, _ := http.NewRequest("POST", 
        "http://localhost:8080/api/v1/categories",
        bytes.NewBuffer(jsonData))
    
    req.Header.Add("Content-Type", "application/json")
    req.Header.Add("X-API-Key", "60FDDA")
    
    resp, _ := client.Do(req)
    defer resp.Body.Close()
    
    body, _ := ioutil.ReadAll(resp.Body)
    fmt.Println(string(body))
}
```

## Postman Examples

### Setup Instructions
1. Open Postman
2. Create new request
3. Set method to POST
4. Set URL to: `http://localhost:8080/api/v1/categories`
5. Go to Headers tab
6. Add headers:
   - Key: `Content-Type`, Value: `application/json`
   - Key: `X-API-Key`, Value: `60FDDA`
7. Go to Body tab
8. Select "raw" and "JSON"
9. Paste request body

### Postman Request Body
```json
{
  "name": "Groceries",
  "description": "Food and groceries shopping",
  "icon": "🛒",
  "color": "#FF5733",
  "categoryType": 0,
  "isDefault": false,
  "createdBy": "user_001",
  "accessTo": ["user_001", "user_002"]
}
```

## Real-World Scenarios

### Scenario 1: Create Multiple Categories for New User
```bash
#!/bin/bash

API_KEY="60FDDA"
BASE_URL="http://localhost:8080/api/v1/categories"
USER_ID="user_001"

# Create Groceries category
curl -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d "{\"name\": \"Groceries\", \"icon\": \"🛒\", \"color\": \"#FF5733\", \"categoryType\": 0, \"createdBy\": \"$USER_ID\", \"accessTo\": [\"$USER_ID\"]}"

# Create Utilities category
curl -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d "{\"name\": \"Utilities\", \"icon\": \"💡\", \"color\": \"#3498DB\", \"categoryType\": 0, \"createdBy\": \"$USER_ID\", \"accessTo\": [\"$USER_ID\"]}"

# Create Salary category
curl -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d "{\"name\": \"Salary\", \"icon\": \"💰\", \"color\": \"#27AE60\", \"categoryType\": 1, \"createdBy\": \"$USER_ID\", \"accessTo\": [\"$USER_ID\"]}"
```

### Scenario 2: Create Shared Family Categories
```bash
#!/bin/bash

API_KEY="60FDDA"
BASE_URL="http://localhost:8080/api/v1/categories"
FAMILY_MEMBERS=("user_001" "user_002" "user_003")

# Create shared category
curl -X POST $BASE_URL \
  -H "Content-Type: application/json" \
  -H "X-API-Key: $API_KEY" \
  -d '{
    "name": "Family Groceries",
    "description": "Shared family grocery expenses",
    "icon": "🛒",
    "color": "#FF5733",
    "categoryType": 0,
    "createdBy": "user_001",
    "accessTo": ["user_001", "user_002", "user_003"]
  }'
```

### Scenario 3: Batch Create Categories
```javascript
const categories = [
  { name: 'Groceries', icon: '🛒', color: '#FF5733', categoryType: 0 },
  { name: 'Utilities', icon: '💡', color: '#3498DB', categoryType: 0 },
  { name: 'Entertainment', icon: '🎬', color: '#9B59B6', categoryType: 0 },
  { name: 'Salary', icon: '💰', color: '#27AE60', categoryType: 1 },
  { name: 'Bonus', icon: '🎁', color: '#F39C12', categoryType: 1 }
];

const createCategories = async () => {
  const results = [];
  for (const category of categories) {
    try {
      const response = await fetch('http://localhost:8080/api/v1/categories', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-API-Key': '60FDDA'
        },
        body: JSON.stringify(category)
      });
      const data = await response.json();
      results.push(data);
    } catch (error) {
      console.error(`Failed to create ${category.name}:`, error);
    }
  }
  return results;
};
```

