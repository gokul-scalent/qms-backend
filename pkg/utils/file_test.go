package utils

import (
	"bytes"
	"io"
	"math/rand"
	"mime"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"github.com/scalent.io/qms-backend/entity"
)

const propertyIterations = 100

// Feature: s3-common-file-utility, Property 11
// Validates: Requirements 7.1
func TestDetectContentType_Table(t *testing.T) {
	tests := []struct {
		name     string
		data     []byte
		wantType string
	}{
		{"png header", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), "image/png"},
		{"pdf header", []byte("%PDF-1.4\n%test"), "application/pdf"},
		{"plain text", []byte("hello world"), "text/plain; charset=utf-8"},
		{"empty", []byte{}, "text/plain; charset=utf-8"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := bytes.NewReader(tt.data)
			got, err := DetectContentType(r)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got == "" {
				t.Fatal("empty content type")
			}
			if got != tt.wantType {
				t.Fatalf("content type = %q, want %q", got, tt.wantType)
			}
			assertReaderRewound(t, r, tt.data)
		})
	}
}

// Feature: s3-common-file-utility, Property 11
// Validates: Requirements 7.1
func TestDetectContentType_RandomBytes(t *testing.T) {
	rng := rand.New(rand.NewSource(11))
	// Fixed sizes cover empty, below, at and above the 512-byte sniff window.
	sizes := []int{0, 1, 511, 512, 513, 2048}
	for i := 0; i < propertyIterations; i++ {
		size := rng.Intn(4096)
		if i < len(sizes) {
			size = sizes[i]
		}
		data := make([]byte, size)
		rng.Read(data)

		r := bytes.NewReader(data)
		got, err := DetectContentType(r)
		if err != nil {
			t.Fatalf("iteration %d (size %d): unexpected error: %v", i, size, err)
		}
		if got == "" {
			t.Fatalf("iteration %d (size %d): empty content type", i, size)
		}
		assertReaderRewound(t, r, data)
	}
}

// assertReaderRewound checks the reader is at position 0 and yields want.
func assertReaderRewound(t *testing.T, r *bytes.Reader, want []byte) {
	t.Helper()
	if r.Size()-int64(r.Len()) != 0 {
		t.Fatalf("reader not at position 0, consumed %d bytes", r.Size()-int64(r.Len()))
	}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read all: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("read back %d bytes, want %d", len(got), len(want))
	}
}

// expectedDispositionName mirrors the documented rule: CR and LF are removed,
// surrounding whitespace is trimmed, and an empty result becomes "download".
func expectedDispositionName(name string) string {
	name = strings.NewReplacer("\r", "", "\n", "").Replace(name)
	name = strings.TrimSpace(name)
	if name == "" {
		return "download"
	}
	return name
}

// assertDisposition streams a file with the given name and checks the
// Content-Disposition header.
func assertDisposition(t *testing.T, name string) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	StreamFileResponse(c, entity.FileDownload{Body: io.NopCloser(strings.NewReader("x")), ContentLength: 1}, name)

	got := w.Header().Get("Content-Disposition")
	if strings.ContainsAny(got, "\r\n") {
		t.Fatalf("name %q: header contains raw CR or LF: %q", name, got)
	}
	if !strings.HasPrefix(got, "attachment") {
		t.Fatalf("name %q: header does not start with attachment: %q", name, got)
	}
	mt, params, err := mime.ParseMediaType(got)
	if err != nil {
		t.Fatalf("name %q: parse media type %q: %v", name, got, err)
	}
	if mt != "attachment" {
		t.Fatalf("name %q: media type = %q", name, mt)
	}
	if want := expectedDispositionName(name); params["filename"] != want {
		t.Fatalf("name %q: decoded filename = %q, want %q", name, params["filename"], want)
	}
}

