package apptest

import (
	"bytes"
	"os"
	"testing"

	"github.com/google/uuid"

	"databasus-backend/internal/lib/crypto"
)

// EncryptSecret encrypts the value with the master key of the instance, as the application stores
// a secret. A test uses it to write a row in a shape an older release stored.
func (a *App) EncryptSecret(tb testing.TB, plaintext string) string {
	tb.Helper()

	masterKey, err := crypto.OpenOrCreateMasterKey(a.secretKeyPath)
	if err != nil {
		tb.Fatalf("open the master key of the test application: %v", err)
	}

	encryptedValue, err := crypto.NewFieldEncryptor(masterKey).Encrypt(plaintext)
	if err != nil {
		tb.Fatalf("encrypt the secret: %v", err)
	}

	return encryptedValue
}

// DecryptSecret decrypts a value the application stored with the master key of the instance, so a
// test can show that a stored secret is the one the user entered.
func (a *App) DecryptSecret(tb testing.TB, encryptedValue string) string {
	tb.Helper()

	masterKey, err := crypto.OpenOrCreateMasterKey(a.secretKeyPath)
	if err != nil {
		tb.Fatalf("open the master key of the test application: %v", err)
	}

	plaintext, err := crypto.NewFieldEncryptor(masterKey).Decrypt(encryptedValue)
	if err != nil {
		tb.Fatalf("decrypt the secret: %v", err)
	}

	return plaintext
}

// ReadMasterKeyFile returns the exact bytes of the installed master key file, so a test can compare
// an exported key with it.
func (a *App) ReadMasterKeyFile(tb testing.TB) []byte {
	tb.Helper()

	content, err := os.ReadFile(a.secretKeyPath)
	if err != nil {
		tb.Fatalf("read the master key file of the test application: %v", err)
	}

	return content
}

// EncryptStoredFile encrypts the bytes of a stored file with the master key of the instance and the
// file's ID, as the application encrypts a file it writes to a storage.
func (a *App) EncryptStoredFile(tb testing.TB, fileID uuid.UUID, plainBytes []byte) []byte {
	tb.Helper()

	masterKey, err := crypto.OpenOrCreateMasterKey(a.secretKeyPath)
	if err != nil {
		tb.Fatalf("open the master key of the test application: %v", err)
	}

	var encryptedFile bytes.Buffer

	writer, _, err := crypto.NewEncryptingWriter(&encryptedFile, masterKey, fileID)
	if err != nil {
		tb.Fatalf("start encrypting the stored file: %v", err)
	}

	if _, err := writer.Write(plainBytes); err != nil {
		tb.Fatalf("encrypt the stored file: %v", err)
	}

	if err := writer.Close(); err != nil {
		tb.Fatalf("finish encrypting the stored file: %v", err)
	}

	return encryptedFile.Bytes()
}
