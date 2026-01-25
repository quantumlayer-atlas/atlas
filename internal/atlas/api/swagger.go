package api

import (
	"net/http"
	"os"
)

// swaggerUIHTML returns the HTML for Swagger UI.
// Uses the Swagger UI CDN for simplicity - no need to bundle assets.
const swaggerUIHTML = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>ATLAS API - Swagger UI</title>
    <link rel="stylesheet" type="text/css" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
    <style>
        html { box-sizing: border-box; overflow: -moz-scrollbars-vertical; overflow-y: scroll; }
        *, *:before, *:after { box-sizing: inherit; }
        body { margin: 0; background: #fafafa; }
        .swagger-ui .topbar { display: none; }
        .info-container { padding: 20px; background: #1a1a2e; color: white; margin-bottom: 20px; }
        .info-container h1 { margin: 0 0 10px 0; }
        .info-container p { margin: 0; opacity: 0.8; }
        .warning-banner {
            background: #fff3cd;
            border: 1px solid #ffc107;
            color: #856404;
            padding: 10px 20px;
            margin: 20px;
            border-radius: 4px;
        }
    </style>
</head>
<body>
    <div class="info-container">
        <h1>QuantumLayer ATLAS API</h1>
        <p>Governance API for autonomous agent interactions</p>
    </div>
    <div class="warning-banner">
        <strong>Development Only:</strong> This Swagger UI is for local development and testing.
        Do not expose in production.
    </div>
    <div id="swagger-ui"></div>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
    <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-standalone-preset.js"></script>
    <script>
        window.onload = function() {
            SwaggerUIBundle({
                url: "/swagger/openapi.yaml",
                dom_id: '#swagger-ui',
                deepLinking: true,
                presets: [
                    SwaggerUIBundle.presets.apis,
                    SwaggerUIStandalonePreset
                ],
                plugins: [
                    SwaggerUIBundle.plugins.DownloadUrl
                ],
                layout: "StandaloneLayout",
                validatorUrl: null
            });
        };
    </script>
</body>
</html>`

// AddSwaggerRoutes adds Swagger UI routes to the router.
// This is only enabled when ATLAS_SWAGGER_ENABLED=true.
// It serves:
//   - GET /swagger - Swagger UI HTML page
//   - GET /swagger/openapi.yaml - Raw OpenAPI spec
func (s *Server) AddSwaggerRoutes(r Router) {
	// Only enable in development when explicitly requested
	if os.Getenv("ATLAS_SWAGGER_ENABLED") != "true" {
		return
	}

	s.logger.Info("Swagger UI enabled at /swagger")

	// Serve Swagger UI HTML
	r.Get("/swagger", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(swaggerUIHTML))
	})

	// Serve OpenAPI spec
	r.Get("/swagger/openapi.yaml", func(w http.ResponseWriter, req *http.Request) {
		http.ServeFile(w, req, "api/openapi.yaml")
	})
}

// Router interface for adding routes (compatible with chi.Router)
type Router interface {
	Get(pattern string, handler http.HandlerFunc)
}
