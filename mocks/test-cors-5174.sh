#!/bin/bash

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo "========================================="
echo "  CORS Configuration Test - Port 5174"
echo "========================================="
echo ""

# Test 1: OPTIONS preflight request from port 5174
echo -e "${BLUE}Test 1: OPTIONS Preflight Request (Port 5174)${NC}"
echo "Testing: http://localhost:5174 → http://localhost:8080/api/v1/brands"
echo ""

RESPONSE=$(curl -X OPTIONS http://localhost:8080/api/v1/brands \
  -H "Origin: http://localhost:5174" \
  -H "Access-Control-Request-Method: POST" \
  -H "Access-Control-Request-Headers: Content-Type" \
  -i -s)

echo "$RESPONSE"
echo ""

# Check if Access-Control-Allow-Origin header is present
if echo "$RESPONSE" | grep -q "Access-Control-Allow-Origin: http://localhost:5174"; then
    echo -e "${GREEN}✅ CORS is configured correctly for port 5174!${NC}"
else
    echo -e "${RED}❌ CORS is NOT configured for port 5174!${NC}"
    echo -e "${RED}Please restart the server after updating .env${NC}"
fi

echo ""
echo "========================================="
echo ""

# Test 2: Actual POST request from port 5174
echo -e "${BLUE}Test 2: Actual POST Request (Port 5174)${NC}"
echo "Testing: Create brand from port 5174"
echo ""

RESPONSE=$(curl -X POST http://localhost:8080/api/v1/brands \
  -H "Origin: http://localhost:5174" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Brand CORS",
    "description": "Testing CORS from port 5174"
  }' \
  -i -s)

echo "$RESPONSE"
echo ""

if echo "$RESPONSE" | grep -q "Access-Control-Allow-Origin: http://localhost:5174"; then
    echo -e "${GREEN}✅ POST request CORS working for port 5174!${NC}"
else
    echo -e "${RED}❌ POST request CORS NOT working for port 5174!${NC}"
fi

echo ""
echo "========================================="
echo ""

# Test 3: Test port 5173 (old port)
echo -e "${BLUE}Test 3: OPTIONS Preflight Request (Port 5173 - Old)${NC}"
echo "Testing: http://localhost:5173 → http://localhost:8080/api/v1/brands"
echo ""

RESPONSE=$(curl -X OPTIONS http://localhost:8080/api/v1/brands \
  -H "Origin: http://localhost:5173" \
  -H "Access-Control-Request-Method: POST" \
  -H "Access-Control-Request-Headers: Content-Type" \
  -i -s)

if echo "$RESPONSE" | grep -q "Access-Control-Allow-Origin: http://localhost:5173"; then
    echo -e "${GREEN}✅ CORS also works for port 5173 (backward compatible)${NC}"
else
    echo -e "${RED}❌ CORS NOT configured for port 5173${NC}"
fi

echo ""
echo "========================================="
echo ""

echo -e "${BLUE}Summary:${NC}"
echo "• Frontend Port 5174: Should be ✅"
echo "• Frontend Port 5173: Should be ✅ (backward compatible)"
echo ""
echo -e "${RED}⚠️  If tests fail, restart the server:${NC}"
echo "   1. Stop server (Ctrl+C)"
echo "   2. Run: go run main.go"
echo ""

