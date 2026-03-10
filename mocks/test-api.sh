#!/bin/bash

# API Testing Script for Signup and Login
# Make this file executable: chmod +x mocks/test-api.sh

BASE_URL="http://localhost:8080"

echo "========================================="
echo "  SP Shop BE - API Testing Script"
echo "========================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test 1: Signup - Create new user
echo -e "${YELLOW}Test 1: Signup - Create new user${NC}"
echo "POST $BASE_URL/api/v1/users"
echo "Request body: mocks/signup.json"
echo ""
curl -X POST $BASE_URL/api/v1/users \
  -H "Content-Type: application/json" \
  -d @mocks/signup.json \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 2: Signup - Create admin user
echo -e "${YELLOW}Test 2: Signup - Create admin user${NC}"
echo "POST $BASE_URL/api/v1/users"
echo "Request body: mocks/signup-admin.json"
echo ""
curl -X POST $BASE_URL/api/v1/users \
  -H "Content-Type: application/json" \
  -d @mocks/signup-admin.json \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 3: Login - Successful login
echo -e "${YELLOW}Test 3: Login - Successful login${NC}"
echo "POST $BASE_URL/api/v1/auth/login"
echo "Request body: mocks/login.json"
echo ""
curl -X POST $BASE_URL/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d @mocks/login.json \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 4: Login - Wrong password
echo -e "${YELLOW}Test 4: Login - Wrong password (should fail)${NC}"
echo "POST $BASE_URL/api/v1/auth/login"
echo "Request body: mocks/login-wrong-password.json"
echo ""
curl -X POST $BASE_URL/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d @mocks/login-wrong-password.json \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 5: Duplicate signup (should fail)
echo -e "${YELLOW}Test 5: Duplicate signup (should fail)${NC}"
echo "POST $BASE_URL/api/v1/users"
echo "Request body: mocks/signup.json (same as Test 1)"
echo ""
curl -X POST $BASE_URL/api/v1/users \
  -H "Content-Type: application/json" \
  -d @mocks/signup.json \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

echo -e "${GREEN}✅ All tests completed!${NC}"
echo ""
echo "To verify password hashes in database, run:"
echo "  go run cmd/check-users/main.go"

