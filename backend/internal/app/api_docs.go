package app

import (
	"net/http"

	"github.com/gin-gonic/gin"
	scalar "github.com/natalie-o-perret/go-libs/api-docs/ui/scalar/assets"

	contract "databasus-backend/api"
	"databasus-backend/internal/modules/users"
)

const apiDocsPage = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>Databasus API</title>
  <link rel="icon" href="data:,">
</head>
<body>
  <script id="api-reference" type="application/json" data-url="/api/docs/openapi.yaml"
    data-configuration='{
      "withDefaultFonts": false,
      "telemetry": false,
      "agent": {"disabled": true},
      "mcp": {"disabled": true},
      "showDeveloperTools": "never",
      "hideClientButton": true,
      "persistAuth": false,
      "defaultHttpClient": {"targetKey": "shell", "clientKey": "curl"}
    }'></script>
  <script src="/api/docs/scalar.js"></script>
</body>
</html>`

func registerAPIDocs(router *gin.Engine) {
	router.GET("/SKILL.MD", users.RefuseMixedCredentials, func(ginContext *gin.Context) {
		ginContext.Data(http.StatusOK, "text/markdown; charset=utf-8", contract.Skill)
	})

	docs := router.Group("/api/docs", users.RefuseMixedCredentials)
	docs.GET("", func(ginContext *gin.Context) {
		ginContext.Header("Content-Security-Policy",
			"default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; "+
				"object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		ginContext.Data(http.StatusOK, "text/html; charset=utf-8", []byte(apiDocsPage))
	})
	docs.GET("/scalar.js", func(ginContext *gin.Context) {
		ginContext.Data(http.StatusOK, "text/javascript; charset=utf-8", scalar.ScalarJS)
	})
	docs.GET("/openapi.yaml", func(ginContext *gin.Context) {
		ginContext.Data(http.StatusOK, "application/yaml", contract.OpenAPI)
	})
}
