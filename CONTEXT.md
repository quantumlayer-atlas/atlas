# ATLAS Project Context

> Last updated: 2026-01-26
> Use this file to resume development from current state.

## Deployment Status

### Live URLs
- **UI:** https://atlas-ui.whiteriver-f5b2e34d.uksouth.azurecontainerapps.io
- **API:** https://atlas-api.whiteriver-f5b2e34d.uksouth.azurecontainerapps.io

### Azure Resources
- **Resource Group:** `atlas-rg`
- **Location:** `uksouth`
- **Container Registry:** `atlasacr1769439267.azurecr.io`
- **Environment:** `atlas-env`
- **API App:** `atlas-api` (revision: `atlas-api--v1769459726`)
- **UI App:** `atlas-ui`

## Current Configuration

### API Environment Variables (Azure)
```
ATLAS_PORT=8080
ATLAS_ENV=production
USE_TRUELAYER=true
TRUELAYER_ENV=sandbox
TRUELAYER_AUTH_URL=https://auth.truelayer-sandbox.com
TRUELAYER_API_URL=https://api.truelayer-sandbox.com
TRUELAYER_SCOPES=accounts balance transactions
TRUELAYER_REDIRECT_URI=https://atlas-api.whiteriver-f5b2e34d.uksouth.azurecontainerapps.io/v1/truelayer/auth/callback
AIASSIST_ENABLED=true
AIASSIST_PROVIDER=azure_openai
AIASSIST_MODEL=gpt-4.1
AIASSIST_AZURE_ENDPOINT=https://myazurellm.openai.azure.com/
AIASSIST_AZURE_DEPLOYMENT=gpt-4.1
FRONTEND_URL=https://atlas-ui.whiteriver-f5b2e34d.uksouth.azurecontainerapps.io
```

### Local Development
Copy `.env.example` to `.env` and fill in:
- `TRUELAYER_CLIENT_ID` - from TrueLayer Console
- `TRUELAYER_CLIENT_SECRET` - from TrueLayer Console
- `AIASSIST_AZURE_API_KEY` - from Azure OpenAI resource

## Recent Commits

```
fa615c6 fix: OAuth callback redirect and stateless state for multi-replica
169843a feat(ui): Make demo UI mobile-friendly and responsive
c3569f6 feat: Add instance_id for multi-replica observability
a19528c feat(ui): Make AI Assist ON/OFF visibly obvious across demo UI
6f605eb docs: Document runtime AI toggle and per-request override
19d2a97 feat: Add runtime AI toggle and per-request override
7541924 feat: Docker support and Azure Container Apps deployment
8c97bb3 feat: Redesign UI with Governance Blueprint design system
43dca90 feat: Add Next.js UI with Apple-ish minimal design
52b492a feat: Add AI Assist with multi-provider LLM support
```

## Key Features Implemented

### Backend (Go)
- **TrueLayer Integration** - OAuth2 flow with sandbox bank connection
- **AI Assist** - Multi-provider LLM support (Azure OpenAI, Anthropic, Ollama)
- **Runtime AI Toggle** - Global toggle via `/v1/admin/ai/mode` endpoints
- **Per-Request Override** - `X-ATLAS-AI: on|off` header
- **Signed OAuth State** - Stateless HMAC-signed tokens for multi-replica support
- **Instance ID** - Each API response includes instance_id for debugging
- **Audit Trail** - Immutable event log with hash chain

### Frontend (Next.js)
- **Mobile-Friendly** - Responsive design with hamburger menu
- **Demo Pages:**
  - Overview (`/demo`) - Status cards, agent actions, recent activity
  - Approvals (`/demo/approvals`) - Human-in-the-loop workflow
  - Audit (`/demo/audit`) - Event timeline with export
  - Connect (`/demo/connect`) - TrueLayer bank connection
- **AI Toggle Card** - Visual ON/OFF with provider info
- **Dark/Light Mode** - Theme support

## Project Structure

```
quantumlayer-atlas/
├── cmd/server/main.go          # Entry point
├── internal/atlas/
│   ├── api/                    # HTTP handlers and router
│   │   ├── router.go           # Chi router setup
│   │   ├── handlers_*.go       # Endpoint handlers
│   │   ├── instance.go         # Instance ID generation
│   │   └── gen/                # OpenAPI generated code
│   ├── truelayer/              # TrueLayer OAuth & Data API
│   │   ├── oauth.go            # OAuth handler
│   │   ├── signed_state.go     # Stateless OAuth state
│   │   └── data.go             # Data API client
│   ├── aiassist/               # AI advisory system
│   ├── policy/                 # Policy engine
│   ├── workflow/               # Approval workflows
│   └── audit/                  # Audit trail
├── ui/                         # Next.js frontend
│   ├── app/demo/               # Demo pages
│   ├── components/             # React components
│   └── lib/                    # API client, utils
├── api/openapi.yaml            # API specification
├── deploy-azure.sh             # Azure deployment script
├── Dockerfile                  # API container
└── ui/Dockerfile               # UI container
```

## Deployment Commands

### Full Deployment to Azure
```bash
# Load credentials
set -a && source .env && set +a

# Run deployment
./deploy-azure.sh
```

### Update API Only
```bash
# Build and push
docker build -t atlasacr1769439267.azurecr.io/atlas-api:latest .
az acr login --name atlasacr1769439267
docker push atlasacr1769439267.azurecr.io/atlas-api:latest

# Force new revision
az containerapp update --name atlas-api --resource-group atlas-rg \
  --image atlasacr1769439267.azurecr.io/atlas-api:latest \
  --revision-suffix "v$(date +%s)"
```

### Update UI Only
```bash
# Build with API URL
docker build -t atlasacr1769439267.azurecr.io/atlas-ui:latest \
  --build-arg NEXT_PUBLIC_API_BASE_URL=https://atlas-api.whiteriver-f5b2e34d.uksouth.azurecontainerapps.io \
  ./ui
az acr login --name atlasacr1769439267
docker push atlasacr1769439267.azurecr.io/atlas-ui:latest

# Force new revision
az containerapp update --name atlas-ui --resource-group atlas-rg \
  --image atlasacr1769439267.azurecr.io/atlas-ui:latest \
  --revision-suffix "v$(date +%s)"
```

### Update Environment Variables
```bash
az containerapp update --name atlas-api --resource-group atlas-rg \
  --set-env-vars "VAR_NAME=value"
```

## Local Development

### Run API
```bash
source .env
go run cmd/server/main.go
```

### Run UI
```bash
cd ui
npm install
npm run dev
```

## Known Limitations

1. **Single Replica Recommended** - Global AI toggle uses in-memory atomic.Bool
   - Works with multiple replicas but toggle state may appear inconsistent
   - Per-request override (`X-ATLAS-AI` header) always works correctly

2. **TrueLayer Sandbox** - Test credentials: `john` / `doe`

3. **OAuth State Secret** - Set `OAUTH_STATE_SECRET` env var for persistent OAuth state across restarts

## TrueLayer Console Settings

Redirect URI (must be registered):
```
https://atlas-api.whiteriver-f5b2e34d.uksouth.azurecontainerapps.io/v1/truelayer/auth/callback
```

## Next Steps / Ideas

- [ ] Add persistent storage for AI toggle (Redis/database)
- [ ] Add authentication to demo UI
- [ ] Implement payment initiation flow
- [ ] Add more AI providers (OpenAI direct, Google Gemini)
- [ ] Add Prometheus metrics
- [ ] Add health check endpoint for dependencies
