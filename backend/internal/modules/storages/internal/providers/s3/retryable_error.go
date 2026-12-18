package s3

import (
	"errors"
	"net/http"

	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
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
	response, isResponseError := errors.AsType[*smithyhttp.ResponseError](err)
	if !isResponseError {
		return responseError{}, false
	}

	failure := responseError{StatusCode: response.HTTPStatusCode()}
	if apiError, isAPIError := errors.AsType[smithy.APIError](err); isAPIError {
		failure.Code = apiError.ErrorCode()
		failure.Message = apiError.ErrorMessage()
	}

	return failure, true
}

func getStatusCode(err error) int {
	failure, _ := getResponseError(err)
	return failure.StatusCode
}

func getErrorCode(err error) string {
	failure, _ := getResponseError(err)
	return failure.Code
}
