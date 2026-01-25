# Azure Container Apps Deployment

This guide deploys ATLAS (API + UI) to Azure Container Apps with stable HTTPS endpoints.

## Prerequisites

- [Azure CLI](https://docs.microsoft.com/en-us/cli/azure/install-azure-cli) installed
- Docker installed and running
- Azure subscription with permissions to create resources

## Overview

| Component | Azure Resource | Port | URL |
|-----------|---------------|------|-----|
| API | Container App | 8080 | `https://<api-app>.<region>.azurecontainerapps.io` |
| UI | Container App | 3000 | `https://<ui-app>.<region>.azurecontainerapps.io` |

## Step 1: Login and Set Variables

```bash
# Login to Azure
az login

# Set variables (customize these)
RESOURCE_GROUP="atlas-rg"
LOCATION="uksouth"
ACR_NAME="atlasacr$(date +%s)"  # Must be globally unique
ENVIRONMENT="atlas-env"
API_APP_NAME="atlas-api"
UI_APP_NAME="atlas-ui"
```

## Step 2: Create Resource Group

```bash
az group create \
  --name $RESOURCE_GROUP \
  --location $LOCATION
```

## Step 3: Create Azure Container Registry

```bash
# Create ACR
az acr create \
  --resource-group $RESOURCE_GROUP \
  --name $ACR_NAME \
  --sku Basic \
  --admin-enabled true

# Get ACR credentials
ACR_LOGIN_SERVER=$(az acr show --name $ACR_NAME --query loginServer -o tsv)
ACR_USERNAME=$(az acr credential show --name $ACR_NAME --query username -o tsv)
ACR_PASSWORD=$(az acr credential show --name $ACR_NAME --query "passwords[0].value" -o tsv)

# Login to ACR
az acr login --name $ACR_NAME
```

## Step 4: Build and Push Images

```bash
# Build and push API image
docker build -t $ACR_LOGIN_SERVER/atlas-api:latest .
docker push $ACR_LOGIN_SERVER/atlas-api:latest

# Build and push UI image (with placeholder API URL, will be updated)
docker build -t $ACR_LOGIN_SERVER/atlas-ui:latest \
  --build-arg NEXT_PUBLIC_API_BASE_URL=http://placeholder \
  ./ui
docker push $ACR_LOGIN_SERVER/atlas-ui:latest
```

## Step 5: Create Container Apps Environment

```bash
az containerapp env create \
  --name $ENVIRONMENT \
  --resource-group $RESOURCE_GROUP \
  --location $LOCATION
```

## Step 6: Deploy API Container App

```bash
# Get your TrueLayer credentials
TRUELAYER_CLIENT_ID="sandbox-your-client-id"
TRUELAYER_CLIENT_SECRET="your-client-secret"

# Deploy API (we'll update redirect URI after getting the URL)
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
    TRUELAYER_ENV=sandbox \
    TRUELAYER_AUTH_URL=https://auth.truelayer-sandbox.com \
    TRUELAYER_API_URL=https://api.truelayer-sandbox.com \
    TRUELAYER_SCOPES="accounts balance transactions" \
  --secrets \
    truelayer-secret=$TRUELAYER_CLIENT_SECRET \
  --env-vars \
    TRUELAYER_CLIENT_SECRET=secretref:truelayer-secret

# Get API URL
API_URL=$(az containerapp show \
  --name $API_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --query "properties.configuration.ingress.fqdn" -o tsv)

echo "API URL: https://$API_URL"
```

## Step 7: Update API with Correct Redirect URI

```bash
# Now update with the correct redirect URI
az containerapp update \
  --name $API_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --set-env-vars \
    TRUELAYER_REDIRECT_URI=https://$API_URL/v1/truelayer/auth/callback
```

## Step 8: Deploy UI Container App

```bash
# Rebuild UI with correct API URL
docker build -t $ACR_LOGIN_SERVER/atlas-ui:latest \
  --build-arg NEXT_PUBLIC_API_BASE_URL=https://$API_URL \
  ./ui
docker push $ACR_LOGIN_SERVER/atlas-ui:latest

# Deploy UI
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
    NEXT_PUBLIC_API_BASE_URL=https://$API_URL

# Get UI URL
UI_URL=$(az containerapp show \
  --name $UI_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --query "properties.configuration.ingress.fqdn" -o tsv)

echo "UI URL: https://$UI_URL"
```

## Step 9: Configure TrueLayer Redirect URI

**IMPORTANT:** Add the redirect URI to your TrueLayer Console:

1. Go to https://console.truelayer.com
2. Select your app → Settings → Redirect URIs
3. Add: `https://<API_URL>/v1/truelayer/auth/callback`
4. Wait up to 15 minutes for propagation

## Step 10: Verify Deployment

```bash
# Check API health
curl https://$API_URL/health
# Expected: {"status":"ok"}

# Check TrueLayer status
curl "https://$API_URL/v1/truelayer/status?customer_ref=test"
# Expected: {"use_truelayer":true,"mode":"real",...}

# Open UI
echo "Open in browser: https://$UI_URL"
```

## Full Deployment Script

Save as `deploy-azure.sh`:

```bash
#!/bin/bash
set -e

# Configuration
RESOURCE_GROUP="atlas-rg"
LOCATION="uksouth"
ACR_NAME="atlasacr$(date +%s)"
ENVIRONMENT="atlas-env"
API_APP_NAME="atlas-api"
UI_APP_NAME="atlas-ui"

# TrueLayer credentials (set these or use environment variables)
TRUELAYER_CLIENT_ID="${TRUELAYER_CLIENT_ID:-sandbox-your-client-id}"
TRUELAYER_CLIENT_SECRET="${TRUELAYER_CLIENT_SECRET:-your-secret}"

echo "=== Creating Resource Group ==="
az group create --name $RESOURCE_GROUP --location $LOCATION

echo "=== Creating Container Registry ==="
az acr create --resource-group $RESOURCE_GROUP --name $ACR_NAME --sku Basic --admin-enabled true

ACR_LOGIN_SERVER=$(az acr show --name $ACR_NAME --query loginServer -o tsv)
ACR_USERNAME=$(az acr credential show --name $ACR_NAME --query username -o tsv)
ACR_PASSWORD=$(az acr credential show --name $ACR_NAME --query "passwords[0].value" -o tsv)

echo "=== Logging into ACR ==="
az acr login --name $ACR_NAME

echo "=== Building and Pushing API Image ==="
docker build -t $ACR_LOGIN_SERVER/atlas-api:latest .
docker push $ACR_LOGIN_SERVER/atlas-api:latest

echo "=== Building and Pushing UI Image (placeholder) ==="
docker build -t $ACR_LOGIN_SERVER/atlas-ui:latest --build-arg NEXT_PUBLIC_API_BASE_URL=http://placeholder ./ui
docker push $ACR_LOGIN_SERVER/atlas-ui:latest

echo "=== Creating Container Apps Environment ==="
az containerapp env create --name $ENVIRONMENT --resource-group $RESOURCE_GROUP --location $LOCATION

echo "=== Deploying API ==="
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
  --env-vars \
    ATLAS_PORT=8080 \
    ATLAS_ENV=production \
    USE_TRUELAYER=true \
    TRUELAYER_CLIENT_ID=$TRUELAYER_CLIENT_ID \
    TRUELAYER_CLIENT_SECRET=$TRUELAYER_CLIENT_SECRET \
    TRUELAYER_ENV=sandbox \
    TRUELAYER_AUTH_URL=https://auth.truelayer-sandbox.com \
    TRUELAYER_API_URL=https://api.truelayer-sandbox.com \
    TRUELAYER_SCOPES="accounts balance transactions"

API_URL=$(az containerapp show --name $API_APP_NAME --resource-group $RESOURCE_GROUP --query "properties.configuration.ingress.fqdn" -o tsv)
echo "API URL: https://$API_URL"

echo "=== Updating API with Redirect URI ==="
az containerapp update \
  --name $API_APP_NAME \
  --resource-group $RESOURCE_GROUP \
  --set-env-vars TRUELAYER_REDIRECT_URI=https://$API_URL/v1/truelayer/auth/callback

echo "=== Rebuilding UI with API URL ==="
docker build -t $ACR_LOGIN_SERVER/atlas-ui:latest --build-arg NEXT_PUBLIC_API_BASE_URL=https://$API_URL ./ui
docker push $ACR_LOGIN_SERVER/atlas-ui:latest

echo "=== Deploying UI ==="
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
  --env-vars \
    NODE_ENV=production \
    NEXT_PUBLIC_API_BASE_URL=https://$API_URL

UI_URL=$(az containerapp show --name $UI_APP_NAME --resource-group $RESOURCE_GROUP --query "properties.configuration.ingress.fqdn" -o tsv)

echo ""
echo "=========================================="
echo "Deployment Complete!"
echo "=========================================="
echo "API: https://$API_URL"
echo "UI:  https://$UI_URL"
echo ""
echo "IMPORTANT: Add this redirect URI to TrueLayer Console:"
echo "https://$API_URL/v1/truelayer/auth/callback"
echo "=========================================="
```

## Cleanup

To delete all resources:

```bash
az group delete --name $RESOURCE_GROUP --yes --no-wait
```

## Important Notes

1. **Token Storage**: Tokens are stored in-memory for this PoC. If the API container restarts, users will need to reconnect their bank accounts.

2. **Secrets**: For production, use Azure Key Vault instead of environment variables for secrets.

3. **Scaling**: Container Apps auto-scale based on HTTP traffic. Adjust `--min-replicas` and `--max-replicas` as needed.

4. **Custom Domain**: To use a custom domain, see [Azure Container Apps custom domains](https://learn.microsoft.com/en-us/azure/container-apps/custom-domains-managed-certificates).

5. **TrueLayer Redirect URI**: Remember that changes to redirect URIs in TrueLayer Console may take up to 15 minutes to propagate.
