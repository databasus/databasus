package s3

import (
	"errors"
	"net/http"
)

// An error without an S3 answer is a network failure before the provider answered, which is as
// temporary as a busy node.
func isRetryableS3Error(err error) bool {
	if errorResponse, isResponseError := getResponseError(err); isResponseError {
		return errorResponse.StatusCode == http.StatusRequestTimeout ||
			errorResponse.StatusCode == http.StatusTooManyRequests ||
			errorResponse.StatusCode >= http.StatusInternalServerError
	}

	return true
}

func getResponseError(err error) (responseError, bool) {
	return errors.AsType[responseError](err)
}

func getStatusCode(err error) int {
	failure, _ := getResponseError(err)
	return failure.StatusCode
}

func getErrorCode(err error) string {
	failure, _ := getResponseError(err)
	return failure.Code
}
