package s3

import (
	"context"
	"errors"
	"net/http"

	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go/middleware"
	smithyhttp "github.com/aws/smithy-go/transport/http"
)

func optionalValue(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

type responseInspection func(context.Context, func(*http.Response)) error

// Typed SDK outputs discard duplicate fields and can hide missing protection evidence.
func inspectResponse[Input, Output any](
	operation func(context.Context, *Input, ...func(*s3.Options)) (*Output, error),
	input *Input,
) responseInspection {
	return func(ctx context.Context, inspect func(*http.Response)) error {
		hasResponse := false
		decode := middleware.DeserializeMiddlewareFunc(
			"OperationDeserializer",
			func(
				ctx context.Context,
				in middleware.DeserializeInput,
				next middleware.DeserializeHandler,
			) (middleware.DeserializeOutput, middleware.Metadata, error) {
				out, metadata, err := next.HandleDeserialize(ctx, in)
				response, isHTTPResponse := out.RawResponse.(*smithyhttp.Response)
				hasBody := isHTTPResponse && response != nil && response.Response != nil && response.Body != nil
				if hasBody {
					defer func() { _ = response.Body.Close() }()
				}

				if err != nil {
					return out, metadata, err
				}

				if !hasBody {
					return out, metadata, errors.New("invalid S3 response")
				}

				inspect(response.Response)
				hasResponse = true
				out.Result = new(Output)

				return out, metadata, nil
			},
		)

		_, err := operation(ctx, input, func(options *s3.Options) {
			options.RetryMaxAttempts = 1
			options.APIOptions = append(options.APIOptions, func(stack *middleware.Stack) error {
				_, err := stack.Deserialize.Swap(decode.ID(), decode)
				return err
			})
		})
		if err == nil && !hasResponse {
			return errors.New("missing S3 response")
		}

		return err
	}
}
