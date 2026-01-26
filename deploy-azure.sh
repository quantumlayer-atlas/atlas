#!/bin/bash
# ATLAS Azure Container Apps Deployment Script
# See docs/azure-container-apps.md for details

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}=========================================="
echo "ATLAS Azure Container Apps Deployment"
echo -e "==========================================${NC}"

# Configuration - customize these or set as environment variables
RESOURCE_GROUP="${RESOURCE_GROUP:-atlas-rg}"
LOCATION="${LOCATION:-uksouth}"
ACR_NAME="${ACR_NAME:-atlasacr$(date +%s)}"
ENVIRONMENT="${ENVIRONMENT:-atlas-env}"
API_APP_NAME="${API_APP_NAME:-atlas-api}"
UI_APP_NAME="${UI_APP_NAME:-atlas-ui}"

# TrueLayer credentials - must be set
if [ -z "$TRUELAYER_CLIENT_ID" ] || [ -z "$TRUELAYER_CLIENT_SECRET" ]; then
    echo -e "${RED}ERROR: TRUELAYER_CLIENT_ID and TRUELAYER_CLIENT_SECRET must be set${NC}"
    echo "Example:"
    echo "  export TRUELAYER_CLIENT_ID=sandbox-your-client-id"
    echo "  export TRUELAYER_CLIENT_SECRET=your-secret"
    echo "  ./deploy-azure.sh"
    exit 1
fi

echo ""
echo "Configuration:"
echo "  Resource Group: $RESOURCE_GROUP"
echo "  Location: $LOCATION"
echo "  ACR Name: $ACR_NAME"
echo "  TrueLayer Client ID: ${TRUELAYER_CLIENT_ID:0:20}..."
echo ""

# Check Azure CLI is logged in
if ! az account show &> /dev/null; then
    echo -e "${YELLOW}Not logged in to Azure. Running 'az login'...${NC}"
    az login
fi

echo -e "${GREEN}=== Step 1: Creating Resource Group ===${NC}"
az group create --name $RESOURCE_GROUP --location $LOCATION --output table

echo -e "${GREEN}=== Step 2: Creating Container Registry ===${NC}"
az acr create \
  --resource-group $RESOURCE_GROUP \
  --name $ACR_NAME \
  --sku Basic \
  --admin-enabled true \
  --output table

ACR_LOGIN_SERVER=$(az acr show --name $ACR_NAME --query loginServer -o tsv)
ACR_USERNAME=$(az acr credential show --name $ACR_NAME --query username -o tsv)
ACR_PASSWORD=$(az acr credential show --name $ACR_NAME --query "passwords[0].value" -o tsv)

echo -e "${GREEN}=== Step 3: Logging into ACR ===${NC}"
az acr login --name $ACR_NAME

echo -e "${GREEN}=== Step 4: Building and Pushing API Image ===${NC}"
docker build -t $ACR_LOGIN_SERVER/atlas-api:latest .
docker push $ACR_LOGIN_SERVER/atlas-api:latest

echo -e "${GREEN}=== Step 5: Building and Pushing UI Image (placeholder) ===${NC}"
docker build -t $ACR_LOGIN_SERVER/atlas-ui:latest \
  --build-arg NEXT_PUBLIC_API_BASE_URL=http://placeholder \
  ./ui
docker push $ACR_LOGIN_SERVER/atlas-ui:latest

echo -e "${GREEN}=== Step 6: Creating Container Apps Environment ===${NC}"
az containerapp env create \
  --name $ENVIRONMENT \
  --resource-group $RESOURCE_GROUP \
  --location $LOCATION \
  --output table

echo -e "${GREEN}=== Step 7: Deploying API ===${NC}"
az containerapp create \
  --name $API_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --environment $ENVIRONMENT \
  --image $ACR_LOGIN_SERVER/atlas-api:latest \
  --registry-server $ACR_LOGIN_SERVER \
  --registry-username $ACR_USERNAME \
  --registry-password $ACR_PASSWORD \
  --target-port 8080 \
  --ingress external \
  --min-replicas 1 \
  --max-replicas 3 \
  --env-vars \
    ATLAS_PORT=8080 \
    ATLAS_ENV=production \
    USE_TRUELAYER=true \
    TRUELAYER_CLIENT_ID=$TRUELAYER_CLIENT_ID \
    TRUELAYER_CLIENT_SECRET=$TRUELAYER_CLIENT_SECRET \
    TRUELAYER_ENV=sandbox \
    TRUELAYER_AUTH_URL=https://auth.truelayer-sandbox.com \
    TRUELAYER_API_URL=https://api.truelayer-sandbox.com \
    "TRUELAYER_SCOPES=accounts balance transactions" \
  --output table

API_URL=$(az containerapp show \
  --name $API_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --query "properties.configuration.ingress.fqdn" -o tsv)

echo -e "${GREEN}API URL: https://$API_URL${NC}"

echo -e "${GREEN}=== Step 8: Updating API with Redirect URI ===${NC}"
az containerapp update \
  --name $API_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --set-env-vars TRUELAYER_REDIRECT_URI=https://$API_URL/v1/truelayer/auth/callback \
  --output table

echo -e "${GREEN}=== Step 9: Rebuilding UI with API URL ===${NC}"
docker build -t $ACR_LOGIN_SERVER/atlas-ui:latest \
  --build-arg NEXT_PUBLIC_API_BASE_URL=https://$API_URL \
  ./ui
docker push $ACR_LOGIN_SERVER/atlas-ui:latest

echo -e "${GREEN}=== Step 10: Deploying UI ===${NC}"
az containerapp create \
  --name $UI_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --environment $ENVIRONMENT \
  --image $ACR_LOGIN_SERVER/atlas-ui:latest \
  --registry-server $ACR_LOGIN_SERVER \
  --registry-username $ACR_USERNAME \
  --registry-password $ACR_PASSWORD \
  --target-port 3000 \
  --ingress external \
  --min-replicas 1 \
  --max-replicas 3 \
  --env-vars \
    NODE_ENV=production \
    NEXT_PUBLIC_API_BASE_URL=https://$API_URL \
  --output table

UI_URL=$(az containerapp show \
  --name $UI_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --query "properties.configuration.ingress.fqdn" -o tsv)

echo -e "${GREEN}=== Step 11: Updating API with Frontend URL ===${NC}"
az containerapp update \
  --name $API_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --set-env-vars FRONTEND_URL=https://$UI_URL \
  --output table

echo ""
echo -e "${GREEN}=========================================="
echo "Deployment Complete!"
echo -e "==========================================${NC}"
echo ""
echo -e "API: ${GREEN}https://$API_URL${NC}"
echo -e "UI:  ${GREEN}https://$UI_URL${NC}"
echo ""
echo -e "${YELLOW}IMPORTANT: Add this redirect URI to TrueLayer Console:${NC}"
echo -e "${GREEN}https://$API_URL/v1/truelayer/auth/callback${NC}"
echo ""
echo "Note: Changes to TrueLayer redirect URIs may take up to 15 minutes to propagate."
echo ""
echo -e "${GREEN}==========================================${NC}"

# Verify deployment
echo ""
echo "Verifying deployment..."
sleep 5

echo -n "API Health: "
if curl -sf "https://$API_URL/health" > /dev/null; then
    echo -e "${GREEN}OK${NC}"
else
    echo -e "${RED}FAILED${NC}"
fi

echo -n "UI Response: "
if curl -sf "https://$UI_URL" > /dev/null; then
    echo -e "${GREEN}OK${NC}"
else
    echo -e "${RED}FAILED${NC}"
fi
