package restorestream

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"

	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
	"databasus-backend/internal/modules/storages"
)

// openHistoryArtifact opens a stored timeline history file back into plaintext. Its catalog row holds
// no encryption settings, so the first bytes of the file tell whether it is encrypted, and an
// encrypted file carries its salt and nonce in the header it starts with. The key is derived from the
// row's ID, so a file encrypted for another row fails to decrypt. The returned cleanup must be
// invoked by the caller.
func openHistoryArtifact(
	ctx context.Context,
	storageReader storages.StorageReader,
	masterKey *crypto.MasterKey,
	history *catalog.WalHistoryFile,
) (io.Reader, func(), error) {
	base, err := storageReader.OpenFile(ctx, history.FileName)
	if err != nil {
		return nil, nil, fmt.Errorf("open %q: %w", history.FileName, err)
	}

	cleanups := []func(){func() { _ = base.Close() }}
	runCleanup := func() {
		for _, cleanup := range slices.Backward(cleanups) {
			cleanup()
		}
	}

	bufferedReader := bufio.NewReader(base)

	prefix, err := bufferedReader.Peek(crypto.EncryptedStreamStartLen)
	if err != nil && !errors.Is(err, io.EOF) {
		runCleanup()

		return nil, nil, fmt.Errorf("read the start of %q: %w", history.FileName, err)
	}

	reader := io.Reader(bufferedReader)

	if crypto.IsEncryptedStreamStart(prefix) {
		decryptedReader, err := newHistoryDecryptingReader(bufferedReader, masterKey, history)
		if err != nil {
			runCleanup()

			return nil, nil, err
		}

		reader = decryptedReader
	}

	decompressed, closeDecompressor, err := newDecompressor(reader, catalog.BackupCompressionZstd)
	if err != nil {
		runCleanup()

		return nil, nil, fmt.Errorf("decompress %q: %w", history.FileName, err)
	}

	cleanups = append(cleanups, closeDecompressor)

	return decompressed, runCleanup, nil
}

func newHistoryDecryptingReader(
	reader io.Reader,
	masterKey *crypto.MasterKey,
	history *catalog.WalHistoryFile,
) (io.Reader, error) {
	if masterKey == nil {
		return nil, fmt.Errorf("artifact %q is encrypted but no master key was provided", history.FileName)
	}

	header, stream, err := crypto.ReadStreamHeader(reader)
	if err != nil {
		return nil, fmt.Errorf("read the encryption header of %q: %w", history.FileName, err)
	}

	return crypto.NewDecryptingReader(stream, masterKey, history.ID, header)
}
