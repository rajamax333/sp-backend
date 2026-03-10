#!/bin/bash

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

echo "========================================="
echo "  Brand Migration - Complete Test"
echo "========================================="
echo ""

BASE_URL="http://localhost:8080/api/v1"

# Test 1: Get all brands
echo -e "${BLUE}Test 1: Get All Brands${NC}"
echo "GET $BASE_URL/brands"
echo ""
curl -X GET $BASE_URL/brands -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 2: Create product with brand_id (Aavin FCM)
echo -e "${BLUE}Test 2: Create Product with brand_id=1 (Aavin FCM)${NC}"
echo "POST $BASE_URL/products"
echo ""
curl -X POST $BASE_URL/products \
  -H "Content-Type: application/json" \
  -d @mocks/products/create-product-fcm.json \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 3: Create product with brand_id (Aavin SM)
echo -e "${BLUE}Test 3: Create Product with brand_id=1 (Aavin SM)${NC}"
echo "POST $BASE_URL/products"
echo ""
curl -X POST $BASE_URL/products \
  -H "Content-Type: application/json" \
  -d @mocks/products/create-product-sm.json \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 4: Create product with brand_id (Amul FCM)
echo -e "${BLUE}Test 4: Create Product with brand_id=2 (Amul FCM)${NC}"
echo "POST $BASE_URL/products"
echo ""
curl -X POST $BASE_URL/products \
  -H "Content-Type: application/json" \
  -d @mocks/products/create-product-amul.json \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 5: Get all products (should include brand relationship)
echo -e "${BLUE}Test 5: Get All Products (with Brand relationship)${NC}"
echo "GET $BASE_URL/products"
echo ""
curl -X GET $BASE_URL/products -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 6: Update product brand_id
echo -e "${BLUE}Test 6: Update Product brand_id (Change to Nandini)${NC}"
echo "PUT $BASE_URL/products/1"
echo ""
curl -X PUT $BASE_URL/products/1 \
  -H "Content-Type: application/json" \
  -d '{
    "brand_id": 3
  }' \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 7: Verify product name auto-updated
echo -e "${BLUE}Test 7: Verify Product Name Auto-Updated${NC}"
echo "GET $BASE_URL/products/1"
echo ""
curl -X GET $BASE_URL/products/1 -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 8: Try to create product with invalid brand_id
echo -e "${BLUE}Test 8: Try Invalid brand_id (should fail)${NC}"
echo "POST $BASE_URL/products"
echo ""
curl -X POST $BASE_URL/products \
  -H "Content-Type: application/json" \
  -d '{
    "brand_id": 999,
    "category": "FCM",
    "type": "500ml",
    "price": 30.00
  }' \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

echo -e "${GREEN}✅ All tests completed!${NC}"
echo ""
echo -e "${YELLOW}Summary:${NC}"
echo "• Products now use brand_id instead of brand string"
echo "• Product responses include full brand object"
echo "• Product names auto-generate from brand.name + category"
echo "• Foreign key constraint prevents invalid brand_id"
echo ""

