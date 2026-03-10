#!/bin/bash

# Products API Testing Script
# Make this file executable: chmod +x mocks/products/test-products.sh

BASE_URL="http://localhost:8080"

echo "========================================="
echo "  Products API - Testing Script"
echo "========================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test 1: Create Product - Aavin FCM 500ml
echo -e "${YELLOW}Test 1: Create Product - Aavin FCM 500ml${NC}"
echo "POST $BASE_URL/api/v1/products"
echo ""
curl -X POST $BASE_URL/api/v1/products \
  -H "Content-Type: application/json" \
  -d @mocks/products/create-product-fcm.json \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 2: Create Product - Aavin SM 1L
echo -e "${YELLOW}Test 2: Create Product - Aavin SM 1L${NC}"
echo "POST $BASE_URL/api/v1/products"
echo ""
curl -X POST $BASE_URL/api/v1/products \
  -H "Content-Type: application/json" \
  -d @mocks/products/create-product-sm.json \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 3: Create Product - Amul Gold 1L
echo -e "${YELLOW}Test 3: Create Product - Amul Gold 1L${NC}"
echo "POST $BASE_URL/api/v1/products"
echo ""
curl -X POST $BASE_URL/api/v1/products \
  -H "Content-Type: application/json" \
  -d @mocks/products/create-product-amul.json \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 4: Get All Products
echo -e "${YELLOW}Test 4: Get All Products${NC}"
echo "GET $BASE_URL/api/v1/products"
echo ""
curl -X GET $BASE_URL/api/v1/products \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 5: Get Products by Brand (Aavin)
echo -e "${YELLOW}Test 5: Get Products by Brand - Aavin${NC}"
echo "GET $BASE_URL/api/v1/products?brand=Aavin"
echo ""
curl -X GET "$BASE_URL/api/v1/products?brand=Aavin" \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 6: Get Products by Category (FCM)
echo -e "${YELLOW}Test 6: Get Products by Category - FCM${NC}"
echo "GET $BASE_URL/api/v1/products?category=FCM"
echo ""
curl -X GET "$BASE_URL/api/v1/products?category=FCM" \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 7: Get Product by ID
echo -e "${YELLOW}Test 7: Get Product by ID (ID=1)${NC}"
echo "GET $BASE_URL/api/v1/products/1"
echo ""
curl -X GET $BASE_URL/api/v1/products/1 \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 8: Update Product
echo -e "${YELLOW}Test 8: Update Product (ID=1)${NC}"
echo "PUT $BASE_URL/api/v1/products/1"
echo "Request body: mocks/products/update-price.json"
echo ""
curl -X PUT $BASE_URL/api/v1/products/1 \
  -H "Content-Type: application/json" \
  -d @mocks/products/update-price.json \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 9: Get Updated Product
echo -e "${YELLOW}Test 9: Verify Update - Get Product by ID (ID=1)${NC}"
echo "GET $BASE_URL/api/v1/products/1"
echo ""
curl -X GET $BASE_URL/api/v1/products/1 \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

# Test 10: Get Non-existent Product (should fail)
echo -e "${YELLOW}Test 10: Get Non-existent Product (should fail)${NC}"
echo "GET $BASE_URL/api/v1/products/9999"
echo ""
curl -X GET $BASE_URL/api/v1/products/9999 \
  -w "\nHTTP Status: %{http_code}\n" \
  -s | jq '.'
echo ""
echo "========================================="
echo ""

echo -e "${GREEN}✅ All product tests completed!${NC}"
echo ""
echo "Note: Delete test is not included to preserve data."
echo "To delete a product manually:"
echo "  curl -X DELETE $BASE_URL/api/v1/products/{id}"

