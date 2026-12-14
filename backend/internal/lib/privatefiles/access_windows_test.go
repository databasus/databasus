package privatefiles

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"
	"golang.org/x/sys/windows"
)

func TestPrivateFileAccess(t *testing.T) {
	t.Parallel()
	t.Run("keeps key files private under a readable parent", func(t *testing.T) {
		t.Parallel()
		token := startReaderCheck(t)
		if token == 0 {
			return
		}
		parent := t.TempDir()
		var system [32]uint16
		require.NoError(
			t,
			windows.GetVolumeInformation(
				windows.StringToUTF16Ptr(filepath.VolumeName(parent)+"\\"),
				nil,
				0,
				nil,
				nil,
				nil,
				&system[0],
				32,
			),
		)
		require.Equal(t, "NTFS", windows.UTF16ToString(system[:]))
		require.True(t, windows.GetCurrentProcessToken().IsElevated())
		var owner [16]uintptr
		var size uint32
		require.NoError(
			t,
			windows.GetTokenInformation(
				windows.GetCurrentProcessToken(),
				windows.TokenOwner,
				(*byte)(unsafe.Pointer(&owner[0])),
				128,
				&size,
			),
		)
		require.Equal(t, "S-1-5-32-544", (*(**windows.SID)(unsafe.Pointer(&owner[0]))).String())
		user, err := token.GetTokenUser()
		require.NoError(t, err)
		grantRead(t, parent)
		control := filepath.Join(parent, "public")
		require.NoError(t, os.WriteFile(control, []byte("public"), 0o600))
		require.NoError(t, readAs(token, control))

		credentials, err := NewTempDirectory(parent, "credentials")
		require.NoError(t, err)
		credential := filepath.Join(credentials, "password")
		require.NoError(t, WriteCredential(credential, []byte("secret")))
		require.ErrorIs(t, readAs(token, credential), os.ErrPermission)
		empty, err := Create(filepath.Join(credentials, "empty"))
		require.NoError(t, err)
		grantRead(t, empty.Name())
		require.ErrorIs(t, writeVerified(empty, []byte("secret")), os.ErrPermission)
		info, err := empty.Stat()
		require.NoError(t, err)
		require.Zero(t, info.Size())
		require.NoError(t, empty.Close())
		grantRead(t, credentials)
		require.ErrorIs(t, WriteCredential(filepath.Join(credentials, "refused"), []byte("secret")), os.ErrPermission)
		directory := filepath.Join(parent, "operation")
		require.NoError(t, EnsureDirectory(directory))
		staged := filepath.Join(directory, "master.key")
		installed := filepath.Join(parent, "secret.key")
		require.NoError(t, Write(staged, []byte(newContents)))
		if slices.Contains(os.Args, "pause") {
			require.NoError(t, os.WriteFile(filepath.Join(os.TempDir(), "ready"), nil, 0o600))
			<-t.Context().Done()
			return
		}
		require.ErrorIs(t, readAs(token, staged), os.ErrPermission)
		grantRead(t, directory)
		grantRead(t, staged)
		require.NoError(t, readAs(token, staged))
		require.NoError(t, EnsureDirectory(directory))
		content, err := Read(staged)
		require.NoError(t, err)
		require.ErrorIs(t, readAs(token, staged), os.ErrPermission)
		spec := Replacement{Directory: directory, Destination: installed, Source: bytes.NewReader(content)}
		temporary, err := prepare(spec)
		require.NoError(t, err)
		require.ErrorIs(t, readAs(token, temporary), os.ErrPermission)
		err = install(temporary, spec, func(path string, replacement Replacement) error {
			require.NoError(t, replaceFile(path, replacement))
			require.ErrorIs(t, readAs(token, installed), os.ErrPermission)
			grantRead(t, installed)
			require.NoError(t, readAs(token, installed))

			return nil
		})
		require.ErrorIs(t, err, os.ErrPermission)
		requireContents(t, staged, newContents)
		spec.Source = bytes.NewReader(content)
		require.NoError(t, Replace(spec))
		require.ErrorIs(t, readAs(token, installed), os.ErrPermission)
		requireContents(t, installed, newContents)

		var privileges windows.Tokenprivileges
		privileges.PrivilegeCount = 1
		privileges.Privileges[0].Attributes = windows.SE_PRIVILEGE_ENABLED
		require.NoError(
			t,
			windows.LookupPrivilegeValue(
				nil,
				windows.StringToUTF16Ptr("SeRestorePrivilege"),
				&privileges.Privileges[0].Luid,
			),
		)
		var processToken windows.Token
		require.NoError(
			t,
			windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_ADJUST_PRIVILEGES, &processToken),
		)
		defer func() { require.NoError(t, processToken.Close()) }()
		require.NoError(t, windows.AdjustTokenPrivileges(processToken, false, &privileges, 0, nil, nil))
		require.NoError(
			t,
			windows.SetNamedSecurityInfo(
				directory,
				windows.SE_FILE_OBJECT,
				windows.OWNER_SECURITY_INFORMATION,
				user.User.Sid,
				nil,
				nil,
				nil,
			),
		)
		source := bytes.NewReader([]byte("forbidden"))
		spec.Source = source
		require.ErrorIs(t, Replace(spec), os.ErrPermission)
		require.Equal(t, int64(source.Len()), source.Size())
		requireContents(t, installed, newContents)
	})
}

