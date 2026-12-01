package httpserver

import (
	"fmt"
	"mime"
	"regexp"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

var pathParameterPattern = regexp.MustCompile(`\{[^}/]+\}`)

// Compress skips these paths, because the gzip middleware passes through any write that starts with
// the gzip signature, which corrupts the compressed stream of arbitrary binary content. A path is
// excluded as a whole: a JSON operation beside a binary one on the same path loses only compression.
func GetBinaryOperationPathRegexs(contract []byte) ([]string, error) {
	loadedContract, err := loadValidContract(contract)
	if err != nil {
		return nil, err
	}

	if len(loadedContract.Servers) != 1 {
		return nil, fmt.Errorf("%w: found %d", ErrNotOneContractServer, len(loadedContract.Servers))
	}

	basePath := strings.TrimSuffix(loadedContract.Servers[0].URL, "/")

	var pathRegexs []string
	for pathTemplate, pathItem := range loadedContract.Paths.Map() {
		if hasBinaryOperation(pathItem) {
			pathRegexs = append(pathRegexs, buildPathRegex(basePath+pathTemplate))
		}
	}
	slices.Sort(pathRegexs)

	return pathRegexs, nil
}

func hasBinaryOperation(pathItem *openapi3.PathItem) bool {
	for _, operation := range pathItem.Operations() {
		for status, response := range operation.Responses.Map() {
			if !strings.HasPrefix(status, "2") || response.Value == nil {
				continue
			}

			for mediaType := range response.Value.Content {
				if isBinaryMediaType(mediaType) {
					return true
				}
			}
		}
	}

	return false
}

func isBinaryMediaType(mediaType string) bool {
	baseType, _, err := mime.ParseMediaType(mediaType)
	if err != nil {
		baseType = strings.ToLower(mediaType)
	}

	isJSON := baseType == "application/json" || strings.HasSuffix(baseType, "+json")
	isText := strings.HasPrefix(baseType, "text/")

	return !isJSON && !isText
}

func buildPathRegex(pathTemplate string) string {
	var pathRegex strings.Builder
	pathRegex.WriteString("^")

	literalStart := 0
	for _, parameterBounds := range pathParameterPattern.FindAllStringIndex(pathTemplate, -1) {
		pathRegex.WriteString(regexp.QuoteMeta(pathTemplate[literalStart:parameterBounds[0]]))
		pathRegex.WriteString("[^/]+")
		literalStart = parameterBounds[1]
	}
	pathRegex.WriteString(regexp.QuoteMeta(pathTemplate[literalStart:]))
	pathRegex.WriteString("$")

	return pathRegex.String()
}
