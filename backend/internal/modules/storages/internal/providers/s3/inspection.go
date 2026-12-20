package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"regexp"
	"slices"
	"strings"
)

type xmlField struct {
	value     string
	isPresent bool
}

func (field *xmlField) UnmarshalXML(decoder *xml.Decoder, start xml.StartElement) error {
	if field.isPresent {
		return errors.New("duplicate S3 field")
	}
	field.isPresent = true
	var scalar struct {
		Text     string     `xml:",chardata"`
		Children []struct{} `xml:",any"`
	}
	if err := decoder.DecodeElement(&scalar, &start); err != nil {
		return err
	}
	if len(scalar.Children) != 0 {
		return errors.New("nested S3 scalar")
	}
	field.value = scalar.Text
	return nil
}

func (b *bucket) readInspection(ctx context.Context, request responseInspection, output any) error {
	var decision error
	err := request(ctx, func(response *http.Response) { decision = b.checkInspection(response, output) })
	if err != nil {
		return errInspectionUnavailable
	}

	return decision
}

var b2Endpoint = regexp.MustCompile(`^https://s3\.[a-z0-9-]+\.backblazeb2\.com(:443)?/?$`)

func (b *bucket) checkInspection(response *http.Response, output any) error {
	if response.StatusCode != http.StatusOK {
		query := response.Request.URL.Query()
		var failure struct {
			XMLName xml.Name `xml:"Error"`
			Code    xmlField
		}

		hasCode := func(codes ...string) bool {
			return decodeInspection(response.Body, &failure) == nil && slices.Contains(codes, failure.Code.value) &&
				hasConsistentErrorHeaders(response, failure.Code.value)
		}

		if response.StatusCode == http.StatusNotFound && query.Has("object-lock") &&
			hasCode("ObjectLockConfigurationNotFoundError") {
			return errNoObjectLock
		}

		if query.Has("versionId") {
			unsetCodes := []string{"NoSuchObjectLockConfiguration"}

			if response.StatusCode == http.StatusNotFound && !b.settings.IsSkipTLSVerify &&
				b2Endpoint.MatchString(b.settings.Endpoint) {
				unsetCodes = append(unsetCodes, "ObjectLockConfigurationNotFoundError")
			}

			if (query.Has("legal-hold") || query.Has("retention")) &&
				(response.StatusCode == http.StatusBadRequest || response.StatusCode == http.StatusNotFound) &&
				hasCode(unsetCodes...) {
				return errUnsetPolicy
			}

			if response.StatusCode == http.StatusNotFound {
				return errMissingVersion
			}
		}

		isPolicy := query.Has("object-lock") || query.Has("legal-hold") || query.Has("retention")
		if isPolicy && response.StatusCode == http.StatusForbidden && HasS3Error(response, s3ErrCodeAccessDenied) {
			return errors.Join(errInspectionRefused, errPermissionDenied, errRestrictedPolicy)
		}

		if response.StatusCode == http.StatusNotImplemented && HasS3Error(response, "NotImplemented") {
			if query.Has("versioning") && strings.HasPrefix(response.Header.Get("Server"), "Garage/2.") &&
				response.Request.URL.Scheme == "https" &&
				!b.settings.IsSkipTLSVerify {
				return errGarageVersioningUnsupported
			}
			return errUnsupportedInspection
		}

		if response.StatusCode == 403 {
			return errors.Join(errInspectionRefused, errPermissionDenied)
		}

		if isInspectionRefused(response.StatusCode) {
			return fmt.Errorf("%w: HTTP %d", errInspectionRefused, response.StatusCode)
		}
		return fmt.Errorf("S3 inspection returned HTTP %d", response.StatusCode)
	}

	if !hasConsistentErrorHeaders(response, "") {
		return errInspectionUnavailable
	}

	if err := decodeInspection(response.Body, output); err != nil {
		var networkError net.Error
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &networkError) {
			return errInspectionUnavailable
		}
		return errors.New("invalid S3 inspection response")
	}
	return nil
}

func hasConsistentErrorHeaders(response *http.Response, code string) bool {
	for _, name := range []string{"X-Amz-Error-Code", "X-Amzn-Errortype", "X-Minio-Error-Code"} {
		for _, value := range response.Header.Values(name) {
			if code == "" || value != code {
				return false
			}
		}
	}

	return true
}

func decodeInspection(body io.Reader, output any) error {
	decoder := xml.NewDecoder(body)
	hasRoot := false
	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) && hasRoot {
			return nil
		}
		if err != nil {
			return err
		}
		switch element := token.(type) {
		case xml.StartElement:
			if hasRoot {
				return errors.New("invalid S3 inspection root")
			}
			if err := decoder.DecodeElement(output, &element); err != nil {
				return err
			}
			hasRoot = true
		case xml.CharData:
			if strings.TrimSpace(string(element)) != "" {
				return errors.New("unexpected text outside S3 inspection root")
			}
		case xml.Directive:
			return errors.New("unexpected S3 inspection directive")
		}
	}
}

func isInspectionRefused(status int) bool {
	return status >= 500 || status == 403 || status == 429
}

var algorithmParameter = regexp.MustCompile(`\bX-Amz-Algorithm\b`)

func HasS3Error(response *http.Response, code string) bool {
	var failure struct {
		XMLName xml.Name `xml:"Error"`
		Code    xmlField
		Message xmlField
		History []struct{} `xml:"Version"`
		Markers []struct{} `xml:"DeleteMarker"`
	}

	if !hasConsistentErrorHeaders(response, code) || decodeInspection(response.Body, &failure) != nil ||
		failure.Code.value != code || len(failure.History)+len(failure.Markers) > 0 {
		return false
	}

	return code != "InvalidArgument" ||
		(algorithmParameter.MatchString(failure.Message.value) && !strings.Contains(failure.Message.value, "x-id"))
}
