package s3

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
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

type s3Inspection struct {
	key    string
	query  url.Values
	output any
}

func (b *bucket) readInspection(ctx context.Context, client *minio.Client, inspection s3Inspection) error {
	address, err := client.Presign(
		ctx,
		http.MethodGet,
		b.settings.Bucket,
		inspection.key,
		time.Minute,
		inspection.query,
	)
	if err != nil {
		return errors.New("cannot sign S3 inspection request")
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return errors.New("invalid S3 inspection request")
	}

	response, err := b.provider.transports.get(b.settings.IsSkipTLSVerify).RoundTrip(request)
	if err != nil {
		return errInspectionUnavailable
	}
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode != http.StatusOK {
		var failure struct {
			XMLName xml.Name `xml:"Error"`
			Code    xmlField
		}
		if response.StatusCode == http.StatusNotFound && inspection.query.Has("object-lock") &&
			decodeInspection(
				response.Body,
				&failure,
			) == nil && failure.Code.value == "ObjectLockConfigurationNotFoundError" {
			return errNoObjectLock
		}
		if inspection.key != "" {
			if response.StatusCode == http.StatusNotFound {
				return errMissingVersion
			}
			if response.StatusCode == http.StatusBadRequest && decodeInspection(response.Body, &failure) == nil &&
				failure.Code.value == "NoSuchObjectLockConfiguration" {
				return errUnsetPolicy
			}
		}
		if response.StatusCode == http.StatusNotImplemented && decodeInspection(response.Body, &failure) == nil &&
			failure.Code.value == "NotImplemented" {
			if strings.HasPrefix(response.Header.Get("Server"), "Garage/2.") && request.URL.Scheme == "https" &&
				!b.settings.IsSkipTLSVerify {
				return errGarageVersioningUnsupported
			}
			return errUnsupportedInspection
		}
		if response.StatusCode >= 500 || response.StatusCode == 403 || response.StatusCode == 429 {
			return fmt.Errorf("%w: HTTP %d", errInspectionRefused, response.StatusCode)
		}
		return fmt.Errorf("S3 inspection returned HTTP %d", response.StatusCode)
	}

	if err := decodeInspection(response.Body, inspection.output); err != nil {
		var networkError net.Error
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &networkError) {
			return errInspectionUnavailable
		}
		return errors.New("invalid S3 inspection response")
	}
	return nil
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
