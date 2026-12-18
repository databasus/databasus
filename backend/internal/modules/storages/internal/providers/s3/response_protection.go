package s3

import (
	"context"
	"errors"
	"io"
	"net"
	"strings"
	"syscall"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	"github.com/aws/smithy-go/middleware"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

func protectResponseErrors(stack *middleware.Stack) error {
	protect := middleware.InitializeMiddlewareFunc("ProtectResponseErrors", handleResponse)
	return stack.Initialize.Add(protect, middleware.Before)
}

func handleResponse(
	ctx context.Context,
	in middleware.InitializeInput,
	next middleware.InitializeHandler,
) (middleware.InitializeOutput, middleware.Metadata, error) {
	out, metadata, err := next.HandleInitialize(ctx, in)

	if object, isObject := out.Result.(*s3.GetObjectOutput); isObject && object.Body != nil {
		object.Body = objectBody{object.Body}
	}

	return out, metadata, getSDKResponseError(err)
}

type objectBody struct{ io.ReadCloser }

func (body objectBody) Read(buffer []byte) (int, error) {
	n, err := body.ReadCloser.Read(buffer)
	if errors.Is(err, io.EOF) {
		return n, io.EOF
	}

	return n, safeTransportError(err)
}

func getSDKResponseError(err error) error {
	response, isResponseError := errors.AsType[*smithyhttp.ResponseError](err)
	if !isResponseError || response.HTTPStatusCode() == 0 {
		return safeTransportError(err)
	}

	failure := responseError{StatusCode: response.HTTPStatusCode()}

	if apiError, isAPIError := errors.AsType[smithy.APIError](err); isAPIError {
		failure.Code = getResponseCode(apiError.ErrorCode())
		failure.hasProtectionReason = probeProtectionReason.MatchString(apiError.ErrorMessage())
		failure.Message = getSafeMessage(apiError.ErrorMessage())
	}

	return failure
}

func safeTransportError(err error) error {
	if operation, isOperationError := errors.AsType[*net.OpError](err); isOperationError && operation.Op == "dial" {
		return &net.OpError{Op: "dial", Err: safeTransportError(operation.Err)}
	}

	for _, cause := range []error{nil, context.Canceled, context.DeadlineExceeded, io.ErrUnexpectedEOF} {
		if errors.Is(err, cause) {
			return cause
		}
	}

	if cause, hasErrno := errors.AsType[syscall.Errno](err); hasErrno {
		return cause
	}

	return errRequestFailed
}

func getResponseCode(code string) string {
	switch code {
	case "InvalidPart", "InvalidPartOrder", "EntityTooSmall", "NoSuchUpload",
		s3ErrCodeAccessDenied, s3ErrCodeNoSuchBucket, s3ErrCodeNoSuchKey,
		"InvalidStorageClass", "InvalidAccessKeyId", "SignatureDoesNotMatch", "InvalidBucketName",
		"ExpiredToken", "InvalidToken", "AuthorizationHeaderMalformed", "SlowDown", "Throttling",
		"InvalidRequest", "InvalidArgument", "InvalidObjectLockConfiguration", "ObjectLockConfigurationNotFoundError",
		"InvalidRetentionPeriod", "InternalError", "ServiceUnavailable", "NotImplemented":
		return code
	}

	return ""
}

func getSafeMessage(message string) string {
	switch message {
	case "Try again later", "Missing GetObjectVersion permission", "Missing PutObjectRetention permission",
		"Unexpected service error", "Service temporarily unavailable", "Multipart uploads are unsupported",
		"Multipart uploads denied by bucket policy", "Read unavailable", "The storage class is not supported", "Too many writes",
		"Unsupported storage class", "The specified header is not valid in this context":
		return message
	}

	if strings.HasPrefix(message, "Access denied") {
		return "Access denied"
	}

	return ""
}
