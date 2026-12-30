package utils

import (
	"io"
	"mime"
	"net/http"
	"path"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/scalent.io/qms-backend/entity"
	projectContext "github.com/scalent.io/qms-backend/pkg/context"
	"github.com/scalent.io/qms-backend/pkg/log"
)

const (
	defaultContentType  = "application/octet-stream"
	defaultDownloadName = "download"
	sniffLen            = 512
	streamBufferSize    = 32 * 1024
)

// DetectContentType sniffs the first 512 bytes of f and rewinds f to the start.
func DetectContentType(f io.ReadSeeker) (string, error) {
	buf := make([]byte, sniffLen)
	n, err := io.ReadFull(f, buf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return "", err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", err
	}
	return http.DetectContentType(buf[:n]), nil
}

// FileNameFromKey returns the last segment of an object key, for use as a
// download name. It returns a safe default when the key has no usable segment.
func FileNameFromKey(key string) string {
	name := path.Base(strings.TrimRight(key, "/"))
	if name == "" || name == "." || name == "/" {
		return defaultDownloadName
	}
	return name
}

// sanitizeFileName removes CR and LF so the name cannot split a header.
func sanitizeFileName(name string) string {
	name = strings.NewReplacer("\r", "", "\n", "").Replace(name)
	return strings.TrimSpace(name)
}

// StreamFileResponse writes download headers and streams f.Body to the client.
// It does not close f.Body; the caller must. When fileName is empty a default
// name is used. If copying fails after headers are sent, the error is logged
// and the request is aborted.
func StreamFileResponse(c *gin.Context, f entity.FileDownload, fileName string) {
	reqID, _ := projectContext.GetRequestIDFromContext(c.Request.Context())

	name := sanitizeFileName(fileName)
	if name == "" {
		name = defaultDownloadName
	}
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": name})
	if disposition == "" {
		disposition = mime.FormatMediaType("attachment", map[string]string{"filename": defaultDownloadName})
	}

	contentType := f.ContentType
	if contentType == "" {
		contentType = defaultContentType
	}

	h := c.Writer.Header()
	h.Set("Content-Type", contentType)
	if f.ContentLength >= 0 {
		h.Set("Content-Length", strconv.FormatInt(f.ContentLength, 10))
	}
	h.Set("Content-Disposition", disposition)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "private, no-store")
	c.Status(http.StatusOK)

	if f.Body == nil {
		return
	}
	if _, err := io.CopyBuffer(c.Writer, f.Body, make([]byte, streamBufferSize)); err != nil {
		log.Error("core>utils>file: StreamFileResponse copy failed: "+err.Error(), reqID)
		c.Abort()
	}
}
