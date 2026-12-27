package providers_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"time"

	"github.com/minio/minio-go/v7"

	"databasus-backend/internal/lib/testreport"
	"databasus-backend/internal/modules/storages/internal/providers"
	"databasus-backend/internal/modules/storages/internal/providers/providertest"
)

const (
	singleObjectFileSize = 1024
	// multiPieceFileSize spans two 16 MiB multipart pieces of one object, the second one partial.
	multiPieceFileSize = 20 * 1024 * 1024
	// The cancelled save is stopped while its second piece is read, after the first one was uploaded.
	cancelledFileSize     = 40 * 1024 * 1024
	cancelledAfterBytes   = 20 * 1024 * 1024
	smallFileName         = "small-file"
	multiPieceFileName    = "multi-piece-file"
	cancelledSaveFileName = "cancelled-file"
)

// runObjectStorageFileCycle sends the bucket every request a backup sends: the connection test, a
// single object, a multipart object, ranged reads, deletes and the abort of a cancelled multipart
// upload, and checks that nothing of the run remains.
func runObjectStorageFileCycle(reporter testreport.Reporter, run *objectStorageRun) {
	reporter.Helper()

	ctx := reporter.Context()
	target := run.target
	location := target.getLocation(run.prefix)

	if target.service == "SUPABASE" {
		if err := target.provider.CheckDeletion(ctx, getFileAccess(location, smallFileName)); err != nil {
			run.hasBlockedRemoval = true
			reporter.Fatalf("Supabase deletion preflight failed before connection probe")
		}
	}

	run.checkHistory(ctx, reporter)

	probeLocation := target.getLocation(run.prefix + "probe/")
	started := time.Now()
	err := target.provider.TestConnection(ctx, probeLocation)
	if target.service != "" && errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
		// A second probe must never hide an object or upload left by the timed-out probe.
		run.inspect(ctx, reporter).requireEmpty(reporter, "timed-out connection test", target)
		err = target.provider.TestConnection(ctx, probeLocation)
	}

	if err != nil {
		phase := "connection"
		if probe, ok := errors.AsType[*providers.MultipartProbeError](err); ok {
			phase = probe.Stage
		}

		reporter.Fatalf(
			"%s test of %s failed after %s",
			phase,
			target.describe(),
			time.Since(started),
		)
	}

	run.inspect(ctx, reporter).requireEmpty(reporter, "connection test", target)

	for _, savedFile := range []struct {
		name string
		size int
	}{
		{smallFileName, singleObjectFileSize},
		{multiPieceFileName, multiPieceFileSize},
	} {
		content := generateObjectStorageContent(savedFile.size)
		saveObjectStorageFile(reporter, run, savedFile.name, content)
		verifyReadBack(reporter, run, savedFile.name, content)

		if err := target.provider.CheckDeletion(ctx, getFileAccess(location, savedFile.name)); err != nil {
			reporter.Fatalf("deletion preflight failed for %s in %s", savedFile.name, target.describe())
		}
	}

	run.requireBackupInventory(reporter)

	for index, fileName := range []string{smallFileName, multiPieceFileName} {
		if index > 0 || target.isR2 {
			run.checkHistory(ctx, reporter)
		}

		if err := target.provider.DeleteFile(reporter.Context(), getFileAccess(location, fileName)); err != nil {
			reporter.Fatalf("delete of %s from %s failed",
				fileName, target.describe())
		}
	}

	run.inspect(ctx, reporter).requireEmpty(reporter, "deleting the files", target)

	cancelObjectStorageSave(reporter, run)

	run.checkCancellation(ctx, reporter)
}

func saveObjectStorageFile(reporter testreport.Reporter, run *objectStorageRun, fileName string, content []byte) {
	reporter.Helper()

	target := run.target
	fileAccess := getFileAccess(target.getLocation(run.prefix), fileName)

	if err := target.provider.SaveFile(reporter.Context(), fileAccess, bytes.NewReader(content)); err != nil {
		reporter.Fatalf("save of %s (%d bytes) to %s failed",
			fileName, len(content), target.describe())
	}
}

