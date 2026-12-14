package databases_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"databasus-backend/internal/app/apptest"
	apiclient "databasus-backend/internal/lib/apiclient"
	containers "databasus-backend/internal/lib/testcontainers"
	"databasus-backend/internal/lib/testwait"
)

var errScanNotEnded = errors.New("the file scan is still running")

func TestFileScan(t *testing.T) {
	t.Parallel()
	host := startFilesHost(t)
	host.RunAsRoot(t, `set -e
		mkdir -p /srv/app/node_modules
		printf '12345' > /srv/app/notes.txt
		printf '123' > /srv/app/node_modules/module.js
		printf '12' > /srv/app/debug.log`)
	largeTreeHost := startLargeTreeHost(t)

	t.Run(
		"counts what a backup holds, the total and every pattern in order when the scan completes",
		func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			filesSettings := newFilesSettings(host.Endpoint, []string{"/srv/app"})
			filesSettings.ExclusionPatterns = []string{"node_modules", "*.log", "*.tmp"}

			startedScan := startFileScan(
				t,
				tm.owner,
				newSettingsTarget(tm.workspace.Id, nil, fromFilesSettings(t, filesSettings)),
			)
			endedScan := waitForFileScanEnd(t, tm.owner, startedScan.Id)

			assert.Equal(t, apiclient.FileScanStatusCOMPLETED, endedScan.Status)
			assert.Equal(t, apiclient.FileScanSums{FileCount: 1, DirectoryCount: 1, SizeBytes: 5}, endedScan.Included)
			assert.Equal(t, apiclient.FileScanSums{FileCount: 3, DirectoryCount: 2, SizeBytes: 10}, endedScan.Total)
			assert.Equal(t, []apiclient.FileScanPatternSums{
				{
					Pattern:  "node_modules",
					Excluded: apiclient.FileScanSums{FileCount: 1, DirectoryCount: 1, SizeBytes: 3},
				},
				{Pattern: "*.log", Excluded: apiclient.FileScanSums{FileCount: 1, DirectoryCount: 0, SizeBytes: 2}},
				{Pattern: "*.tmp", Excluded: apiclient.FileScanSums{FileCount: 0, DirectoryCount: 0, SizeBytes: 0}},
			}, endedScan.ExcludedByPattern)
			assert.Zero(t, endedScan.UnreadableCount)
			assert.Nil(t, endedScan.CurrentDirectory)
			assert.Nil(t, endedScan.FailureReason)
		},
	)

	t.Run("answers 202 RUNNING and reads growing counters with the directory being read while the walk runs",
		func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			proxy := containers.StartPausingProxy(t, largeTreeHost.Endpoint, 256*1024)

			startedScan := startFileScan(t, tm.owner, largeTreeTarget(t, tm, proxy.Endpoint))
			waitUntilProxyPaused(t, proxy)
			firstRead := getFileScan(t, tm.owner, startedScan.Id)
			secondRead := getFileScan(t, tm.owner, startedScan.Id)
			proxy.Resume()
			endedScan := waitForFileScanEnd(t, tm.owner, startedScan.Id)

			assert.Equal(t, apiclient.FileScanStatusRUNNING, startedScan.Status)
			assert.Equal(t, apiclient.FileScanStatusRUNNING, firstRead.Status)
			assert.Equal(t, apiclient.FileScanStatusRUNNING, secondRead.Status)
			require.NotNil(t, secondRead.CurrentDirectory)
			assert.NotEmpty(t, *secondRead.CurrentDirectory)
			assert.Positive(t, firstRead.Total.DirectoryCount)
			assert.LessOrEqual(t, firstRead.Total.FileCount, secondRead.Total.FileCount)
			assert.LessOrEqual(t, secondRead.Total.FileCount, endedScan.Total.FileCount)
			assert.Equal(t, apiclient.FileScanStatusCOMPLETED, endedScan.Status)
			assert.Equal(t, int64(10000), endedScan.Total.FileCount)
		})

	t.Run("returns 400 invalid_request and connects nowhere when the settings are of another type", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		recorder := startConnectionRecorder(t)
		postgresSettings := newLogicalSettings(containers.Endpoint{Host: recorder.host, Port: recorder.port})

		response := requestFileScan(t, tm.owner,
			newSettingsTarget(tm.workspace.Id, nil, fromLogicalSettings(t, postgresSettings)))

		requireInvalidField(t, response.StatusCode(), response.Body, "settings.type")
		assert.Zero(t, recorder.getAcceptedCount())
	})

	t.Run(
		"returns 400 invalid_request and connects nowhere when a saved database moves to another host without the password",
		func(t *testing.T) {
			t.Parallel()
			tm := newTeam(t)
			recorder := startConnectionRecorder(t)
			savedDatabase := tm.createDatabaseNamed(t, "Saved files",
				fromFilesSettings(t, newFilesSettings(host.Endpoint, []string{"/srv/app"})))
			movedFiles := getFilesSettings(t, savedDatabase)
			movedFiles.SshConnection.Host = recorder.host
			movedFiles.SshConnection.Port = recorder.port

			response := requestFileScan(t, tm.owner,
				newSettingsTarget(tm.workspace.Id, &savedDatabase.Id, fromFilesSettings(t, movedFiles)))

			requireInvalidField(t, response.StatusCode(), response.Body, "settings.sshConnection.password")
			assert.Zero(t, recorder.getAcceptedCount())
		},
	)

	t.Run("uses the stored password when a saved database is scanned at its own host", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		savedDatabase := tm.createDatabaseNamed(t, "Saved files",
			fromFilesSettings(t, newFilesSettings(host.Endpoint, []string{"/srv/app"})))

		startedScan := startFileScan(t, tm.owner, newSettingsTarget(tm.workspace.Id, &savedDatabase.Id,
			fromFilesSettings(t, getFilesSettings(t, savedDatabase))))

		assert.Equal(t, apiclient.FileScanStatusCOMPLETED, waitForFileScanEnd(t, tm.owner, startedScan.Id).Status)
	})

	t.Run("ends FAILED naming the refused connection when nothing listens on the port", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		refusingTarget := newSettingsTarget(tm.workspace.Id, nil, fromFilesSettings(t,
			newFilesSettings(getClosedEndpoint(t), []string{"/srv/app"})))

		startedScan := startFileScan(t, tm.owner, refusingTarget)
		endedScan := waitForFileScanEnd(t, tm.owner, startedScan.Id)

		assert.Equal(t, apiclient.FileScanStatusFAILED, endedScan.Status)
		require.NotNil(t, endedScan.FailureReason)
		assert.Contains(t, *endedScan.FailureReason, apptest.GetConnectionRefusedMessage())
	})

	t.Run("ends FAILED when the server closes the connection before the SSH handshake", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		recorder := startConnectionRecorder(t)
		closingTarget := newSettingsTarget(tm.workspace.Id, nil, fromFilesSettings(t,
			newFilesSettings(containers.Endpoint{Host: recorder.host, Port: recorder.port}, []string{"/srv/app"})))

		startedScan := startFileScan(t, tm.owner, closingTarget)
		endedScan := waitForFileScanEnd(t, tm.owner, startedScan.Id)

		assert.Equal(t, apiclient.FileScanStatusFAILED, endedScan.Status)
		require.NotNil(t, endedScan.FailureReason)
		assert.NotEmpty(t, *endedScan.FailureReason)
		assert.Positive(t, recorder.getAcceptedCount())
	})

	t.Run("ends FAILED naming the path when a listed path is missing", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)

		startedScan := startFileScan(t, tm.owner, newSettingsTarget(tm.workspace.Id, nil,
			fromFilesSettings(t, newFilesSettings(host.Endpoint, []string{"/srv/app", "/srv/missing"}))))
		endedScan := waitForFileScanEnd(t, tm.owner, startedScan.Id)

		assert.Equal(t, apiclient.FileScanStatusFAILED, endedScan.Status)
		require.NotNil(t, endedScan.FailureReason)
		assert.Contains(t, *endedScan.FailureReason, "/srv/missing")
	})

	t.Run("returns 403 permission_denied when a viewer starts a scan", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		viewer := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEVIEWER)
		recorder := startConnectionRecorder(t)
		recordedTarget := newSettingsTarget(tm.workspace.Id, nil, fromFilesSettings(t,
			newFilesSettings(containers.Endpoint{Host: recorder.host, Port: recorder.port}, []string{"/srv/app"})))

		response := requestFileScan(t, viewer, recordedTarget)

		requireProblem(t, response.StatusCode(), response.Body, http.StatusForbidden,
			apiclient.ProblemCodePermissionDenied)
		assert.Zero(t, recorder.getAcceptedCount())
	})

	t.Run("returns 404 not_found when another member reads or cancels the scan", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		otherMember := tm.addMember(t, apiclient.AssignableWorkspaceRoleWORKSPACEADMIN)
		startedScan := startFileScan(t, tm.owner, smallTreeTarget(t, tm, host))

		readResponse, err := otherMember.Client.GetFileScanWithResponse(t.Context(), startedScan.Id)
		require.NoError(t, err)
		cancelResponse, err := otherMember.Client.CancelFileScanWithResponse(t.Context(), startedScan.Id)
		require.NoError(t, err)

		requireProblem(t, readResponse.StatusCode(), readResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)
		requireProblem(t, cancelResponse.StatusCode(), cancelResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)
	})

	t.Run("returns 404 not_found when the starter left the workspace", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		starter := tm.app.SignUp(t, apptest.NewTestEmail("starter"))
		addedMember := apptest.AddWorkspaceMember(t, tm.owner, tm.workspace.Id, starter.Email,
			apiclient.AssignableWorkspaceRoleWORKSPACEMEMBER)
		startedScan := startFileScan(t, starter, smallTreeTarget(t, tm, host))
		removeResponse, err := tm.owner.Client.RemoveWorkspaceMemberWithResponse(t.Context(), addedMember.Id)
		require.NoError(t, err)
		require.Less(t, removeResponse.StatusCode(), 300, string(removeResponse.Body))

		readResponse, err := starter.Client.GetFileScanWithResponse(t.Context(), startedScan.Id)

		require.NoError(t, err)
		requireProblem(t, readResponse.StatusCode(), readResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)
	})

	t.Run("cancels the running scan of the user when the user starts another", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		proxy := containers.StartPausingProxy(t, largeTreeHost.Endpoint, 256*1024)
		firstScan := startFileScan(t, tm.owner, largeTreeTarget(t, tm, proxy.Endpoint))
		waitUntilProxyPaused(t, proxy)

		secondScan := startFileScan(t, tm.owner, smallTreeTarget(t, tm, host))
		proxy.Resume()

		assert.Equal(t, apiclient.FileScanStatusCANCELED, waitForFileScanEnd(t, tm.owner, firstScan.Id).Status)
		assert.Equal(t, apiclient.FileScanStatusCOMPLETED, waitForFileScanEnd(t, tm.owner, secondScan.Id).Status)
	})

	t.Run("answers 200 CANCELED and leaves no SFTP session when the user cancels", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		cancelledHost := startLargeTreeHost(t)
		proxy := containers.StartPausingProxy(t, cancelledHost.Endpoint, 256*1024)
		startedScan := startFileScan(t, tm.owner, largeTreeTarget(t, tm, proxy.Endpoint))
		waitUntilProxyPaused(t, proxy)

		cancelResponse, err := tm.owner.Client.CancelFileScanWithResponse(t.Context(), startedScan.Id)

		require.NoError(t, err)
		require.Equal(t, http.StatusOK, cancelResponse.StatusCode(), string(cancelResponse.Body))
		assert.Equal(t, apiclient.FileScanStatusCANCELED, cancelResponse.JSON200.Status)
		waitUntilEveryClientHungUp(t, proxy)
		proxy.Resume()
		testwait.Until(t, "the server ended the SFTP session", func(context.Context) error {
			if _, exitCode := cancelledHost.RunAs(t, "root", "pgrep -u owner sshd"); exitCode == 0 {
				return errScanNotEnded
			}

			return nil
		})
	})

	t.Run("answers a completed scan unchanged when the user cancels it", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		startedScan := startFileScan(t, tm.owner, smallTreeTarget(t, tm, host))
		completedScan := waitForFileScanEnd(t, tm.owner, startedScan.Id)

		cancelResponse, err := tm.owner.Client.CancelFileScanWithResponse(t.Context(), startedScan.Id)

		require.NoError(t, err)
		require.Equal(t, http.StatusOK, cancelResponse.StatusCode(), string(cancelResponse.Body))
		assert.Equal(t, completedScan, *cancelResponse.JSON200)
	})

	t.Run("ends FAILED naming the limit when the scan runs past its time limit", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t, apptest.WithFileScanTimeLimit(2*time.Second))
		proxy := containers.StartPausingProxy(t, largeTreeHost.Endpoint, 256*1024)
		t.Cleanup(proxy.Resume)

		startedScan := startFileScan(t, tm.owner, largeTreeTarget(t, tm, proxy.Endpoint))
		endedScan := waitForFileScanEnd(t, tm.owner, startedScan.Id)

		assert.Equal(t, apiclient.FileScanStatusFAILED, endedScan.Status)
		require.NotNil(t, endedScan.FailureReason)
		assert.Contains(t, *endedScan.FailureReason, "limit")
		waitUntilEveryClientHungUp(t, proxy)
	})

	t.Run("returns 404 not_found when the scan ended more than 10 minutes ago", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		startedScan := startFileScan(t, tm.owner, smallTreeTarget(t, tm, host))
		waitForFileScanEnd(t, tm.owner, startedScan.Id)

		tm.app.Clock.Advance(11 * time.Minute)
		readResponse, err := tm.owner.Client.GetFileScanWithResponse(t.Context(), startedScan.Id)

		require.NoError(t, err)
		requireProblem(t, readResponse.StatusCode(), readResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)
	})

	t.Run("ends the running scan FAILED when the application stops", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		proxy := containers.StartPausingProxy(t, largeTreeHost.Endpoint, 256*1024)
		t.Cleanup(proxy.Resume)
		startedScan := startFileScan(t, tm.owner, largeTreeTarget(t, tm, proxy.Endpoint))
		waitUntilProxyPaused(t, proxy)

		tm.app.StopModules()
		endedScan := waitForFileScanEnd(t, tm.owner, startedScan.Id)

		assert.Equal(t, apiclient.FileScanStatusFAILED, endedScan.Status)
		require.NotNil(t, endedScan.FailureReason)
		assert.Contains(t, *endedScan.FailureReason, "stopping")
	})

	t.Run("returns 404 not_found when the scan was started before a restart", func(t *testing.T) {
		t.Parallel()
		tm := newTeam(t)
		startedScan := startFileScan(t, tm.owner, smallTreeTarget(t, tm, host))
		waitForFileScanEnd(t, tm.owner, startedScan.Id)

		tm.app.RestartModules(t)
		readResponse, err := tm.owner.Client.GetFileScanWithResponse(t.Context(), startedScan.Id)

		require.NoError(t, err)
		requireProblem(t, readResponse.StatusCode(), readResponse.Body, http.StatusNotFound,
			apiclient.ProblemCodeNotFound)
	})
}

