package providers_test

import (
	"fmt"
	"maps"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"databasus-backend/internal/modules/storages/internal/providers/s3"
)

const (
	neonObjectStorageEndpointVariable   = "TEST_NEON_S3_ENDPOINT"
	neonObjectStorageRegionVariable     = "TEST_NEON_S3_REGION"
	neonObjectStorageBucketVariable     = "TEST_NEON_S3_BUCKET"
	neonObjectStorageAccessKeyVariable  = "TEST_NEON_S3_ACCESS_KEY"
	neonObjectStorageSecretKeyVariable  = "TEST_NEON_S3_SECRET_KEY"
	isNeonObjectStorageRequiredVariable = "TEST_IS_NEON_S3_REQUIRED"
)

type objectStorageSettings struct {
	endpoint  string
	region    string
	bucket    string
	accessKey string
	secretKey string
}

type objectStorageRunDecision struct {
	action   string
	settings objectStorageSettings
	reason   string
}

func requireObjectStorageSettings(t *testing.T, service string) objectStorageSettings {
	t.Helper()

	//nolint:forbidigo // The test runner supplies dedicated buckets outside application configuration.
	decision := decideObjectStorageRun(service, os.Getenv)

	switch decision.action {
	case "skip":
		t.Skip(decision.reason)
	case "fail":
		t.Fatal(decision.reason)
	}

	return decision.settings
}

func decideObjectStorageRun(service string, getVariable func(string) string) objectStorageRunDecision {
	flag := "TEST_IS_" + service + "_S3_REQUIRED"
	value := getVariable(flag)
	isRequired, err := strconv.ParseBool(value)
	if value != "" && (err != nil || service == "R2" && value != "true" && value != "false") {
		return objectStorageRunDecision{action: "fail", reason: flag + " must be true or false"}
	}

	var missing []string
	count := 0
	read := func(field string) string {
		name := "TEST_" + service + "_S3_" + field
		value := getVariable(name)
		count++
		if value == "" {
			missing = append(missing, name)
		}

		return value
	}

	settings := objectStorageSettings{
		endpoint:  read("ENDPOINT"),
		bucket:    read("BUCKET"),
		accessKey: read("ACCESS_KEY"),
		secretKey: read("SECRET_KEY"),
	}

	if service == "NEON" {
		settings.region = read("REGION")
	} else if settings.endpoint != "" && !s3.IsR2Endpoint(settings.endpoint) {
		return objectStorageRunDecision{action: "fail", reason: "invalid TEST_R2_S3_ENDPOINT"}
	}

	if len(missing) == 0 {
		return objectStorageRunDecision{action: "run", settings: settings}
	}

	reason := fmt.Sprintf("set %s for a dedicated %s test bucket", strings.Join(missing, ", "), service)
	if len(missing) < count || isRequired {
		return objectStorageRunDecision{action: "fail", reason: reason}
	}

	return objectStorageRunDecision{action: "skip", reason: reason}
}

func TestDecideObjectStorageRun(t *testing.T) {
	t.Parallel()

	const endpoint = "https://0123456789abcdef0123456789abcdef.r2.cloudflarestorage.com"
	completeVariables := map[string]string{
		neonObjectStorageEndpointVariable:  "https://br-example.storage.c-9.us-east-2.aws.neon.tech",
		neonObjectStorageRegionVariable:    "us-east-2",
		neonObjectStorageBucketVariable:    "databasus-test",
		neonObjectStorageAccessKeyVariable: "nak_live_example",
		neonObjectStorageSecretKeyVariable: "nsk_live_example",
	}

	withVariables := func(base, changes map[string]string) func(name string) string {
		variables := maps.Clone(base)
		if variables == nil {
			variables = map[string]string{}
		}

		maps.Copy(variables, changes)

		return func(name string) string { return variables[name] }
	}

	for _, invalid := range []string{endpoint + ".org", endpoint + "/path", endpoint + ":444", "http" + endpoint[5:], endpoint[:8] + endpoint[9:]} {
		variables := withVariables(nil, map[string]string{"TEST_R2_S3_ENDPOINT": invalid})

		assert.Contains(t, decideObjectStorageRun("R2", variables).reason, "invalid TEST_R2_S3_ENDPOINT")
	}

	cases := []struct {
		name               string
		getVariable        func(name string) string
		expectedAction     string
		expectedReasonPart string
	}{
		{
			"runs when every setting is set",
			withVariables(completeVariables, nil),
			"run", "",
		},
		{
			"runs when every setting is set and required",
			withVariables(completeVariables, map[string]string{isNeonObjectStorageRequiredVariable: "true"}),
			"run", "",
		},
		{
			"skips naming the variables without any setting",
			withVariables(nil, nil),
			"skip", neonObjectStorageSecretKeyVariable,
		},
		{
			"skips without any setting when they are not required",
			withVariables(nil, map[string]string{isNeonObjectStorageRequiredVariable: "false"}),
			"skip", neonObjectStorageEndpointVariable,
		},
		{
			"fails naming the variables without any setting when they are required",
			withVariables(nil, map[string]string{isNeonObjectStorageRequiredVariable: "true"}),
			"fail", neonObjectStorageBucketVariable,
		},
		{
			"fails naming the missing variable when settings are partly set",
			withVariables(completeVariables, map[string]string{neonObjectStorageSecretKeyVariable: ""}),
			"fail", neonObjectStorageSecretKeyVariable,
		},
		{
			"fails naming the flag when the flag is not a boolean",
			withVariables(completeVariables, map[string]string{isNeonObjectStorageRequiredVariable: "yes"}),
			"fail", isNeonObjectStorageRequiredVariable,
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			decision := decideObjectStorageRun("NEON", testCase.getVariable)

			assert.Equal(t, testCase.expectedAction, decision.action)
			assert.Contains(t, decision.reason, testCase.expectedReasonPart)

			r2 := decideObjectStorageRun("R2", func(name string) string {
				value := testCase.getVariable(strings.Replace(name, "R2", "NEON", 1))
				return strings.Replace(value, completeVariables[neonObjectStorageEndpointVariable], endpoint, 1)
			})

			assert.Equal(t, testCase.expectedAction, r2.action)
			assert.Contains(t, r2.reason, strings.Replace(testCase.expectedReasonPart, "NEON", "R2", 1))
			assert.Empty(t, r2.settings.region)

			if testCase.expectedAction == "run" {
				assert.Equal(t, completeVariables[neonObjectStorageSecretKeyVariable], decision.settings.secretKey)
			}
		})
	}
}
