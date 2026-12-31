package s3

import (
	"path"
	"strings"

	"github.com/google/uuid"
	"github.com/scalent.io/qms-backend/pkg/errors"
)

const (
	maxObjectKeyBytes = 512
	maxExtensionChars = 10
	invalidKeyMessage = "invalid file key"
)

// validateObjectKey reports whether key is a safe, backend-style object key.
func validateObjectKey(key string) bool {
	if key == "" || len(key) > maxObjectKeyBytes {
		return false
	}
	if strings.HasPrefix(key, "/") || strings.Contains(key, "//") || strings.Contains(key, "://") {
		return false
	}
	for _, seg := range strings.Split(key, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	for i := 0; i < len(key); i++ {
		ch := key[i]
		switch {
		case ch >= 'a' && ch <= 'z', ch >= 'A' && ch <= 'Z', ch >= '0' && ch <= '9':
		case ch == '-', ch == '_', ch == '.', ch == '/':
		default:
			return false
		}
	}
	return true
}

// sanitizedExtension returns the lower-case extension of name with a leading
// dot, or "" when it is empty, longer than 10 characters or not a-z0-9.
func sanitizedExtension(name string) string {
	// Take the last path element so "../x.pdf" or "a\b.pdf" cannot leak parts.
	name = name[strings.LastIndexAny(name, `/\`)+1:]
	ext := strings.ToLower(path.Ext(name))
	if len(ext) < 2 || len(ext)-1 > maxExtensionChars {
		return ""
	}
	for i := 1; i < len(ext); i++ {
		ch := ext[i]
		if !(ch >= 'a' && ch <= 'z') && !(ch >= '0' && ch <= '9') {
			return ""
		}
	}
	return ext
}

// BuildObjectKey returns "<prefix>/<new uuid v4><ext>". The original file name
// contributes only a sanitized extension. An invalid prefix returns a 400.
func BuildObjectKey(prefix, originalFileName string) (string, errors.Response) {
	if !validateObjectKey(prefix) || strings.HasSuffix(prefix, "/") {
		return "", errors.ResponseBadRequestError(invalidKeyMessage)
	}
	key := prefix + "/" + uuid.NewString() + sanitizedExtension(originalFileName)
	if !validateObjectKey(key) {
		return "", errors.ResponseBadRequestError(invalidKeyMessage)
	}
	return key, nil
}