// startLargeTreeHost holds 500 directories of 20 files each, so a walk takes many listings.
func startLargeTreeHost(t *testing.T) containers.SqliteHost {
	t.Helper()

	host := startFilesHost(t)
	host.RunAsRoot(t, `set -e
		for d in $(seq 1 500); do mkdir -p /srv/big/d$d && cd /srv/big/d$d && touch $(seq -f 'file-%g' 1 20); done`)

	return host
}

func smallTreeTarget(t *testing.T, tm team, host containers.SqliteHost) apiclient.DatabaseSettingsTarget {
	t.Helper()

	return newSettingsTarget(
		tm.workspace.Id,
		nil,
		fromFilesSettings(t, newFilesSettings(host.Endpoint, []string{"/srv/app"})),
	)
}

func largeTreeTarget(t *testing.T, tm team, endpoint containers.Endpoint) apiclient.DatabaseSettingsTarget {
	t.Helper()

	return newSettingsTarget(
		tm.workspace.Id,
		nil,
		fromFilesSettings(t, newFilesSettings(endpoint, []string{"/srv/big"})),
	)
}

func requestFileScan(
	t *testing.T,
	session apptest.Session,
	target apiclient.DatabaseSettingsTarget,
) *apiclient.StartFileScanResponse {
	t.Helper()

	response, err := session.Client.StartFileScanWithResponse(t.Context(), target)
	require.NoError(t, err)

	return response
}

