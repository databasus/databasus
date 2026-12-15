package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func main() {
	path, err := os.Executable()
	if err != nil {
		panic(err)
	}
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println("pg_restore (PostgreSQL) 17.1")
		return
	}
	if !runNativeClient(path) {
		os.Exit(3)
	}
	fmt.Fprintln(os.Stderr, "native restore sentinel")
	os.Exit(1)
}
func runNativeClient(path string) bool {

	credential := os.Getenv("PGPASSFILE")
	if strings.HasPrefix(os.Args[1], "--defaults-file=") {
		credential = strings.TrimPrefix(os.Args[1], "--defaults-file=")
	}
	credential, err := filepath.Abs(credential)
	if err != nil {
		return false
	}
	dir := filepath.Dir(credential)
	if filepath.Base(filepath.Dir(dir)) != "profile" {
		return false
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return false
	}
	for _, object := range []string{dir, credential} {
		descriptor, err := windows.GetNamedSecurityInfo(
			object,
			windows.SE_FILE_OBJECT,
			windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION,
		)
		if err != nil {
			return false
		}
		owner, _, err := descriptor.Owner()
		if err != nil || !owner.Equals(user.User.Sid) {
			return false
		}
		control, _, err := descriptor.Control()
		if err != nil || control&windows.SE_DACL_PROTECTED == 0 {
			return false
		}
		acl, _, err := descriptor.DACL()
		if err != nil || acl == nil || acl.AceCount != 1 {
			return false
		}
	}
	content, err := io.ReadAll(os.Stdin)
	return err == nil && os.WriteFile(path+".input", content, 0o600) == nil
}
