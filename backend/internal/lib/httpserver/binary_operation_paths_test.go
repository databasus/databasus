package httpserver

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const exportsContract = `
openapi: 3.0.3
info:
  title: Exports contract
  version: 1.0.0
servers:
  - url: /api/v1
components:
  parameters:
    ExportId:
      name: exportId
      in: path
      required: true
      schema:
        type: string
paths:
  /exports/{exportId}/archive:
    parameters:
      - $ref: "#/components/parameters/ExportId"
    get:
      operationId: downloadExportArchive
      responses:
        "200":
          description: The archive
          content:
            application/zip:
              schema:
                type: string
                format: binary
  /exports/{exportId}/sheet:
    parameters:
      - $ref: "#/components/parameters/ExportId"
    get:
      operationId: downloadExportSheet
      responses:
        "200":
          description: The sheet
          content:
            text/csv:
              schema:
                type: string
            application/vnd.ms-excel:
              schema:
                type: string
                format: binary
    delete:
      operationId: deleteExportSheet
      responses:
        "200":
          description: The remaining export
          content:
            application/json:
              schema:
                type: object
  /exports/{exportId}:
    parameters:
      - $ref: "#/components/parameters/ExportId"
    get:
      operationId: getExport
      responses:
        "200":
          description: The export
          content:
            application/json:
              schema:
                type: object
  /exports/{exportId}/summary:
    parameters:
      - $ref: "#/components/parameters/ExportId"
    get:
      operationId: getExportSummary
      responses:
        "200":
          description: The summary
          content:
            application/hal+json:
              schema:
                type: object
  /exports/{exportId}/script:
    parameters:
      - $ref: "#/components/parameters/ExportId"
    get:
      operationId: getExportScript
      responses:
        "200":
          description: The script
          content:
            text/x-shellscript:
              schema:
                type: string
  /exports/{exportId}/archive-checks:
    parameters:
      - $ref: "#/components/parameters/ExportId"
    post:
      operationId: checkExportArchive
      responses:
        "204":
          description: Checked
        "400":
          description: The archive is broken
          content:
            application/octet-stream:
              schema:
                type: string
                format: binary
`

func TestGetBinaryOperationPathRegexs(t *testing.T) {
	t.Parallel()

	t.Run(
		"lists only paths with a binary success response when json, text and empty responses sit beside them",
		func(t *testing.T) {
			t.Parallel()

			binaryPathRegexs, err := GetBinaryOperationPathRegexs([]byte(exportsContract))

			require.NoError(t, err)
			assert.Equal(
				t,
				[]string{`^/api/v1/exports/[^/]+/archive$`, `^/api/v1/exports/[^/]+/sheet$`},
				binaryPathRegexs,
			)
		},
	)

	for _, serverCase := range []struct {
		name    string
		servers string
	}{
		{name: "rejects a contract without a server", servers: ""},
		{name: "rejects a contract with two servers", servers: "servers:\n  - url: /api/v1\n  - url: /api/v2\n"},
	} {
		t.Run(serverCase.name, func(t *testing.T) {
			t.Parallel()

			contract := strings.Replace(exportsContract, "servers:\n  - url: /api/v1\n", serverCase.servers, 1)

			_, err := GetBinaryOperationPathRegexs([]byte(contract))

			require.ErrorIs(t, err, ErrNotOneContractServer)
		})
	}
}
