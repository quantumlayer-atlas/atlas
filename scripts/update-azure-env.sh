#!/bin/bash
# ATLAS Azure Environment Update Script
# Updates Container App environment variables without full redeployment
#
# Usage:
#   ./scripts/update-azure-env.sh
#
# Required environment variables:
#   RESOURCE_GROUP - Azure resource group name
#   API_APP_NAME - API container app name
#   UI_APP_NAME - UI container app name
#   TRUELAYER_CLIENT_ID - TrueLayer client ID
#   TRUELAYER_CLIENT_SECRET - TrueLayer client secret

set -e

# Colors
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

# Configuration
RESOURCE_GROUP="${RESOURCE_GROUP:-atlas-rg}"
API_APP_NAME="${API_APP_NAME:-atlas-api}"
UI_APP_NAME="${UI_APP_NAME:-atlas-ui}"

echo -e "${BLUE}=========================================="
echo "ATLAS Azure Environment Update"
echo -e "==========================================${NC}"
echo ""
echo "Resource Group: $RESOURCE_GROUP"
echo "API App: $API_APP_NAME"
echo "UI App: $UI_APP_NAME"
echo ""

# Get current API URL
echo -e "${BLUE}=== Getting API URL ===${NC}"
API_FQDN=$(az containerapp show \
  --name $API_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --query "properties.configuration.ingress.fqdn" -o tsv 2>/dev/null)

if [ -z "$API_FQDN" ]; then
    echo -e "${RED}ERROR: Could not get API FQDN. Check app name and resource group.${NC}"
    exit 1
fi

API_URL="https://$API_FQDN"
echo -e "API URL: ${GREEN}$API_URL${NC}"
echo ""

# Get UI URL
UI_FQDN=$(az containerapp show \
  --name $UI_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --query "properties.configuration.ingress.fqdn" -o tsv 2>/dev/null)

if [ -n "$UI_FQDN" ]; then
    echo -e "UI URL: ${GREEN}https://$UI_FQDN${NC}"
fi
echo ""

# Update API environment variables
echo -e "${BLUE}=== Updating API Environment ===${NC}"
echo "Setting:"
echo "  - AIASSIST_ENABLED=true"
echo "  - TRUELAYER_REDIRECT_URI=$API_URL/v1/truelayer/auth/callback"

az containerapp update \
  --name $API_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --set-env-vars \
    AIASSIST_ENABLED=true \
    TRUELAYER_REDIRECT_URI="$API_URL/v1/truelayer/auth/callback" \
  --output table

echo ""

# Update UI environment variables (requires rebuild for Next.js)
echo -e "${BLUE}=== UI Environment Note ===${NC}"
echo -e "${YELLOW}IMPORTANT: Next.js bakes NEXT_PUBLIC_* vars at build time.${NC}"
echo ""
echo "To update UI API URL, you need to rebuild the UI image:"
echo ""
echo -e "${GREEN}# Get your ACR login server${NC}"
echo "ACR_SERVER=\$(az acr list --resource-group $RESOURCE_GROUP --query '[0].loginServer' -o tsv)"
echo ""
echo -e "${GREEN}# Rebuild UI with correct API URL${NC}"
echo "docker build -t \$ACR_SERVER/atlas-ui:latest \\"
echo "  --build-arg NEXT_PUBLIC_API_BASE_URL=$API_URL \\"
echo "  ./ui"
echo ""
echo -e "${GREEN}# Push to ACR${NC}"
echo "az acr login --name \$(az acr list --resource-group $RESOURCE_GROUP --query '[0].name' -o tsv)"
echo "docker push \$ACR_SERVER/atlas-ui:latest"
echo ""
echo -e "${GREEN}# Update container app to pull new image${NC}"
echo "az containerapp update --name $UI_APP_NAME --resource-group $RESOURCE_GROUP --image \$ACR_SERVER/atlas-ui:latest"
echo ""

# Verification
echo -e "${BLUE}=== Verification Commands ===${NC}"
echo ""
echo "# Health check"
echo "curl -s $API_URL/health | jq"
echo ""
echo "# AI mode status"
echo "curl -s $API_URL/v1/admin/ai/mode | jq"
echo ""
echo "# Toggle AI on"
echo "curl -s -X POST $API_URL/v1/admin/ai/mode -H 'content-type: application/json' -d '{\"enabled\":true}' | jq"
echo ""
echo "# TrueLayer status"
echo "curl -s '$API_URL/v1/truelayer/status?customer_ref=cust_demo_001' | jq"
echo ""

echo -e "${GREEN}=========================================="
echo "Update Complete!"
echo -e "==========================================${NC}"
echo ""
echo -e "${YELLOW}Don't forget to add this redirect URI to TrueLayer Console:${NC}"
echo -e "${GREEN}$API_URL/v1/truelayer/auth/callback${NC}"