func verifyReadBack(reporter testreport.Reporter, run *objectStorageRun, fileName string, savedContent []byte) {
	reporter.Helper()

	target := run.target
	fileAccess := getFileAccess(target.getLocation(run.prefix), fileName)

	openedFile, err := target.provider.OpenFile(reporter.Context(), fileAccess)
	if err != nil {
		reporter.Fatalf(
			"open of %s from %s failed",
			fileName,
			target.describe(),
		)
	}

	defer func() { _ = openedFile.Close() }()

	readHasher := sha256.New()

	readSize, err := io.Copy(readHasher, openedFile)
	if err != nil {
		reporter.Fatalf("read of %s from %s failed after %d bytes",
			fileName, target.describe(), readSize)
	}

	savedDigest := sha256.Sum256(savedContent)
	readDigest := hex.EncodeToString(readHasher.Sum(nil))

	if readSize != int64(len(savedContent)) || readDigest != hex.EncodeToString(savedDigest[:]) {
		reporter.Errorf("file %s read back %d bytes with SHA-256 %s from %s, but %d bytes with SHA-256 %s were saved",
			fileName, readSize, readDigest, target.describe(), len(savedContent), hex.EncodeToString(savedDigest[:]))
	}
}

// cancelObjectStorageSave cancels a save after its first pieces reached the bucket, which leaves an
// open multipart upload that the provider has to abort.
func cancelObjectStorageSave(reporter testreport.Reporter, run *objectStorageRun) {
	reporter.Helper()

	target := run.target
	ctx, cancel := context.WithCancel(reporter.Context())
	defer cancel()

	fileAccess := getFileAccess(target.getLocation(run.prefix), cancelledSaveFileName)
	cancelledFileKey := run.prefix + cancelledSaveFileName
	isPartUploadedBeforeCancel := false

	var partListingErr error

	source := providertest.NewCancelAfterReader(
		generateObjectStorageContent(cancelledFileSize),
		cancelledAfterBytes,
		func() {
			isPartUploadedBeforeCancel, partListingErr = hasUploadedPartFor(ctx, target, cancelledFileKey)
			cancel()
		},
	)

	if err := target.provider.SaveFile(ctx, fileAccess, source); err == nil {
		reporter.Errorf(
			"save of %s to %s succeeded although it was cancelled",
			cancelledSaveFileName,
			target.describe(),
		)
	}

	if partListingErr != nil {
		reporter.Errorf("could not list the uploaded parts of %s in %s before cancelling its save",
			cancelledSaveFileName, target.describe())

		return
	}

	if !isPartUploadedBeforeCancel {
		reporter.Errorf(
			"no uploaded part of %s was in %s when its save was cancelled, so the abort went unchecked",
			cancelledSaveFileName,
			target.describe(),
		)
	}
}

// hasUploadedPartFor reports whether an open multipart upload of a part object of the file already
// holds an uploaded part, so the abort that follows the cancel has data to remove.
func hasUploadedPartFor(ctx context.Context, target objectStorageTarget, fileKey string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	uploads, err := listIncompleteUploadsUnder(ctx, target, fileKey)
	if err != nil {
		return false, err
	}

	coreClient := &minio.Core{Client: target.rawClient}

	for _, upload := range uploads {
		listedParts, err := coreClient.ListObjectParts(ctx, target.settings.Bucket, upload.Key, upload.UploadID, 0, 1)
		if err != nil {
			return false, err
		}

		if upload.Key == fileKey+".part000001" && len(listedParts.ObjectParts) > 0 {
			return true, nil
		}
	}

	return false, nil
}

func getFileAccess(location providers.Location, fileName string) providers.FileAccess {
	return providers.FileAccess{Location: location, FileName: fileName, Logger: providertest.NewDiscardLogger()}
}

func generateObjectStorageContent(size int) []byte {
	content := make([]byte, size)
	_, _ = rand.Read(content)

	return content
}

func (run *objectStorageRun) requireBackupInventory(reporter testreport.Reporter) {
	reporter.Helper()

	inventory := run.inspect(reporter.Context(), reporter)
	multipart := run.prefix + multiPieceFileName
	missing := map[string]bool{
		multipart + ".part000001":  true,
		multipart + ".parts":       true,
		run.prefix + smallFileName: true,
	}

	for _, object := range inventory.objects {
		if !object.IsDeleteMarker && (object.VersionID == "" || object.IsLatest) {
			delete(missing, object.Key)

			if run.target.service == "B2_RESTRICTED" && object.Key == run.prefix+smallFileName {
				for _, policy := range []string{"object-lock", "legal-hold", "retention"} {
					if !run.target.isPolicyDenied(reporter.Context(), object, policy) {
						reporter.Fatalf("unconfirmed restricted B2 denial for %s", policy)
					}
				}
			}
		}
	}

	if len(missing) != 0 || len(inventory.objects) != 3 || len(inventory.uploads) != 0 {
		reporter.Fatalf("unexpected backup inventory under %s: %v", run.prefix, inventory.getEntries())
	}
}
