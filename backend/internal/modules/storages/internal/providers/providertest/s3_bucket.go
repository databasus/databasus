package providertest

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/xml"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

type S3Object struct {
	Key string
	ID  string `xml:"VersionId"`
}

// MinIO cannot schedule failures and inventory changes between individual requests.
type S3Bucket struct {
	activeRequests             sync.RWMutex
	Connections                atomic.Int32
	RequestCount               atomic.Int32
	Versions, Markers, Uploads []S3Object
	HasObjectLock              bool
	IsTLS                      bool
	Held                       string
	Retention                  map[string]time.Time
	Versioning                 string
	PageSize                   int

	DeniedReads     []string
	ListingOverride map[string]string
	PolicyOverride  map[string]string
	Respond         func(http.ResponseWriter, *http.Request) bool
	Before          func(*http.Request) int
	AfterDelete     func()
	Commit          func(http.ResponseWriter, string)
	DefaultRule     string
	ReadContent     string
	WaitForReads    <-chan struct{}
	DenyDelete      func(S3Object) bool
	KeepVersion     string
	MissingVersion  string
	MarkerSignal    string
	Deleted         []S3Object
	Aborted         []string
	Requests        map[string]int
}

func (b *S3Bucket) Start(t *testing.T) *httptest.Server {
	t.Helper()
	b.Requests = make(map[string]int)
	b.Retention = make(map[string]time.Time)

	var mu sync.Mutex
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b.activeRequests.RLock()
		defer b.activeRequests.RUnlock()

		b.RequestCount.Add(1)

		if b.WaitForReads != nil && r.Method == http.MethodGet && objectKey(r) != "" {
			select {
			case <-b.WaitForReads:
			case <-r.Context().Done():
				return
			}
		}

		mu.Lock()
		defer mu.Unlock()
		assert.Empty(t, r.Header.Get("X-Amz-Bypass-Governance-Retention"))
		w.Header().Set("Content-Type", "application/xml")
		query := r.URL.Query()
		for field := range query {
			b.Requests[field]++
		}

		if b.Respond != nil && b.Respond(w, r) {
			return
		}

		if b.Before != nil {
			if status := b.Before(r); status != 0 {
				w.WriteHeader(status)
				if status == 404 {
					_, _ = io.WriteString(w, "<Error><Code>NoSuchKey</Code></Error>")
				}
				return
			}
		}

		for operation, body := range b.PolicyOverride {
			if query.Has(operation) {
				if operation == "object-lock" {
					w.WriteHeader(http.StatusNotFound)
				}
				root := map[string]string{"object-lock": "Error", "legal-hold": "LegalHold", "retention": "Retention"}[operation]
				writeResult(w, root, struct {
					Body string `xml:",innerxml"`
				}{body})
				return
			}
		}

		for _, operation := range b.DeniedReads {
			if r.Method == http.MethodGet && query.Has(operation) {
				w.WriteHeader(http.StatusForbidden)
				_, _ = io.WriteString(w, "<Error><Code>AccessDenied</Code></Error>")
				return
			}
		}

		switch {
		case query.Has("versioning"):
			switch b.Versioning {
			case "":
				w.WriteHeader(403)
			case "Unversioned":
				_, _ = io.WriteString(w, "<VersioningConfiguration/>")
			default:
				writeResult(w, "VersioningConfiguration", struct{ Status string }{b.Versioning})
			}
		case query.Has("delete"):
			b.remove(t, w, r)
		case query.Has("uploadId") && r.Method == http.MethodDelete:
			id := query.Get("uploadId")
			b.Aborted = append(b.Aborted, id)
			upload := S3Object{Key: objectKey(r), ID: id}
			if !slices.Contains(b.Uploads, upload) {
				w.WriteHeader(404)
				return
			}
			b.Uploads = withoutObject(b.Uploads, upload)
			w.WriteHeader(204)
		case r.Method == http.MethodDelete:
			obj := S3Object{Key: objectKey(r), ID: query.Get("versionId")}
			b.Deleted = append(b.Deleted, obj)

			if b.DenyDelete != nil && b.DenyDelete(obj) {
				w.WriteHeader(403)
				return
			}

			switch {
			case obj.ID != "":
				if obj.ID != b.KeepVersion {
					b.Versions = withoutObject(b.Versions, obj)
				}
			case b.MarkerSignal == "" || b.MarkerSignal == "false":
				b.Versions = slices.DeleteFunc(b.Versions, func(v S3Object) bool { return v.Key == obj.Key })
			default:
				b.Markers = append(b.Markers, S3Object{Key: obj.Key, ID: "hidden"})
			}

			switch b.MarkerSignal {
			case "DeleteMarkerVersionId":
				w.Header().Set("X-Amz-Version-Id", "hidden")
			case "DeleteMarker":
				w.Header().Set("X-Amz-Delete-Marker", "true")
			case "conflicting":
				w.Header().Add("X-Amz-Delete-Marker", "false")
				w.Header().Add("X-Amz-Delete-Marker", "true")
			case "false", "malformed":
				w.Header().Set("X-Amz-Delete-Marker", b.MarkerSignal)
			}

			if b.AfterDelete != nil {
				b.AfterDelete()
			}

			w.WriteHeader(204)
		case r.Method == http.MethodPost || r.Method == http.MethodPut:
			b.writeChunk(w, r)
		case query.Has("versions") || query.Has("list-type") || query.Has("uploads"):
			b.list(w, r)
		case query.Has("object-lock"):
			if !b.HasObjectLock {
				w.WriteHeader(404)
				_, _ = io.WriteString(w, "<Error><Code>ObjectLockConfigurationNotFoundError</Code></Error>")
				return
			}
			writeResult(w, "ObjectLockConfiguration", struct {
				ObjectLockEnabled string
				Rule              string `xml:",innerxml"`
			}{ObjectLockEnabled: "Enabled", Rule: b.DefaultRule})
		case query.Has("retention"):
			if until := b.Retention[query.Get("versionId")]; !until.IsZero() {
				mode := "GOVERNANCE"
				if b.Commit != nil {
					mode = "COMPLIANCE"
				}
				writeResult(w, "Retention",
					struct{ Mode, RetainUntilDate string }{mode, until.UTC().Format(time.RFC3339)},
				)
				return
			}
			_, _ = io.WriteString(w, "<Retention/>")
		case query.Has("legal-hold") || r.Method == http.MethodHead:
			id := query.Get("versionId")
			status := "OFF"
			if id == b.Held {
				status = "ON"
			}
			if r.Method == http.MethodHead {
				w.Header().Set("X-Amz-Version-Id", id)
				w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
				w.Header().Set("Content-Length", "1")

				return
			}
			writeResult(w, "LegalHold", struct{ Status string }{status})
		case r.Method == http.MethodGet && objectKey(r) != "":
			key := objectKey(r)
			if hasKey(b.Markers, key) || !hasKey(b.Versions, key) {
				w.WriteHeader(404)
				return
			}
			if b.ReadContent != "" {
				version := query.Get("versionId")
				if version != "" && slices.Contains(b.Versions, S3Object{Key: key, ID: version}) {
					w.Header().Set("X-Amz-Version-Id", version)
				}

				w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
				w.Header().Set("Content-Type", "application/octet-stream")
				_, _ = io.Copy(w, strings.NewReader(b.ReadContent))
				return
			}
			_, _ = io.WriteString(w, "surviving version")
		default:
			t.Errorf("unexpected S3 request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(400)
		}
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			b.Connections.Add(1)
		}
	}

	if b.IsTLS {
		server.StartTLS()
	} else {
		server.Start()
	}

	t.Cleanup(server.Close)

	return server
}

