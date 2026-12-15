package s3

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

func TestStorageClass(t *testing.T) {
	t.Parallel()

	for _, storageClass := range []string{"", "COLD", "DEEP_ARCHIVE"} {
		className := storageClass
		if className == "" {
			className = "empty"
		}
		t.Run("forwards the configured class without substitution when it is "+className, func(t *testing.T) {
			t.Parallel()
			address := providertest.GetAddress(containers.StartMinio(t))
			rawClient := newRawClient(t, address)
			createTestBucket(t, rawClient)
			isRejected := storageClass != ""
			proxy := providertest.StartS3ClassProxy(t, "http://"+address, isRejected)
			testedBucket := newTestBucket(t, Settings{
				Bucket:       testBucketName,
				Region:       containers.MinioRegion,
				Endpoint:     proxy.URL,
				StorageClass: storageClass,
			})

			uploadError := testedBucket.provider.SaveFile(
				t.Context(),
				testedBucket.access("payload"),
				strings.NewReader("payload"),
			)
			connectionError := testedBucket.provider.TestConnection(t.Context(), testedBucket.location())

			if isRejected {
				require.Error(t, uploadError)
				assert.Contains(t, uploadError.Error(), "The storage class is not supported")
				require.Error(t, connectionError)
				assert.Contains(t, connectionError.Error(), "The storage class is not supported")
			} else {
				require.NoError(t, uploadError)
				require.NoError(t, connectionError)
				assert.Equal(t, "payload", string(readWholeFile(t, testedBucket, "payload")))
			}

			writes := proxy.GetWrites()
			if isRejected {
				require.Len(t, writes, 2)
			} else {
				require.Len(t, writes, 5)
			}
			for _, write := range writes {
				header := write.Header
				if storageClass == "" {
					assert.NotContains(t, header, "X-Amz-Storage-Class")
				} else {
					assert.Equal(t, storageClass, header.Get("X-Amz-Storage-Class"))
				}
			}
		})
	}

	for _, class := range []string{"STANDARD", "GLACIER_IR", ""} {
		t.Run("preserves the class only on creation with "+class, func(t *testing.T) {
			t.Parallel()
			address := providertest.GetAddress(containers.StartMinio(t))
			createTestBucket(t, newRawClient(t, address))
			proxy := providertest.StartS3ClassProxy(t, "http://"+address, false)
			target := newTestBucket(
				t,
				Settings{
					Bucket:       testBucketName,
					Region:       containers.MinioRegion,
					Endpoint:     proxy.URL,
					StorageClass: class,
				},
			)
			content := strings.Repeat("x", defaultInnerPartSize+1)
			require.NoError(
				t,
				target.provider.SaveFile(t.Context(), target.access("payload"), strings.NewReader(content)),
			)
			require.Equal(t, content, string(readWholeFile(t, target, "payload")))
			require.NoError(t, target.provider.TestConnection(t.Context(), target.location()))
			writes := proxy.GetWrites()
			var operations []string
			for _, write := range writes {
				operation := write.Operation
				if operation == "PutObject" && strings.HasSuffix(write.Path, "payload.parts") {
					operation = "manifest"
				}
				operations = append(operations, operation)
				if (write.Operation == "CreateMultipartUpload" || write.Operation == "PutObject") && class != "" {
					assert.Equal(t, []string{class}, write.Header.Values("X-Amz-Storage-Class"))
				} else {
					assert.NotContains(t, write.Header, "X-Amz-Storage-Class")
				}
			}
			require.Equal(
				t,
				[]string{
					"CreateMultipartUpload",
					"UploadPart",
					"UploadPart",
					"CompleteMultipartUpload",
					"manifest",
					"PutObject",
					"CreateMultipartUpload",
					"UploadPart",
					"CompleteMultipartUpload",
				},
				operations,
			)
		})
	}
}
