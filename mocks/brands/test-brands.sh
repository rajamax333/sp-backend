#!/bin/bash

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

BASE_URL="http://localhost:8080/api/v1"

echo "========================================="
echo "  Brands API - Testing Script"
echo "========================================="
echo ""

# Test 1: Create Brand - Aavin
echo -e "${BLUE}Test 1: Create Brand - Aavin${NC}"
echo "POST $BASE_URL/brands"
echo ""
curl -X POST $BASE_URL/brands \
  -H "Content-Type: application/json" \
  -d @mocks/brands/create-brand-aavin.json \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 2: Create Brand - Amul
echo -e "${BLUE}Test 2: Create Brand - Amul${NC}"
echo "POST $BASE_URL/brands"
echo ""
curl -X POST $BASE_URL/brands \
  -H "Content-Type: application/json" \
  -d @mocks/brands/create-brand-amul.json \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 3: Create Brand - Nandini
echo -e "${BLUE}Test 3: Create Brand - Nandini${NC}"
echo "POST $BASE_URL/brands"
echo ""
curl -X POST $BASE_URL/brands \
  -H "Content-Type: application/json" \
  -d @mocks/brands/create-brand-nandini.json \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 4: Get All Brands
echo -e "${BLUE}Test 4: Get All Brands${NC}"
echo "GET $BASE_URL/brands"
echo ""
curl -X GET $BASE_URL/brands -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 5: Get Active Brands Only
echo -e "${BLUE}Test 5: Get Active Brands Only${NC}"
echo "GET $BASE_URL/brands?active=true"
echo ""
curl -X GET "$BASE_URL/brands?active=true" -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 6: Get Brand by ID
echo -e "${BLUE}Test 6: Get Brand by ID (ID=1)${NC}"
echo "GET $BASE_URL/brands/1"
echo ""
curl -X GET $BASE_URL/brands/1 -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 7: Update Brand
echo -e "${BLUE}Test 7: Update Brand (ID=1)${NC}"
echo "PUT $BASE_URL/brands/1"
echo ""
curl -X PUT $BASE_URL/brands/1 \
  -H "Content-Type: application/json" \
  -d @mocks/brands/update-brand.json \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 8: Soft Delete Brand
echo -e "${BLUE}Test 8: Soft Delete Brand (ID=3)${NC}"
echo "DELETE $BASE_URL/brands/3"
echo ""
curl -X DELETE $BASE_URL/brands/3 -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 9: Verify Soft Delete (should show is_active=false)
echo -e "${BLUE}Test 9: Verify Soft Delete - Get All Brands${NC}"
echo "GET $BASE_URL/brands"
echo ""
curl -X GET $BASE_URL/brands -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 10: Get Active Brands (should not include deleted brand)
echo -e "${BLUE}Test 10: Get Active Brands (should not include deleted)${NC}"
echo "GET $BASE_URL/brands?active=true"
echo ""
curl -X GET "$BASE_URL/brands?active=true" -s | jq '.'
echo ""
echo "========================================="
echo ""

echo -e "${GREEN}✅ All tests completed!${NC}"