func grantRead(t *testing.T, path string) {
	t.Helper()
	descriptor, err := windows.SecurityDescriptorFromString("D:P(A;OICI;FA;;;BA)(A;OICI;FR;;;WD)")
	require.NoError(t, err)
	acl, _, err := descriptor.DACL()
	require.NoError(t, err)
	require.NoError(
		t,
		windows.SetNamedSecurityInfo(
			path,
			windows.SE_FILE_OBJECT,
			windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
			nil,
			nil,
			acl,
			nil,
		),
	)
}

func readAs(token windows.Token, path string) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ok, _, err := windows.NewLazySystemDLL("advapi32.dll").NewProc("ImpersonateLoggedOnUser").Call(uintptr(token))
	if ok == 0 {
		return err
	}
	defer func() {
		if err := windows.RevertToSelf(); err != nil {
			panic(err)
		}
	}()
	_, err = os.ReadFile(path)
	return err
}

type userInfo struct {
	name, password *uint16
	age, privilege uint32
	home, comment  *uint16
	flags          uint32
	script         *uint16
}

func createReader(t *testing.T, cleanup *readerCleanup) windows.Token {
	t.Helper()
	cleanup.account = "db" + rand.Text()[:12]
	name := windows.StringToUTF16Ptr(cleanup.account)
	password := windows.StringToUTF16Ptr("X1!a" + rand.Text())
	info := userInfo{name: name, password: password, privilege: 1, flags: 1}
	net := windows.NewLazySystemDLL("netapi32.dll")
	code, _, _ := net.NewProc("NetUserAdd").Call(0, 1, uintptr(unsafe.Pointer(&info)), 0)
	require.Zero(t, code)
	t.Cleanup(func() {
		deletion, _, _ := net.NewProc("NetUserDel").Call(0, uintptr(unsafe.Pointer(name)))

		var info *byte
		status, _, _ := net.NewProc("NetUserGetInfo").
			Call(0, uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&info)))
		if info != nil {
			net.NewProc("NetApiBufferFree").Call(uintptr(unsafe.Pointer(info)))
		}
		err := checkReaderDeletion(deletion, status)
		if err != nil {
			cleanup.hasFailure = true
		}
		require.NoError(t, err)
	})
	var token windows.Token
	ok, _, err := windows.NewLazySystemDLL("advapi32.dll").
		NewProc("LogonUserW").
		Call(uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(windows.StringToUTF16Ptr("."))), uintptr(unsafe.Pointer(password)), 2, 0, uintptr(unsafe.Pointer(&token)))
	if ok == 0 {
		t.Fatal(err)
	}
	t.Cleanup(func() { require.NoError(t, token.Close()) })
	return token
}

func blockRename(t *testing.T, destination string) {
	t.Helper()
	// The reader permits writes but denies delete sharing, which the rename requires.
	reader, err := os.Open(destination)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, reader.Close()) })
}

func checkReaderDeletion(deletion, status uintptr) error {
	if deletion != 0 {
		return fmt.Errorf("cleanup failed: delete temporary reader: status %d", deletion)
	}
	const userNotFound = 2221
	if status != userNotFound {
		return fmt.Errorf("cleanup failed: reader still present or lookup failed: status %d", status)
	}
	return nil
}
