#!/bin/bash

# CORS Testing Script
# Tests if CORS is properly configured for frontend integration

BASE_URL="http://localhost:8080"
FRONTEND_ORIGIN="http://localhost:5173"

echo "========================================="
echo "  CORS Configuration Test"
echo "========================================="
echo ""

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test 1: Preflight request (OPTIONS)
echo -e "${YELLOW}Test 1: Preflight Request (OPTIONS)${NC}"
echo "Testing: OPTIONS $BASE_URL/api/v1/auth/login"
echo "Origin: $FRONTEND_ORIGIN"
echo ""

RESPONSE=$(curl -X OPTIONS $BASE_URL/api/v1/auth/login \
  -H "Origin: $FRONTEND_ORIGIN" \
  -H "Access-Control-Request-Method: POST" \
  -H "Access-Control-Request-Headers: Content-Type" \
  -i -s)

echo "$RESPONSE"
echo ""

# Check if CORS headers are present
if echo "$RESPONSE" | grep -q "Access-Control-Allow-Origin"; then
    echo -e "${GREEN}✅ CORS headers found!${NC}"
else
    echo -e "${RED}❌ CORS headers NOT found!${NC}"
    echo -e "${RED}Make sure ALLOWED_ORIGINS is set in .env and server is restarted${NC}"
fi

echo ""
echo "========================================="
echo ""

# Test 2: Actual POST request with Origin header
echo -e "${YELLOW}Test 2: POST Request with Origin Header${NC}"
echo "Testing: POST $BASE_URL/api/v1/auth/login"
echo "Origin: $FRONTEND_ORIGIN"
echo ""

RESPONSE=$(curl -X POST $BASE_URL/api/v1/auth/login \
  -H "Origin: $FRONTEND_ORIGIN" \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"password123"}' \
  -i -s)

echo "$RESPONSE"
echo ""

if echo "$RESPONSE" | grep -q "Access-Control-Allow-Origin"; then
    echo -e "${GREEN}✅ CORS working on POST request!${NC}"
else
    echo -e "${RED}❌ CORS headers missing on POST request!${NC}"
fi

echo ""
echo "========================================="
echo ""

# Test 3: Check .env configuration
echo -e "${YELLOW}Test 3: Check .env Configuration${NC}"
echo ""

if [ -f ".env" ]; then
    echo "Checking .env file..."
    if grep -q "ALLOWED_ORIGINS" .env; then
        ALLOWED=$(grep "ALLOWED_ORIGINS" .env)
        echo -e "${GREEN}✅ Found: $ALLOWED${NC}"
        
        if echo "$ALLOWED" | grep -q "$FRONTEND_ORIGIN"; then
            echo -e "${GREEN}✅ Frontend origin ($FRONTEND_ORIGIN) is in ALLOWED_ORIGINS${NC}"
        else
            echo -e "${RED}❌ Frontend origin ($FRONTEND_ORIGIN) NOT in ALLOWED_ORIGINS${NC}"
            echo -e "${YELLOW}Add it to .env: ALLOWED_ORIGINS=$FRONTEND_ORIGIN${NC}"
        fi
    else
        echo -e "${RED}❌ ALLOWED_ORIGINS not found in .env${NC}"
        echo -e "${YELLOW}Add this line to .env:${NC}"
        echo "ALLOWED_ORIGINS=$FRONTEND_ORIGIN"
    fi
else
    echo -e "${RED}❌ .env file not found!${NC}"
fi

echo ""
echo "========================================="
echo ""

# Summary
echo -e "${YELLOW}Summary:${NC}"
echo ""
echo "If all tests pass:"
echo "  ✅ CORS is properly configured"
echo "  ✅ Frontend can make requests to backend"
echo ""
echo "If tests fail:"
echo "  1. Make sure .env has: ALLOWED_ORIGINS=$FRONTEND_ORIGIN"
echo "  2. Restart the server: go run main.go"
echo "  3. Run this test again"
echo ""
echo "For more help, see: docs/CORS_FIX.md"