// Feature: s3-common-file-utility, Property 12
// Validates: Requirements 7.2, 7.4
func TestStreamFileResponse_Disposition_Table(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
	}{
		{"plain", "report.pdf"},
		{"double quotes", `a"b".pdf`},
		{"carriage return", "a\rb.pdf"},
		{"line feed", "a\nb.pdf"},
		{"header injection", "a.pdf\r\nSet-Cookie: x=1"},
		{"semicolons", "a;b;filename=evil.pdf"},
		{"backslashes", `a\b\"c.pdf`},
		{"spaces", "my report final.pdf"},
		{"non-ascii", "résumé 报告 😀.pdf"},
		{"empty", ""},
		{"only CR LF", "\r\n"},
		{"very long", strings.Repeat("a", 5000) + ".pdf"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertDisposition(t, tt.fileName)
		})
	}
}

// Feature: s3-common-file-utility, Property 12
// Validates: Requirements 7.2, 7.4
func TestStreamFileResponse_Disposition_RandomNames(t *testing.T) {
	rng := rand.New(rand.NewSource(12))
	alphabet := []rune("abcXYZ019 _-.\"';\\\r\n=,()/é報😀")
	for i := 0; i < propertyIterations; i++ {
		n := rng.Intn(60)
		runes := make([]rune, n)
		for j := range runes {
			runes[j] = alphabet[rng.Intn(len(alphabet))]
		}
		name := string(runes)
		if !utf8.ValidString(name) {
			t.Fatalf("iteration %d: generated invalid UTF-8", i)
		}
		assertDisposition(t, name)
	}
}

// assertStreamed streams data and checks body, status and headers.
func assertStreamed(t *testing.T, label string, data []byte, contentType string, length int64) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	StreamFileResponse(c, entity.FileDownload{
		Body:          io.NopCloser(bytes.NewReader(data)),
		ContentType:   contentType,
		ContentLength: length,
	}, "file.bin")

	if w.Code != http.StatusOK {
		t.Fatalf("%s: status = %d, want 200", label, w.Code)
	}
	if !bytes.Equal(w.Body.Bytes(), data) {
		t.Fatalf("%s: body has %d bytes, want %d unchanged", label, w.Body.Len(), len(data))
	}
	h := w.Header()
	if length >= 0 {
		if got := h.Get("Content-Length"); got != strconv.FormatInt(length, 10) {
			t.Fatalf("%s: Content-Length = %q, want %d", label, got, length)
		}
	} else if _, ok := h["Content-Length"]; ok {
		t.Fatalf("%s: Content-Length present for unknown length: %q", label, h.Get("Content-Length"))
	}
	wantType := contentType
	if wantType == "" {
		wantType = "application/octet-stream"
	}
	if got := h.Get("Content-Type"); got != wantType {
		t.Fatalf("%s: Content-Type = %q, want %q", label, got, wantType)
	}
	if got := h.Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("%s: X-Content-Type-Options = %q", label, got)
	}
	if got := h.Get("Cache-Control"); got != "private, no-store" {
		t.Fatalf("%s: Cache-Control = %q", label, got)
	}
	if got := h.Get("Content-Disposition"); !strings.HasPrefix(got, "attachment") {
		t.Fatalf("%s: Content-Disposition = %q", label, got)
	}
}

// Feature: s3-common-file-utility, Property 13
// Validates: Requirements 7.3, 7.6
func TestStreamFileResponse_StreamsBytesUnchanged(t *testing.T) {
	rng := rand.New(rand.NewSource(13))
	// Empty, 1 byte, around the 32 KB copy buffer, and larger than it.
	sizes := []int{0, 1, streamBufferSize - 1, streamBufferSize, streamBufferSize + 1, 100 * 1024}
	types := []string{"", "image/png", "text/plain; charset=utf-8"}
	for i := 0; i < propertyIterations; i++ {
		size := rng.Intn(8192)
		if i < len(sizes) {
			size = sizes[i]
		}
		data := make([]byte, size)
		rng.Read(data)

		contentType := types[rng.Intn(len(types))]
		length := int64(size)
		if rng.Intn(3) == 0 {
			length = -1
		}
		assertStreamed(t, "iteration "+strconv.Itoa(i)+" size "+strconv.Itoa(size), data, contentType, length)
	}
}
