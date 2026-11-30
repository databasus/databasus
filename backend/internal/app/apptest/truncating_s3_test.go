package apptest

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	containers "databasus-backend/internal/lib/testcontainers"
)

func TestTruncatingS3(t *testing.T) {
	t.Parallel()

	t.Run("cuts an object read after the given bytes and passes whole reads and writes after recovery",
		func(t *testing.T) {
			t.Parallel()
			endpoint := containers.StartMinio(t)
			directClient := newMinioClient(t, fmt.Sprintf("%s:%d", endpoint.Host, endpoint.Port))
			bucket := "truncating-" + uuid.NewString()
			require.NoError(t, directClient.MakeBucket(t.Context(), bucket,
				minio.MakeBucketOptions{Region: containers.MinioRegion}))
			storedContent := make([]byte, 64*1024)
			_, err := rand.Read(storedContent)
			require.NoError(t, err)
			_, err = directClient.PutObject(t.Context(), bucket, "stored", bytes.NewReader(storedContent),
				int64(len(storedContent)), minio.PutObjectOptions{})
			require.NoError(t, err)
			truncating := StartTruncatingS3(t, directClient.EndpointURL().String())
			proxiedClient := newMinioClient(t, strings.TrimPrefix(truncating.URL, "http://"))

			truncating.TruncateNextRead(1000)
			truncatedContent, truncatedErr := readObject(t, proxiedClient, bucket, "stored")

			require.Error(t, truncatedErr)
			assert.True(t, truncating.HasCut())
			assert.Len(t, truncatedContent, 1000)
			_, deniedErr := proxiedClient.StatObject(t.Context(), bucket, "stored", minio.StatObjectOptions{})
			assert.Equal(t, "AccessDenied", minio.ToErrorResponse(deniedErr).Code)

			truncating.Recover()
			writtenContent := make([]byte, 64*1024)
			_, err = rand.Read(writtenContent)
			require.NoError(t, err)
			_, err = proxiedClient.PutObject(t.Context(), bucket, "written", bytes.NewReader(writtenContent),
				int64(len(writtenContent)), minio.PutObjectOptions{})
			require.NoError(t, err)

			readStoredContent, err := readObject(t, proxiedClient, bucket, "stored")
			require.NoError(t, err)
			assert.Equal(t, storedContent, readStoredContent)
			readWrittenContent, err := readObject(t, proxiedClient, bucket, "written")
			require.NoError(t, err)
			assert.Equal(t, writtenContent, readWrittenContent)
		})
}

func newMinioClient(t *testing.T, address string) *minio.Client {
	t.Helper()

	client, err := minio.New(address, &minio.Options{
		Creds:  credentials.NewStaticV4(containers.MinioRootUser, containers.MinioRootPassword, ""),
		Region: containers.MinioRegion,
	})
	require.NoError(t, err)

	return client
}

func readObject(t *testing.T, client *minio.Client, bucket, objectName string) ([]byte, error) {
	t.Helper()

	object, err := client.GetObject(t.Context(), bucket, objectName, minio.GetObjectOptions{})
	require.NoError(t, err)
	defer func() {
		_ = object.Close()
	}()

	return io.ReadAll(object)
}
