package entity

import (
	"io"
	"time"
)

// FileUpload is the input to a storage upload.
type FileUpload struct {
	Body        io.Reader
	Size        int64
	ContentType string
	FileName    string
}

// FileDownload is a streaming result from storage. The caller must close Body.
type FileDownload struct {
	Body          io.ReadCloser
	ContentType   string
	ContentLength int64
	LastModified  time.Time
	FileName      string // original file name from object metadata, empty when unknown
}
