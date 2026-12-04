package local

import (
	"path/filepath"
	"strings"

	"databasus-backend/internal/modules/storages/internal/providers"
)

const maxSubPathLength = 255

// getSubPathRefusal checks the sub-path by its text alone, so a refused one never reaches the
// filesystem. It refuses instead of cleaning the path, because a fixed setting must mean exactly what
// the user typed.
func getSubPathRefusal(subPath string, folders providers.LocalFolders) (string, bool) {
	if subPath == "" {
		return "", false
	}

	if len(subPath) > maxSubPathLength {
		return "must be at most 255 characters long", true
	}

	if strings.HasPrefix(subPath, "/") {
		return "must be relative to the data folder", true
	}

	for segment := range strings.SplitSeq(subPath, "/") {
		if refusal, isRefused := getSegmentRefusal(segment); isRefused {
			return refusal, true
		}
	}

	storageFolder := filepath.Join(folders.DataFolder, subPath)
	for _, reservedFolder := range folders.ReservedFolders {
		if isInsideFolder(storageFolder, reservedFolder) {
			return "names a folder the instance reserves for its own data", true
		}
	}

	return "", false
}

func getSegmentRefusal(segment string) (string, bool) {
	if segment == "" {
		return "must not hold an empty folder name", true
	}

	if segment == "." || segment == ".." {
		return "must not hold the folder names . or ..", true
	}

	for _, character := range segment {
		if !isAllowedSubPathCharacter(character) {
			return "may hold only Latin letters, digits, '.', '_', '-' and '/'", true
		}
	}

	return "", false
}

func isAllowedSubPathCharacter(character rune) bool {
	switch {
	case character >= 'a' && character <= 'z',
		character >= 'A' && character <= 'Z',
		character >= '0' && character <= '9',
		character == '.', character == '_', character == '-':
		return true
	default:
		return false
	}
}

// isInsideFolder is true for the folder itself and every path below it.
func isInsideFolder(path, folder string) bool {
	relativePath, err := filepath.Rel(folder, path)
	if err != nil {
		return false
	}

	return relativePath != ".." && !strings.HasPrefix(relativePath, ".."+string(filepath.Separator))
}
