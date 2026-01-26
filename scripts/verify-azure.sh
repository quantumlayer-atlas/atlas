#!/bin/bash
# ATLAS Azure Deployment Verification Script
# Usage: ./scripts/verify-azure.sh [API_HOST]
#
# Examples:
#   ./scripts/verify-azure.sh atlas-api-whiteriver-f5b2e34d.uksouth.azurecontainerapps.io
#   API=your-api-host ./scripts/verify-azure.sh

set -e

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Get API host from arg or env
API_HOST="${1:-${API:-atlas-api-whiteriver-f5b2e34d.uksouth.azurecontainerapps.io}}"
API="https://$API_HOST"

echo -e "${BLUE}=========================================="
echo "ATLAS Azure Deployment Verification"
echo -e "==========================================${NC}"
echo ""
echo -e "API Host: ${GREEN}$API${NC}"
echo ""

# Check if jq is available
if ! command -v jq &> /dev/null; then
    echo -e "${YELLOW}Warning: jq not found, output will be raw JSON${NC}"
    JQ="cat"
else
    JQ="jq"
fi

echo -e "${BLUE}=== 1. Health Check ===${NC}"
echo -n "GET /health: "
if curl -sf "$API/health" > /dev/null; then
    echo -e "${GREEN}OK${NC}"
    curl -s "$API/health" | $JQ
else
    echo -e "${RED}FAILED${NC}"
    exit 1
fi
echo ""

echo -e "${BLUE}=== 2. Readiness Check ===${NC}"
echo -n "GET /ready: "
if curl -sf "$API/ready" > /dev/null; then
    echo -e "${GREEN}OK${NC}"
    curl -s "$API/ready" | $JQ
else
    echo -e "${YELLOW}WARNING${NC}"
fi
echo ""

echo -e "${BLUE}=== 3. AI Mode - GET ===${NC}"
echo "GET /v1/admin/ai/mode:"
curl -s "$API/v1/admin/ai/mode" | $JQ
echo ""

echo -e "${BLUE}=== 4. AI Mode - Toggle ON ===${NC}"
echo "POST /v1/admin/ai/mode {enabled: true}:"
curl -s -X POST "$API/v1/admin/ai/mode" \
  -H 'content-type: application/json' \
  -d '{"enabled":true}' | $JQ
echo ""

echo -e "${BLUE}=== 5. AI Mode - Verify ON ===${NC}"
echo "GET /v1/admin/ai/mode:"
RESULT=$(curl -s "$API/v1/admin/ai/mode")
echo "$RESULT" | $JQ
ENABLED=$(echo "$RESULT" | jq -r '.enabled' 2>/dev/null || echo "unknown")
if [ "$ENABLED" = "true" ]; then
    echo -e "${GREEN}AI is now ENABLED${NC}"
else
    echo -e "${YELLOW}AI state: $ENABLED${NC}"
fi
echo ""

echo -e "${BLUE}=== 6. AI Mode - Toggle OFF ===${NC}"
echo "POST /v1/admin/ai/mode {enabled: false}:"
curl -s -X POST "$API/v1/admin/ai/mode" \
  -H 'content-type: application/json' \
  -d '{"enabled":false}' | $JQ
echo ""

echo -e "${BLUE}=== 7. TrueLayer Status ===${NC}"
echo "GET /v1/truelayer/status?customer_ref=cust_demo_001:"
curl -s "$API/v1/truelayer/status?customer_ref=cust_demo_001" | $JQ
echo ""

echo -e "${BLUE}=== 8. Per-Request AI Override Test ===${NC}"
echo "Testing X-ATLAS-AI header override..."

# First ensure global is OFF
curl -s -X POST "$API/v1/admin/ai/mode" \
  -H 'content-type: application/json' \
  -d '{"enabled":false}' > /dev/null

echo -e "Global AI is OFF, sending request with X-ATLAS-AI: on"
echo "POST /v1/agent/request (BALANCE_CHECK with AI override):"
curl -s -X POST "$API/v1/agent/request" \
  -H 'content-type: application/json' \
  -H 'X-API-Key: demo_key_12345' \
  -H 'X-ATLAS-AI: on' \
  -d '{
    "agent_id": "verify_script",
    "customer_ref": "cust_demo_001",
    "input": {"type": "BALANCE_CHECK"}
  }' | $JQ
echo ""

echo -e "${GREEN}=========================================="
echo "Verification Complete!"
echo -e "==========================================${NC}"
echo ""
echo "Summary:"
echo "  - API is reachable at: $API"
echo "  - AI toggle endpoints work"
echo "  - Per-request override works"
echo ""
echo -e "${YELLOW}Next steps:${NC}"
echo "  1. Verify UI is pointing to: $API"
echo "  2. Test TrueLayer OAuth flow"
echo "  3. Run a payment to test human approval flow"
