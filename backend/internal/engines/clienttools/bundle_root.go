package clienttools

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// FindBundleRoot walks up from startDir to the first assets/tools/<architecture> directory. In the
// image the working directory is /app, so the root is /app/assets/tools/<architecture>. A client
// binary lives at <root>/<engine>/<engine>-<bundle>/bin/<command>, except MongoDB's single set
// under <root>/mongodb/bin/.
func FindBundleRoot(startDir string) (string, error) {
	architectureKey, err := getArchitectureKey()
	if err != nil {
		return "", err
	}

	candidate := startDir

	for {
		path := filepath.Join(candidate, "assets", "tools", architectureKey)
		if info, err := os.Stat(path); err == nil && info.IsDir() {
			return path, nil
		}

		parent := filepath.Dir(candidate)
		if parent == candidate {
			return "", fmt.Errorf("%w: assets/tools/%s above %s", ErrBundleRootNotFound, architectureKey, startDir)
		}

		candidate = parent
	}
}

func getArchitectureKey() (string, error) {
	return GetPlatformDirectory(runtime.GOOS, runtime.GOARCH)
}

func GetPlatformDirectory(targetOS, architecture string) (string, error) {
	switch targetOS + "/" + architecture {
	case "linux/amd64":
		return "x64", nil
	case "linux/arm64":
		return "arm", nil
	case "windows/amd64":
		return "windows-x64", nil
	default:
		return "", fmt.Errorf("%w: %s/%s", ErrUnsupportedPlatform, targetOS, architecture)
	}
}

func GetDesktopRoot(applicationDir string) (string, error) {
	platform, err := getArchitectureKey()
	if err != nil {
		return "", err
	}

	root := filepath.Join(applicationDir, "assets", "tools", platform)
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		return "", fmt.Errorf("%w: %s", ErrBundleRootNotFound, root)
	}

	return root, nil
}