// After a disconnect the client can return before the server finishes the request.
func (b *S3Bucket) WaitForRequests() {
	b.activeRequests.Lock()
	b.activeRequests.Unlock() //nolint:staticcheck // SA2001: the exclusive lock only waits for active handlers to release their read locks.
}

func writeResult(w http.ResponseWriter, root string, result any) {
	_ = xml.NewEncoder(w).EncodeElement(result, xml.StartElement{Name: xml.Name{Local: root}})
}

func objectKey(r *http.Request) string {
	_, key, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
	return key
}

func (b *S3Bucket) writeChunk(w http.ResponseWriter, r *http.Request) {
	key := objectKey(r)
	switch {
	case r.Method == http.MethodPut:
		_, _ = io.Copy(io.Discard, r.Body)
		if b.Commit != nil && !r.URL.Query().Has("partNumber") {
			b.Commit(w, key)
		}
		w.Header().Set("ETag", `"chunk"`)
	case r.URL.Query().Has("uploads"):
		b.Uploads = append(b.Uploads, S3Object{Key: key, ID: key})
		writeResult(w, "InitiateMultipartUploadResult", struct {
			Key      string
			UploadID string `xml:"UploadId"`
		}{key, key})
	default:
		upload := S3Object{Key: key, ID: r.URL.Query().Get("uploadId")}
		if !slices.Contains(b.Uploads, upload) {
			w.WriteHeader(404)
			return
		}
		b.Uploads = withoutObject(b.Uploads, upload)
		if b.Commit != nil {
			b.Commit(w, key)
		} else {
			b.Versions = append(b.Versions, S3Object{Key: key, ID: "chunk"})
		}
		writeResult(w, "CompleteMultipartUploadResult", struct{ Bucket, Key, ETag string }{"backups", key, "chunk"})
	}
}