func startFileScan(t *testing.T, session apptest.Session, target apiclient.DatabaseSettingsTarget) apiclient.FileScan {
	t.Helper()

	response := requestFileScan(t, session, target)
	require.Equal(t, http.StatusAccepted, response.StatusCode(), string(response.Body))

	return *response.JSON202
}

func getFileScan(t *testing.T, session apptest.Session, fileScanID uuid.UUID) apiclient.FileScan {
	t.Helper()

	response, err := session.Client.GetFileScanWithResponse(t.Context(), fileScanID)
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, response.StatusCode(), string(response.Body))

	return *response.JSON200
}

func waitForFileScanEnd(t *testing.T, session apptest.Session, fileScanID uuid.UUID) apiclient.FileScan {
	t.Helper()

	var endedScan apiclient.FileScan
	testwait.Until(t, "the file scan ended", func(context.Context) error {
		endedScan = getFileScan(t, session, fileScanID)
		if endedScan.Status == apiclient.FileScanStatusRUNNING {
			return errScanNotEnded
		}

		return nil
	})

	return endedScan
}

func waitUntilProxyPaused(t *testing.T, proxy containers.PausingProxy) {
	t.Helper()

	testwait.Until(t, "the proxy paused the transfer", func(context.Context) error {
		if !proxy.IsPaused() {
			return errScanNotEnded
		}

		return nil
	})
}

// waitUntilEveryClientHungUp proves that Databasus closed its SSH connection while the paused proxy
// still held the walk, so the walk could not have ended it by finishing.
func waitUntilEveryClientHungUp(t *testing.T, proxy containers.PausingProxy) {
	t.Helper()

	testwait.Until(t, "databasus closed its ssh connection", func(context.Context) error {
		if !proxy.HasEveryClientHungUp() {
			return errScanNotEnded
		}

		return nil
	})
}

// getClosedEndpoint is a local port nothing listens on, so a connection to it is refused.
func getClosedEndpoint(t *testing.T) containers.Endpoint {
	t.Helper()

	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)

	listenerAddress, isTCPAddress := listener.Addr().(*net.TCPAddr)
	require.True(t, isTCPAddress)
	require.NoError(t, listener.Close())

	return containers.Endpoint{Host: listenerAddress.IP.String(), Port: listenerAddress.Port}
}
