package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"regexp"
	"sync"

	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type bucketRegionKey struct {
	endpoint string
	bucket   string
}

type bucketRegionCache struct {
	mutex   sync.RWMutex
	regions map[bucketRegionKey]string
}

func newBucketRegionCache() *bucketRegionCache {
	return &bucketRegionCache{mutex: sync.RWMutex{}, regions: map[bucketRegionKey]string{}}
}

func (c *bucketRegionCache) getRegion(ctx context.Context, params clientParams, bucketName string) (string, error) {
	key := bucketRegionKey{endpoint: params.endpoint.String(), bucket: bucketName}

	c.mutex.RLock()
	cachedRegion, isCached := c.regions[key]
	c.mutex.RUnlock()

	if isCached {
		return cachedRegion, nil
	}

	region, isConfirmed, err := params.lookupRegion(ctx, bucketName)
	if err != nil || !isConfirmed {
		return region, err
	}

	c.mutex.Lock()
	c.regions[key] = region
	c.mutex.Unlock()

	return region, nil
}

var signingRegion = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9-]{0,62}$")

type bucketLocation struct {
	XMLName      xml.Name
	Value        string `xml:",chardata"`
	Code         xmlField
	Region       xmlField
	status       int
	server       string
	headerRegion string
}

func getBucketLocation(ctx context.Context, client *s3.Client, bucketName string) (bucketLocation, error) {
	var location bucketLocation
	var decodeErr error

	request := inspectResponse(client.GetBucketLocation, &s3.GetBucketLocationInput{Bucket: &bucketName})
	err := request(ctx, func(response *http.Response) {
		location.status = response.StatusCode
		location.server = response.Header.Get("Server")
		location.headerRegion = response.Header.Get("X-Amz-Bucket-Region")

		const limit = 64 << 10
		body := &io.LimitedReader{R: response.Body, N: limit + 1}
		decodeErr = decodeInspection(body, &location)
		if body.N == 0 {
			decodeErr = errInspectionUnavailable
		}
	})
	if err != nil {
		return location, err
	}

	isEmptyDenial := location.status == http.StatusForbidden && errors.Is(decodeErr, io.EOF)
	if decodeErr != nil && !isEmptyDenial {
		return location, errInspectionUnavailable
	}

	return location, nil
}

const defaultRegion = "us-east-1"

func (params clientParams) lookupRegion(ctx context.Context, bucketName string) (string, bool, error) {
	region := defaultRegion
	location, err := getBucketLocation(ctx, params.newClient(region, 1), bucketName)
	if err == nil && location.hasSigningHint() {
		region = location.Region.value
		location, err = getBucketLocation(ctx, params.newClient(region, 1), bucketName)
	}

	if err != nil {
		return "", false, err
	}

	return location.resolveRegion(regionLookup{bucketName: bucketName, requestRegion: region})
}

func (location bucketLocation) hasSigningHint() bool {
	return location.status == http.StatusBadRequest && location.XMLName.Local == "Error" &&
		(location.Code.value == "AuthorizationHeaderMalformed" || location.Code.value == "InvalidRegion") &&
		location.Region.value != defaultRegion && signingRegion.MatchString(location.Region.value)
}

type regionLookup struct {
	bucketName    string
	requestRegion string
}

func (location bucketLocation) resolveRegion(lookup regionLookup) (string, bool, error) {
	if location.status == http.StatusOK && location.XMLName.Local == "LocationConstraint" {
		switch location.Value {
		case "":
			return defaultRegion, true, nil
		case "EU":
			return "eu-west-1", true, nil
		}

		if signingRegion.MatchString(location.Value) {
			return location.Value, true, nil
		}
	}

	isError := location.XMLName.Local == "Error"
	if location.status == http.StatusForbidden &&
		(location.XMLName.Local == "" || (isError && location.Code.value == s3ErrCodeAccessDenied)) {
		for _, candidate := range []string{location.Region.value, location.headerRegion} {
			if signingRegion.MatchString(candidate) {
				return candidate, false, nil
			}
		}

		return lookup.requestRegion, false, nil
	}

	if isError && location.Code.value == s3ErrCodeNoSuchBucket {
		return "", false, missingBucketError(lookup.bucketName)
	}

	if isError && location.Code.value == "NotImplemented" {
		switch location.server {
		case "AmazonSnowball":
			return "snowball", false, nil
		case "cloudflare":
			return defaultRegion, false, nil
		}
	}

	return "", false, errors.New("cannot determine S3 bucket region")
}
