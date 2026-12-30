package s3

import (
	"net/url"
	"strings"
	"unicode/utf8"
)

const (
	originalFilenameMetadataKey = "original-filename"
	maxFileNameBytes            = 255
	minBucketNameLen            = 3
	maxBucketNameLen            = 63
	invalidBucketMessage        = "invalid bucket"
)

// validateBucketName reports whether bucket is a well-formed S3 bucket name:
// 3 to 63 characters of [a-z0-9.-] that start and end with a letter or digit.
func validateBucketName(bucket string) bool {
	if len(bucket) < minBucketNameLen || len(bucket) > maxBucketNameLen {
		return false
	}
	isAlnum := func(ch byte) bool { return (ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') }
	if !isAlnum(bucket[0]) || !isAlnum(bucket[len(bucket)-1]) {
		return false
	}
	for i := 0; i < len(bucket); i++ {
		ch := bucket[i]
		if !isAlnum(ch) && ch != '.' && ch != '-' {
			return false
		}
	}
	return true
}

// sanitizeFileNameForMetadata removes control characters (including CR and LF),
// truncates the name to 255 bytes on a rune boundary and URL-escapes it so the
// result is ASCII and safe as an S3 user-metadata value.
func sanitizeFileNameForMetadata(name string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7F {
			return -1
		}
		return r
	}, name)
	if len(cleaned) > maxFileNameBytes {
		cut := maxFileNameBytes
		for cut > 0 && !utf8.RuneStart(cleaned[cut]) {
			cut--
		}
		cleaned = cleaned[:cut]
	}
	return url.PathEscape(cleaned)
}

// decodeFileNameFromMetadata reverses sanitizeFileNameForMetadata. It returns
// "" when the value cannot be decoded.
func decodeFileNameFromMetadata(v string) string {
	decoded, err := url.PathUnescape(v)
	if err != nil {
		return ""
	}
	return decoded
}
