package providertest

import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

type Cloud struct {
	Service, Endpoint, Region, Bucket, PlainBucket, AccessKey, SecretKey string
}

func RequireCloud(t *testing.T, service string) Cloud {
	t.Helper()

	//nolint:forbidigo // The test runner supplies dedicated buckets outside application configuration.
	cloud, problem := GetCloud(service, os.Getenv)
	if problem != "" {
		if cloud == nil {
			t.Skip(problem)
		}

		t.Fatal(problem)
	}

	return *cloud
}

func GetCloud(service string, getVariable func(string) string) (*Cloud, string) {
	const flag = "TEST_IS_CLOUD_S3_REQUIRED"
	required := getVariable(flag)
	cloud := &Cloud{Service: service}

	if required != "" && required != "true" && required != "false" {
		return cloud, flag + " must be true or false"
	}

	prefix := "TEST_" + service + "_S3_"
	var missing []string
	fields := map[string]*string{
		"ENDPOINT":   &cloud.Endpoint,
		"BUCKET":     &cloud.Bucket,
		"ACCESS_KEY": &cloud.AccessKey,
		"SECRET_KEY": &cloud.SecretKey,
	}

	if service != "R2" && service != "UPCLOUD" {
		fields["REGION"] = &cloud.Region
	}

	if service == "AWS" {
		fields["PLAIN_BUCKET"] = &cloud.PlainBucket
	}

	for name, field := range fields {
		*field = getVariable(prefix + name)
		if *field == "" {
			missing = append(missing, prefix+name)
		}
	}

	if len(missing) > 0 {
		if len(missing) == len(fields) && required != "true" {
			cloud = nil
		}

		return cloud, fmt.Sprintf("set %s for a dedicated %s test bucket", strings.Join(missing, ", "), service)
	}

	if cloud.Bucket == cloud.PlainBucket {
		return cloud, "TEST_AWS_S3_PLAIN_BUCKET must differ from TEST_AWS_S3_BUCKET"
	}

	const label = `[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?`
	if cloud.Region != "" && !regexp.MustCompile("^"+label+"$").MatchString(cloud.Region) {
		return cloud, "invalid " + prefix + "REGION"
	}

	endpoints := map[string]string{
		"GCS":      `storage\.googleapis\.com(:443)?/?`,
		"NEON":     label + `\.storage\.c-[0-9]+\.` + cloud.Region + `\.aws\.neon\.tech(:443)?/?`,
		"B2":       `s3\.` + cloud.Region + `\.backblazeb2\.com(:443)?/?`,
		"AWS":      `s3\.` + cloud.Region + `\.amazonaws\.com(:443)?/?`,
		"SUPABASE": label + `\.storage\.supabase\.co(:443)?/storage/v1/s3`,
		"UPCLOUD":  label + `\.upcloudobjects\.com(:443)?/?`,
		"R2":       `[a-fA-F0-9]{32}\.r2\.cloudflarestorage\.com(:443)?/?`,
	}

	if service == "B2_RESTRICTED" {
		endpoints[service] = endpoints["B2"]

		for _, name := range []string{"BUCKET", "ACCESS_KEY", "SECRET_KEY"} {
			if *fields[name] == getVariable("TEST_B2_S3_"+name) {
				return cloud, prefix + name + " must differ from TEST_B2_S3_" + name
			}
		}
	}

	if endpoints[service] == "" || !regexp.MustCompile("^https://"+endpoints[service]+"$").MatchString(cloud.Endpoint) {
		return cloud, "invalid " + prefix + "ENDPOINT"
	}

	return cloud, ""
}
