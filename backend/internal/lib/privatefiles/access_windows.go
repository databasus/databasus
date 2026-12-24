package privatefiles

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const securityInfo = windows.OWNER_SECURITY_INFORMATION | windows.DACL_SECURITY_INFORMATION

func privateAttributes(isDirectory bool) (*windows.SecurityAttributes, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	sid := user.User.Sid.String()
	flags := ""
	if isDirectory {
		flags = "OICI"
	}
	descriptor, err := windows.SecurityDescriptorFromString("O:" + sid + "D:P(A;" + flags + ";FA;;;" + sid + ")")
	if err != nil {
		return nil, err
	}

	return &windows.SecurityAttributes{
		Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: descriptor,
	}, nil
}

func createTempDirectory(root, pattern string) (string, error) {
	if root == "" {
		root = os.TempDir()
	}
	path := filepath.Join(root, strings.TrimSuffix(pattern, "*")+rand.Text())
	attrs, err := privateAttributes(true)
	if err != nil {
		return "", err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return "", err
	}
	return path, windows.CreateDirectory(name, attrs)
}

func EnsureDirectory(path string) error {
	attributes, err := privateAttributes(true)
	if err != nil {
		return err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	if err = windows.CreateDirectory(name, attributes); err != nil && !errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
		return err
	}

	return restrict(path, attributes)
}

func restrict(path string, attributes *windows.SecurityAttributes) error {
	descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, securityInfo)
	if err != nil {
		return err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	owner, _, err := descriptor.Owner()
	if err != nil {
		return err
	}

	info := windows.SECURITY_INFORMATION(
		windows.DACL_SECURITY_INFORMATION | windows.PROTECTED_DACL_SECURITY_INFORMATION,
	)
	var newOwner *windows.SID
	if owner == nil || !owner.Equals(user.User.Sid) {
		tokenOwner, err := getCurrentProcessOwnerSID()
		if err != nil {
			return err
		}
		if owner == nil || tokenOwner == nil || !owner.Equals(tokenOwner) {
			return fmt.Errorf("owner %v differs from user %v and token owner %v: %w",
				owner, user.User.Sid, tokenOwner, os.ErrPermission)
		}
		// An elevated process creates directories with TokenOwner (BUILTIN\Administrators) rather
		// than TokenUser, so take ownership as TokenUser before applying the user-only DACL.
		info |= windows.OWNER_SECURITY_INFORMATION
		newOwner = user.User.Sid
	}

	acl, _, err := attributes.SecurityDescriptor.DACL()
	if err != nil {
		return err
	}
	err = windows.SetNamedSecurityInfo(
		path,
		windows.SE_FILE_OBJECT,
		info,
		newOwner,
		nil,
		acl,
		nil,
	)
	if err != nil {
		return err
	}
	return verifyFile(path)
}

type tokenOwnerInfo struct {
	owner *windows.SID
}

func getCurrentProcessOwnerSID() (*windows.SID, error) {
	token := windows.GetCurrentProcessToken()
	var needed uint32
	err := windows.GetTokenInformation(token, windows.TokenOwner, nil, 0, &needed)
	if err != nil && !errors.Is(err, windows.ERROR_INSUFFICIENT_BUFFER) {
		return nil, err
	}
	if needed == 0 {
		return nil, nil
	}
	buffer := make([]byte, needed)
	if err := windows.GetTokenInformation(token, windows.TokenOwner, &buffer[0], needed, &needed); err != nil {
		return nil, err
	}
	return (*tokenOwnerInfo)(unsafe.Pointer(&buffer[0])).owner, nil
}

func checkOwner(descriptor *windows.SECURITY_DESCRIPTOR) error {
	owner, _, err := descriptor.Owner()
	if err != nil {
		return err
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return err
	}
	if owner == nil || !owner.Equals(user.User.Sid) {
		return fmt.Errorf("owner %v differs from user %v: %w", owner, user.User.Sid, os.ErrPermission)
	}
	return nil
}

func verifyFile(path string) error {
	descriptor, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, securityInfo)
	if err != nil {
		return err
	}
	return verifyDescriptor(descriptor)
}

func verifyDescriptor(descriptor *windows.SECURITY_DESCRIPTOR) error {
	if err := checkOwner(descriptor); err != nil {
		return err
	}
	owner, _, err := descriptor.Owner()
	if err != nil {
		return err
	}
	control, _, err := descriptor.Control()
	if err != nil {
		return err
	}
	acl, _, err := descriptor.DACL()
	if err != nil {
		return err
	}
	if control&windows.SE_DACL_PROTECTED == 0 || acl == nil || acl.AceCount != 1 {
		aceCount := uint16(0)
		if acl != nil {
			aceCount = acl.AceCount
		}
		return fmt.Errorf("dacl control=%#x aceCount=%d: %w", control, aceCount, os.ErrPermission)
	}
	var ace *windows.ACCESS_ALLOWED_ACE
	if err = windows.GetAce(acl, 0, &ace); err != nil {
		return err
	}
	if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE ||
		!owner.Equals((*windows.SID)(unsafe.Pointer(&ace.SidStart))) {
		return fmt.Errorf("ace type=%d sid=%v owner=%v: %w",
			ace.Header.AceType, (*windows.SID)(unsafe.Pointer(&ace.SidStart)), owner, os.ErrPermission)
	}
	return nil
}

func Create(path string) (*os.File, error) {
	if err := verifyFile(filepath.Dir(path)); err != nil {
		return nil, err
	}
	return CreateInSharedDirectory(path)
}

func CreateInSharedDirectory(path string) (*os.File, error) {
	attributes, err := privateAttributes(false)
	if err != nil {
		return nil, err
	}
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	handle, err := windows.CreateFile(
		name,
		windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ,
		attributes,
		windows.CREATE_NEW,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return nil, err
	}
	file := os.NewFile(uintptr(handle), path)
	if err = verifyFile(path); err != nil {
		_ = file.Close()
		_ = os.Remove(path)
		return nil, err
	}
	return file, nil
}

func Read(path string) ([]byte, error) {
	attributes, err := privateAttributes(false)
	if err != nil {
		return nil, err
	}
	if err = restrict(path, attributes); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func ValidateDirectory(path string) error { return verifyFile(path) }
func verifyCredential(file *os.File) error {
	descriptor, err := windows.GetSecurityInfo(windows.Handle(file.Fd()), windows.SE_FILE_OBJECT, securityInfo)
	if err != nil {
		return err
	}
	return verifyDescriptor(descriptor)
}
