package providers_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func TestDecideObjectStorageRun(t *testing.T) {
	t.Parallel()

	const flag = "TEST_IS_CLOUD_S3_REQUIRED"
	for service, host := range map[string]string{
		"GCS":           "storage.googleapis.com",
		"NEON":          "br-test.storage.c-9.us-east-2.aws.neon.tech",
		"AWS":           "s3.us-east-2.amazonaws.com",
		"B2_RESTRICTED": "s3.us-east-2.backblazeb2.com",
		"B2":            "s3.us-east-2.backblazeb2.com",
		"UPCLOUD":       "test.upcloudobjects.com",
		"SUPABASE":      "example.storage.supabase.co/storage/v1/s3",
		"R2":            "0123456789abcdef0123456789abcdef.r2.cloudflarestorage.com",
	} {
		t.Run("validates settings before connecting to "+service, func(t *testing.T) {
			t.Parallel()

			prefix := "TEST_" + service + "_S3_"
			vars := map[string]string{}
			decide := func() (*providertest.Cloud, string) {
				return providertest.GetCloud(service, func(name string) string { return vars[name] })
			}

			requireInvalid := func(variable string) {
				t.Helper()

				cloud, problem := decide()

				require.NotNil(t, cloud)
				require.Contains(t, problem, variable)
				require.NotContains(t, problem, "dummy-access-id")
				require.NotContains(t, problem, "dummy-secret-key")
			}

			for _, value := range []string{"", "false", "true", "1", "TRUE"} {
				vars[flag] = value

				cloud, problem := decide()

				require.Equal(t, value == "" || value == "false", cloud == nil)

				if value == "1" || value == "TRUE" {
					require.Contains(t, problem, flag)
				} else {
					require.Contains(t, problem, prefix+"SECRET_KEY")
				}
			}

			endpoint := "https://" + host
			vars = map[string]string{
				prefix + "ENDPOINT":   endpoint,
				prefix + "REGION":     "us-east-2",
				prefix + "BUCKET":     "bucket",
				prefix + "ACCESS_KEY": "access",
			}

			requireInvalid(prefix + "SECRET_KEY")

			vars[prefix+"SECRET_KEY"] = "secret"

			if service == "B2_RESTRICTED" {
				for _, field := range []string{"BUCKET", "ACCESS_KEY", "SECRET_KEY"} {
					vars["TEST_B2_S3_"+field] = vars[prefix+field]

					requireInvalid(prefix + field)

					delete(vars, "TEST_B2_S3_"+field)
				}
			}

			if service == "AWS" {
				for _, plain := range []string{"", "bucket"} {
					vars[prefix+"PLAIN_BUCKET"] = plain

					requireInvalid(prefix + "PLAIN_BUCKET")
				}

				vars[prefix+"PLAIN_BUCKET"] = "plain"
			}

			if service == "R2" || service == "UPCLOUD" {
				delete(vars, prefix+"REGION")
			}

			if service == "GCS" {
				vars[prefix+"REGION"] = "invalid.region"

				requireInvalid(prefix + "REGION")

				vars[prefix+"REGION"] = "auto"
				vars[prefix+"ENDPOINT"] = endpoint + ":443/"
			}

			vars[flag] = "bad"

			requireInvalid(flag)

			for _, value := range []string{"", "false", "true"} {
				vars[flag] = value

				cloud, problem := decide()

				require.Empty(t, problem)
				require.NotNil(t, cloud)
				require.Equal(t, vars[prefix+"REGION"], cloud.Region)
				require.Equal(t, "secret", cloud.SecretKey)
			}

			domain, _, _ := strings.Cut(host, "/")
			for _, invalid := range []string{
				endpoint + ".org", endpoint + "/iam", endpoint + "/sts", "https://" + domain + ":444",
				"http://" + host, "https://dummy-access-id:dummy-secret-key@" + host, endpoint + "?", endpoint + "#",
				"https://" + domain + ".invalid/storage/v1/s3",
			} {
				vars[prefix+"ENDPOINT"] = invalid

				requireInvalid(prefix + "ENDPOINT")
			}
		})
	}
}