func (b *S3Bucket) list(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	root, cursor := "ListVersionsResult", query.Get("version-id-marker")
	objects := slices.Concat(b.Versions, b.Markers)
	switch {
	case query.Has("uploads"):
		root, cursor = "ListMultipartUploadsResult", query.Get("upload-id-marker")
		objects = slices.Clone(b.Uploads)
	case query.Has("list-type"):
		root, cursor = "ListBucketResult", query.Get("continuation-token")
		objects = slices.DeleteFunc(
			slices.Clone(b.Versions),
			func(version S3Object) bool { return hasKey(b.Markers, version.Key) },
		)
	}

	prefix := query.Get("prefix")
	objects = slices.DeleteFunc(objects, func(obj S3Object) bool { return !strings.HasPrefix(obj.Key, prefix) })

	for operation, body := range b.ListingOverride {
		if query.Has(operation) {
			writeResult(w, root, struct {
				Prefix string
				Body   string `xml:",innerxml"`
			}{prefix, body})
			return
		}
	}
	slices.SortStableFunc(objects, func(a, b S3Object) int { return strings.Compare(a.Key, b.Key) })
	if cursor != "" {
		index := slices.Index(objects, S3Object{Key: query.Get("key-marker"), ID: cursor})
		if query.Has("list-type") {
			index = slices.IndexFunc(objects, func(obj S3Object) bool { return obj.Key == cursor })
		}
		if index < 0 {
			w.WriteHeader(400)
			return
		}
		objects = objects[index+1:]
	}
	type listedObject struct {
		XMLName   xml.Name
		Key       string
		VersionID string `xml:"VersionId,omitempty"`
		UploadID  string `xml:"UploadId,omitempty"`
	}
	page := struct {
		Prefix                string
		IsTruncated           bool
		NextKeyMarker         string `xml:",omitempty"`
		NextVersionID         string `xml:"NextVersionIdMarker,omitempty"`
		NextUploadID          string `xml:"NextUploadIdMarker,omitempty"`
		NextContinuationToken string `xml:",omitempty"`
		Objects               []listedObject
	}{Prefix: prefix, IsTruncated: b.PageSize > 0 && len(objects) > b.PageSize}
	if page.IsTruncated {
		objects = objects[:b.PageSize]
		last := objects[len(objects)-1]
		switch {
		case query.Has("list-type"):
			page.NextContinuationToken = last.Key
		case query.Has("uploads"):
			page.NextKeyMarker, page.NextUploadID = last.Key, last.ID
		default:
			page.NextKeyMarker, page.NextVersionID = last.Key, last.ID
		}
	}
	for _, object := range objects {
		entry := listedObject{Key: object.Key}
		switch {
		case query.Has("list-type"):
			entry.XMLName.Local = "Contents"
		case query.Has("uploads"):
			entry.XMLName.Local, entry.UploadID = "Upload", object.ID
		default:
			entry.XMLName.Local, entry.VersionID = "Version", object.ID
			if slices.Contains(b.Markers, object) {
				entry.XMLName.Local = "DeleteMarker"
			}
		}
		page.Objects = append(page.Objects, entry)
	}
	writeResult(w, root, page)
}

func hasKey(objects []S3Object, key string) bool {
	return slices.ContainsFunc(objects, func(object S3Object) bool { return object.Key == key })
}

func withoutObject(objects []S3Object, target S3Object) []S3Object {
	return slices.DeleteFunc(objects, func(object S3Object) bool { return object == target })
}

func (b *S3Bucket) remove(t *testing.T, w http.ResponseWriter, r *http.Request) {
	t.Helper()
	var batch struct {
		Objects []S3Object `xml:"Object"`
	}
	payload, err := io.ReadAll(r.Body)
	if err != nil {
		t.Errorf("cannot read S3 delete: %v", err)
		w.WriteHeader(400)
		return
	}

	// S3-compatible servers may require Content-MD5 for batch deletion.
	// nosemgrep: go.lang.security.audit.crypto.use_of_weak_crypto.use-of-md5
	digest := md5.Sum(payload)
	assert.Equal(t, base64.StdEncoding.EncodeToString(digest[:]), r.Header.Get("Content-MD5"))

	if err := xml.Unmarshal(payload, &batch); err != nil {
		t.Errorf("invalid S3 delete: %v", err)
		w.WriteHeader(400)
		return
	}
	assert.NotEmpty(t, batch.Objects)
	assert.LessOrEqual(t, len(batch.Objects), 1000)
	type outcome struct {
		XMLName   xml.Name
		Key       string
		VersionID string `xml:"VersionId,omitempty"`
		Code      string `xml:",omitempty"`
		Message   string `xml:",omitempty"`
	}
	var reply struct{ Results []outcome }
	for _, obj := range batch.Objects {
		assert.NotEmpty(t, obj.ID, "only exact versions can be deleted in batches")

		b.Deleted = append(b.Deleted, obj)
		result := outcome{Key: obj.Key, VersionID: obj.ID}
		result.XMLName.Local = "Deleted"

		if b.DenyDelete != nil && b.DenyDelete(obj) {
			result.XMLName.Local = "Error"
			result.Code = "AccessDenied"
			result.Message = "https://example.com?X-Amz-Signature=secret"
			reply.Results = append(reply.Results, result)
			continue
		}

		if obj.ID != b.KeepVersion {
			if obj.ID == b.MissingVersion {
				result.XMLName.Local = "Error"
				result.Code = "NoSuchKey"
			}

			b.Versions = withoutObject(b.Versions, obj)
			b.Markers = withoutObject(b.Markers, obj)
		}

		reply.Results = append(reply.Results, result)
	}
	if b.AfterDelete != nil {
		b.AfterDelete()
	}
	writeResult(w, "DeleteResult", reply)
}
