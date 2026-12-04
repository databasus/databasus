package agentapi

import (
	"net/http"
)

// verificationBackupStreamResponse aborts the connection when the stream fails after its headers.
// A response that ended cleanly would hand the agent a truncated archive that looks whole, and the
// agent would blame the backup for it.
type verificationBackupStreamResponse struct {
	response StreamVerificationBackup200ApplicationoctetStreamResponse
}

func (stream verificationBackupStreamResponse) VisitStreamVerificationBackupResponse(writer http.ResponseWriter) error {
	if err := stream.response.VisitStreamVerificationBackupResponse(writer); err != nil {
		panic(http.ErrAbortHandler)
	}

	return nil
}
