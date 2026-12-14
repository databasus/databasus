package backuping

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/lib/crypto"
	"databasus-backend/internal/modules/backups/internal/physical/catalog"
)

func TestParentManifest(t *testing.T) {
	for _, mode := range []string{"Desktop", "Docker"} {
		t.Run("cleans up the decrypted manifest with "+mode, func(t *testing.T) {
			system := t.TempDir()
			t.Setenv("TMPDIR", system)
			spec := backupExecutionSpec{}
			root := system
			if mode == "Desktop" {
				root = t.TempDir()
				spec.PrivateTempDir = root
			}
			key, err := crypto.NewMasterKey(bytes.Repeat([]byte{1}, 32))
			require.NoError(t, err)
			spec.MasterKey = key
			id := uuid.New()
			var encrypted bytes.Buffer
			writer, header, err := crypto.NewEncryptingWriter(&encrypted, key, id)
			require.NoError(t, err)
			_, err = writer.Write([]byte("manifest"))
			require.NoError(t, err)
			require.NoError(t, writer.Close())
			spec.ParentManifest = ParentManifestRef{
				Encryption: catalog.BackupEncryptionEncrypted,
				BackupID:   id,
				Salt:       base64.StdEncoding.EncodeToString(header.Salt),
				IV:         base64.StdEncoding.EncodeToString(header.Nonce),
			}
			path, cleanup, err := stageManifest(spec, bytes.NewReader(encrypted.Bytes()), uuid.New())
			require.NoError(t, err)
			require.Equal(t, root, filepath.Dir(filepath.Dir(path)))
			body, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, "manifest", string(body))
			cleanup()
			require.NoDirExists(t, filepath.Dir(path))
			encrypted.Bytes()[encrypted.Len()-1] ^= 1
			_, _, err = stageManifest(spec, &encrypted, uuid.New())
			require.Error(t, err)
			entries, err := os.ReadDir(root)
			require.NoError(t, err)
			require.Empty(t, entries)
			if mode == "Desktop" {
				spec.PrivateTempDir = filepath.Join(root, "absent")
				_, _, err = stageManifest(spec, &encrypted, uuid.New())
				require.ErrorIs(t, err, os.ErrNotExist)
				entries, err = os.ReadDir(system)
				require.NoError(t, err)
				require.Empty(t, entries)
			}
		})
	}
}
