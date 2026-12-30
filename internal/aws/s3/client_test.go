package s3

import (
	"bytes"
	"context"
	stdErrors "errors"
	"fmt"
	"io"
	"math/rand"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"

	"github.com/scalent.io/qms-backend/entity"
)

// ---------------------------------------------------------------------------
// Shared test helpers (reused by the other client property tests)
// ---------------------------------------------------------------------------

const testBucket = "test-bucket"

// fakeAPI is a hand-written fake of the unexported api interface. It records
// every call and its input, returns configurable results, and can optionally
// keep uploaded bytes in memory so GetObject returns them (round-trip tests).
type fakeAPI struct {
	mu sync.Mutex

	// Recorded calls.
	putCalls []*awss3.PutObjectInput
	getCalls []*awss3.GetObjectInput
	delCalls []*awss3.DeleteObjectInput

	// Configurable results. When an Err field is set it is returned and the
	// matching Out field is ignored.
	putOut *awss3.PutObjectOutput
	putErr error
	getOut *awss3.GetObjectOutput
	getErr error
	delErr error

	// In-memory store. When useStore is true, PutObject reads the body and
	// saves it with its content type, and GetObject serves it back (unless
	// getOut or getErr is set).
	useStore bool
	store    map[string]storedObject
}

type storedObject struct {
	data         []byte
	contentType  string
	lastModified time.Time
}

// newFakeAPI returns a fake that only records calls.
func newFakeAPI() *fakeAPI { return &fakeAPI{} }

// newStoreFakeAPI returns a fake with the in-memory store enabled.
func newStoreFakeAPI() *fakeAPI {
	return &fakeAPI{useStore: true, store: map[string]storedObject{}}
}

func (f *fakeAPI) PutObject(_ context.Context, in *awss3.PutObjectInput, _ ...func(*awss3.Options)) (*awss3.PutObjectOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.putCalls = append(f.putCalls, in)
	if f.putErr != nil {
		return nil, f.putErr
	}
	if f.useStore {
		data, err := io.ReadAll(in.Body)
		if err != nil {
			return nil, err
		}
		f.store[aws.ToString(in.Key)] = storedObject{
			data:         data,
			contentType:  aws.ToString(in.ContentType),
			lastModified: time.Now(),
		}
	}
	if f.putOut != nil {
		return f.putOut, nil
	}
	return &awss3.PutObjectOutput{}, nil
}

func (f *fakeAPI) GetObject(_ context.Context, in *awss3.GetObjectInput, _ ...func(*awss3.Options)) (*awss3.GetObjectOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.getCalls = append(f.getCalls, in)
	if f.getErr != nil {
		return nil, f.getErr
	}
	if f.getOut != nil {
		return f.getOut, nil
	}
	if f.useStore {
		obj, ok := f.store[aws.ToString(in.Key)]
		if !ok {
			return nil, fmt.Errorf("fake: key not stored")
		}
		return &awss3.GetObjectOutput{
			Body:          io.NopCloser(bytes.NewReader(obj.data)),
			ContentLength: aws.Int64(int64(len(obj.data))),
			ContentType:   aws.String(obj.contentType),
			LastModified:  aws.Time(obj.lastModified),
		}, nil
	}
	return &awss3.GetObjectOutput{Body: io.NopCloser(bytes.NewReader(nil))}, nil
}

func (f *fakeAPI) DeleteObject(_ context.Context, in *awss3.DeleteObjectInput, _ ...func(*awss3.Options)) (*awss3.DeleteObjectOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.delCalls = append(f.delCalls, in)
	if f.delErr != nil {
		return nil, f.delErr
	}
	if f.useStore {
		delete(f.store, aws.ToString(in.Key))
	}
	return &awss3.DeleteObjectOutput{}, nil
}

// newTestClient builds a Client around the fake with a struct literal.
func newTestClient(f *fakeAPI, maxUploadSize int64) *Client {
	return &Client{api: f, maxUploadSize: maxUploadSize}
}

// ---------------------------------------------------------------------------
// Property 1: Valid upload reaches storage unchanged
// ---------------------------------------------------------------------------

// checkUploadReachesStorage uploads one file and asserts the single PutObject
// call carries the bucket, key, size and (defaulted) content type.
func checkUploadReachesStorage(t *testing.T, key string, size, maxSize int64, contentType string) {
	t.Helper()

	fake := newFakeAPI()
	client := newTestClient(fake, maxSize)

	body := bytes.NewReader(make([]byte, size))
	errResp := client.UploadFile(context.Background(), testBucket, key, entity.FileUpload{
		Body:        body,
		Size:        size,
		ContentType: contentType,
		FileName:    "ignored.name",
	})
	if errResp != nil {
		t.Fatalf("key=%q size=%d ct=%q: UploadFile returned %v", key, size, contentType, errResp)
	}
	if len(fake.putCalls) != 1 {
		t.Fatalf("key=%q: PutObject calls = %d, want 1", key, len(fake.putCalls))
	}
	if len(fake.getCalls) != 0 {
		t.Fatalf("key=%q: GetObject calls = %d, want 0", key, len(fake.getCalls))
	}

	in := fake.putCalls[0]
	if got := aws.ToString(in.Bucket); got != testBucket {
		t.Errorf("bucket = %q, want %q", got, testBucket)
	}
	if got := aws.ToString(in.Key); got != key {
		t.Errorf("key = %q, want %q", got, key)
	}
	if in.ContentLength == nil || *in.ContentLength != size {
		t.Errorf("ContentLength = %v, want %d", in.ContentLength, size)
	}
	wantType := contentType
	if wantType == "" {
		wantType = "application/octet-stream"
	}
	if got := aws.ToString(in.ContentType); got != wantType {
		t.Errorf("ContentType = %q, want %q", got, wantType)
	}
	if in.Body == nil {
		t.Errorf("Body is nil, want the caller's reader")
	}
	if in.ACL != "" {
		t.Errorf("ACL = %q, want empty (private bucket default)", in.ACL)
	}
}

// Feature: s3-common-file-utility, Property 1
// Validates: Requirements 1.1, 1.2, 1.6, 1.7
func TestUploadFile_Property1_ValidUploadReachesStorage(t *testing.T) {
	const maxSize int64 = 1 << 20

	t.Run("table cases", func(t *testing.T) {
		tests := []struct {
			name        string
			key         string
			size        int64
			maxSize     int64
			contentType string
		}{
			{"minimum size with pdf type", "deviations/a1.pdf", 1, maxSize, "application/pdf"},
			{"exactly max size", "deviations/a2.png", maxSize, maxSize, "image/png"},
			{"empty content type defaults", "docs/a3", 10, maxSize, ""},
			{"nested prefix without extension", "a/b/c/d", 512, maxSize, "text/plain"},
			{"content type with parameters", "docs/a4.txt", 33, maxSize, "text/plain; charset=utf-8"},
			{"small max size boundary", "x", 5, 5, ""},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				checkUploadReachesStorage(t, tt.key, tt.size, tt.maxSize, tt.contentType)
			})
		}
	})

	t.Run("random inputs", func(t *testing.T) {
		rng := rand.New(rand.NewSource(1))
		prefixes := []string{"deviations", "docs/2024", "a-b_c.d/e", "p"}
		names := []string{"report.pdf", "photo.JPG", "noext", "../../etc/passwd", "a b.txt", "ü.docx", ""}
		types := []string{"", "application/pdf", "image/jpeg", "text/plain", "application/octet-stream"}

		for i := 0; i < 200; i++ {
			prefix := prefixes[rng.Intn(len(prefixes))]
			key, errResp := BuildObjectKey(prefix, names[rng.Intn(len(names))])
			if errResp != nil {
				t.Fatalf("iter %d: BuildObjectKey(%q) returned %v", i, prefix, errResp)
			}
			size := 1 + rng.Int63n(maxSize) // 1..maxSize inclusive
			ct := types[rng.Intn(len(types))]
			if strings.Contains(key, "..") {
				t.Fatalf("iter %d: generated key %q contains ..", i, key)
			}
			checkUploadReachesStorage(t, key, size, maxSize, ct)
			if t.Failed() {
				t.Fatalf("iter %d failed (key=%q size=%d ct=%q)", i, key, size, ct)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// Property 2: Invalid upload input is rejected before any SDK call
// ---------------------------------------------------------------------------

// checkUploadRejected asserts UploadFile returns 400 and makes no SDK call.
func checkUploadRejected(t *testing.T, body io.Reader, size, maxSize int64) {
	t.Helper()

	fake := newFakeAPI()
	client := newTestClient(fake, maxSize)

	errResp := client.UploadFile(context.Background(), testBucket, "deviations/valid-key.pdf", entity.FileUpload{
		Body:        body,
		Size:        size,
		ContentType: "application/pdf",
	})
	if errResp == nil {
		t.Fatalf("size=%d bodyNil=%t max=%d: expected an error, got nil", size, body == nil, maxSize)
	}
	if got := errResp.StatusCode(); got != 400 {
		t.Errorf("size=%d bodyNil=%t max=%d: status = %d, want 400", size, body == nil, maxSize, got)
	}
	if n := len(fake.putCalls); n != 0 {
		t.Errorf("size=%d bodyNil=%t max=%d: PutObject calls = %d, want 0", size, body == nil, maxSize, n)
	}
	if n := len(fake.getCalls); n != 0 {
		t.Errorf("size=%d bodyNil=%t max=%d: GetObject calls = %d, want 0", size, body == nil, maxSize, n)
	}
}

// Feature: s3-common-file-utility, Property 2
// Validates: Requirements 1.3, 1.4, 1.5
func TestUploadFile_Property2_InvalidInputRejectedBeforeSDKCall(t *testing.T) {
	const maxSize int64 = 1 << 20

	t.Run("table cases", func(t *testing.T) {
		tests := []struct {
			name    string
			body    io.Reader
			size    int64
			maxSize int64
		}{
			{"nil body with valid size", nil, 10, maxSize},
			{"nil body with zero size", nil, 0, maxSize},
			{"zero size", bytes.NewReader(nil), 0, maxSize},
			{"negative size minus one", bytes.NewReader([]byte("x")), -1, maxSize},
			{"negative size large", bytes.NewReader([]byte("x")), -1 << 40, maxSize},
			{"size one over max", bytes.NewReader([]byte("x")), maxSize + 1, maxSize},
			{"size far over max", bytes.NewReader([]byte("x")), maxSize * 100, maxSize},
			{"size one over tiny max", bytes.NewReader([]byte("x")), 2, 1},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				checkUploadRejected(t, tt.body, tt.size, tt.maxSize)
			})
		}
	})

	t.Run("random inputs", func(t *testing.T) {
		rng := rand.New(rand.NewSource(2))

		for i := 0; i < 200; i++ {
			max := 1 + rng.Int63n(1<<30)
			var body io.Reader = bytes.NewReader([]byte("data"))
			var size int64

			switch rng.Intn(4) {
			case 0: // nil body, size may be anything
				body = nil
				size = rng.Int63n(2*max+2) - max
			case 1: // size zero
				size = 0
			case 2: // negative size
				size = -(1 + rng.Int63n(1<<40))
			default: // above the limit, including the max+1 boundary
				size = max + 1 + rng.Int63n(1<<20)
				if rng.Intn(4) == 0 {
					size = max + 1
				}
			}

			checkUploadRejected(t, body, size, max)
			if t.Failed() {
				t.Fatalf("iter %d failed (size=%d max=%d bodyNil=%t)", i, size, max, body == nil)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// Property 3: Download maps stored metadata
// ---------------------------------------------------------------------------

// closeTracker is a ReadCloser that records whether Close was called.
type closeTracker struct {
	io.Reader
	closed int
}

func (c *closeTracker) Close() error {
	c.closed++
	return nil
}

// checkDownloadMapsMetadata serves one object through the fake and asserts the
// returned FileDownload. A nil contentType or length means "absent".
func checkDownloadMapsMetadata(t *testing.T, data []byte, contentType *string, length *int64, modified time.Time) {
	t.Helper()

	const key = "deviations/object-1.bin"
	tracker := &closeTracker{Reader: bytes.NewReader(data)}
	fake := newFakeAPI()
	fake.getOut = &awss3.GetObjectOutput{
		Body:          tracker,
		ContentType:   contentType,
		ContentLength: length,
		LastModified:  aws.Time(modified),
	}
	client := newTestClient(fake, 1<<20)

	got, errResp := client.DownloadFile(context.Background(), testBucket, key)
	if errResp != nil {
		t.Fatalf("DownloadFile returned %v", errResp)
	}
	if got.Body == nil {
		t.Fatalf("Body is nil on success")
	}

	if len(fake.getCalls) != 1 {
		t.Fatalf("GetObject calls = %d, want 1", len(fake.getCalls))
	}
	if len(fake.putCalls) != 0 {
		t.Errorf("PutObject calls = %d, want 0", len(fake.putCalls))
	}
	in := fake.getCalls[0]
	if b := aws.ToString(in.Bucket); b != testBucket {
		t.Errorf("bucket = %q, want %q", b, testBucket)
	}
	if k := aws.ToString(in.Key); k != key {
		t.Errorf("key = %q, want %q", k, key)
	}

	if tracker.closed != 0 {
		t.Errorf("Body closed %d times by DownloadFile, want 0 (caller closes)", tracker.closed)
	}
	read, err := io.ReadAll(got.Body)
	if err != nil {
		t.Fatalf("reading Body: %v", err)
	}
	if !bytes.Equal(read, data) {
		t.Errorf("Body bytes differ: got %d bytes, want %d", len(read), len(data))
	}
	if err := got.Body.Close(); err != nil {
		t.Errorf("closing Body: %v", err)
	}
	if tracker.closed != 1 {
		t.Errorf("underlying Body close count = %d, want 1 after caller Close", tracker.closed)
	}

	wantLen := int64(-1)
	if length != nil {
		wantLen = *length
	}
	if got.ContentLength != wantLen {
		t.Errorf("ContentLength = %d, want %d", got.ContentLength, wantLen)
	}

	wantType := "application/octet-stream"
	if contentType != nil && *contentType != "" {
		wantType = *contentType
	}
	if got.ContentType != wantType {
		t.Errorf("ContentType = %q, want %q", got.ContentType, wantType)
	}

	if !got.LastModified.Equal(modified) {
		t.Errorf("LastModified = %v, want %v", got.LastModified, modified)
	}
}

// Feature: s3-common-file-utility, Property 3
// Validates: Requirements 2.1, 2.2, 2.3, 2.4
func TestDownloadFile_Property3_MapsStoredMetadata(t *testing.T) {
	t.Run("table cases", func(t *testing.T) {
		data := []byte("hello world")
		modified := time.Date(2024, 5, 6, 7, 8, 9, 0, time.UTC)
		pdf := "application/pdf"
		empty := ""

		tests := []struct {
			name        string
			data        []byte
			contentType *string
			length      *int64
		}{
			{"type and length present", data, &pdf, aws.Int64(int64(len(data)))},
			{"type absent", data, nil, aws.Int64(int64(len(data)))},
			{"type empty string", data, &empty, aws.Int64(int64(len(data)))},
			{"length absent", data, &pdf, nil},
			{"both absent", data, nil, nil},
			{"empty object", []byte{}, &pdf, aws.Int64(0)},
			{"reported length differs from bytes", data, &pdf, aws.Int64(999)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				checkDownloadMapsMetadata(t, tt.data, tt.contentType, tt.length, modified)
			})
		}
	})

	t.Run("random inputs", func(t *testing.T) {
		rng := rand.New(rand.NewSource(3))
		types := []string{"application/pdf", "image/png", "text/plain; charset=utf-8", "application/x-custom"}

		for i := 0; i < 200; i++ {
			data := make([]byte, rng.Intn(4096))
			rng.Read(data)

			var ct *string
			if rng.Intn(2) == 0 {
				ct = aws.String(types[rng.Intn(len(types))])
			}
			var length *int64
			if rng.Intn(2) == 0 {
				length = aws.Int64(int64(len(data)))
			}
			modified := time.Unix(rng.Int63n(2_000_000_000), rng.Int63n(1_000_000_000)).UTC()

			checkDownloadMapsMetadata(t, data, ct, length, modified)
			if t.Failed() {
				t.Fatalf("iter %d failed (len=%d ctNil=%t lengthNil=%t)", i, len(data), ct == nil, length == nil)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// Property 9: Failed download returns no open body
// ---------------------------------------------------------------------------

// checkDownloadFails asserts DownloadFile returns a nil Body, a non-nil error
// with the wanted status, and that the error text does not echo secretText.
// wantGetCalls is 0 for invalid keys and 1 when the SDK error is returned.
func checkDownloadFails(t *testing.T, key string, sdkErr error, wantStatus, wantGetCalls int, secretText string) {
	t.Helper()

	fake := newFakeAPI()
	fake.getErr = sdkErr
	client := newTestClient(fake, 1<<20)

	got, errResp := client.DownloadFile(context.Background(), testBucket, key)
	if errResp == nil {
		t.Fatalf("key=%q err=%v: expected an error, got nil", key, sdkErr)
	}
	if got.Body != nil {
		t.Errorf("key=%q err=%v: Body = %v, want nil", key, sdkErr, got.Body)
	}
	if got.ContentLength != 0 || got.ContentType != "" || !got.LastModified.IsZero() {
		t.Errorf("key=%q err=%v: FileDownload not empty: %+v", key, sdkErr, got)
	}
	if status := errResp.StatusCode(); status != wantStatus {
		t.Errorf("key=%q err=%v: status = %d, want %d", key, sdkErr, status, wantStatus)
	}
	if n := len(fake.getCalls); n != wantGetCalls {
		t.Errorf("key=%q err=%v: GetObject calls = %d, want %d", key, sdkErr, n, wantGetCalls)
	}
	if n := len(fake.putCalls); n != 0 {
		t.Errorf("key=%q: PutObject calls = %d, want 0", key, n)
	}
	if secretText != "" && strings.Contains(errResp.Error(), secretText) {
		t.Errorf("error message %q leaks SDK text %q", errResp.Error(), secretText)
	}
}

// Feature: s3-common-file-utility, Property 9
// Validates: Requirements 2.5, 2.6
func TestDownloadFile_Property9_FailedDownloadReturnsNoBody(t *testing.T) {
	const validKey = "deviations/object-1.pdf"

	t.Run("table cases", func(t *testing.T) {
		tests := []struct {
			name       string
			key        string
			sdkErr     error
			wantStatus int
			wantCalls  int
		}{
			{"typed NoSuchKey", validKey, &types.NoSuchKey{}, 404, 1},
			{"typed NotFound", validKey, &types.NotFound{}, 404, 1},
			{"wrapped NoSuchKey", validKey, fmt.Errorf("op failed: %w", &types.NoSuchKey{}), 404, 1},
			{"api error code NoSuchKey", validKey, &smithy.GenericAPIError{Code: "NoSuchKey", Message: "gone"}, 404, 1},
			{"api error code NotFound", validKey, &smithy.GenericAPIError{Code: "NotFound", Message: "gone"}, 404, 1},
			{"generic api error", validKey, &smithy.GenericAPIError{Code: "AccessDenied", Message: "denied for bucket"}, 500, 1},
			{"plain error", validKey, stdErrors.New("connection reset"), 500, 1},
			{"deadline exceeded", validKey, context.DeadlineExceeded, 504, 1},
			{"wrapped deadline exceeded", validKey, fmt.Errorf("op: %w", context.DeadlineExceeded), 504, 1},
			{"empty key", "", nil, 400, 0},
			{"leading slash", "/a/b", nil, 400, 0},
			{"dot dot segment", "a/../b", nil, 400, 0},
			{"url scheme", "https://evil/x", nil, 400, 0},
			{"space in key", "a b", nil, 400, 0},
			{"double slash", "a//b", nil, 400, 0},
			{"too long", strings.Repeat("a", 513), nil, 400, 0},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				checkDownloadFails(t, tt.key, tt.sdkErr, tt.wantStatus, tt.wantCalls, "")
			})
		}
	})

	t.Run("random inputs", func(t *testing.T) {
		rng := rand.New(rand.NewSource(9))
		const letters = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789 :/._-"
		randText := func() string {
			b := make([]byte, 12+rng.Intn(40))
			for i := range b {
				b[i] = letters[rng.Intn(len(letters))]
			}
			return "zz" + string(b) + "zz"
		}
		invalidKeys := []string{"", "/x", "a//b", "a/./b", "a/../b", "http://x/y", "a b", "ü/x", "a\\b", strings.Repeat("k", 513)}

		for i := 0; i < 200; i++ {
			text := randText()
			var (
				key    = validKey
				sdkErr error
				status int
				calls  = 1
			)
			switch rng.Intn(6) {
			case 0:
				sdkErr, status = &types.NoSuchKey{Message: aws.String(text)}, 404
			case 1:
				sdkErr, status = &smithy.GenericAPIError{Code: "NotFound", Message: text}, 404
			case 2:
				sdkErr, status = &smithy.GenericAPIError{Code: "Code" + text, Message: text}, 500
			case 3:
				sdkErr, status = stdErrors.New(text), 500
			case 4:
				sdkErr, status = fmt.Errorf("%s: %w", text, context.DeadlineExceeded), 504
			default:
				key, status, calls = invalidKeys[rng.Intn(len(invalidKeys))], 400, 0
			}

			checkDownloadFails(t, key, sdkErr, status, calls, text)
			if t.Failed() {
				t.Fatalf("iter %d failed (key=%q err=%v)", i, key, sdkErr)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// Property 4: Upload then download round trip
// ---------------------------------------------------------------------------

// checkRoundTrip uploads data under key with contentType through a store-backed
// fake, downloads the same key, and asserts bytes, length and content type match.
func checkRoundTrip(t *testing.T, key string, data []byte, contentType string, maxSize int64) {
	t.Helper()

	fake := newStoreFakeAPI()
	client := newTestClient(fake, maxSize)

	errResp := client.UploadFile(context.Background(), testBucket, key, entity.FileUpload{
		Body:        bytes.NewReader(data),
		Size:        int64(len(data)),
		ContentType: contentType,
	})
	if errResp != nil {
		t.Fatalf("key=%q len=%d: UploadFile returned %v", key, len(data), errResp)
	}

	got, errResp := client.DownloadFile(context.Background(), testBucket, key)
	if errResp != nil {
		t.Fatalf("key=%q len=%d: DownloadFile returned %v", key, len(data), errResp)
	}
	if got.Body == nil {
		t.Fatalf("key=%q: Body is nil on success", key)
	}
	defer got.Body.Close()

	read, err := io.ReadAll(got.Body)
	if err != nil {
		t.Fatalf("key=%q: reading Body: %v", key, err)
	}
	if !bytes.Equal(read, data) {
		t.Errorf("key=%q: downloaded %d bytes differ from uploaded %d bytes", key, len(read), len(data))
	}
	if got.ContentLength != int64(len(data)) {
		t.Errorf("key=%q: ContentLength = %d, want %d", key, got.ContentLength, len(data))
	}
	wantType := contentType
	if wantType == "" {
		wantType = "application/octet-stream"
	}
	if got.ContentType != wantType {
		t.Errorf("key=%q: ContentType = %q, want %q", key, got.ContentType, wantType)
	}
}

// Feature: s3-common-file-utility, Property 4
// Validates: Requirements 1.1, 2.1, 13.2
func TestFileRoundTrip_Property4_UploadThenDownload(t *testing.T) {
	const maxSize int64 = 1 << 16

	t.Run("table cases", func(t *testing.T) {
		tests := []struct {
			name        string
			size        int64
			contentType string
		}{
			{"one byte", 1, "application/pdf"},
			{"max size", maxSize, "image/png"},
			{"one under max size", maxSize - 1, "text/plain; charset=utf-8"},
			{"empty content type defaults", 100, ""},
		}
		for i, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				key, errResp := BuildObjectKey("deviations", fmt.Sprintf("file%d.bin", i))
				if errResp != nil {
					t.Fatalf("BuildObjectKey returned %v", errResp)
				}
				data := make([]byte, tt.size)
				rand.New(rand.NewSource(int64(i) + 100)).Read(data)
				checkRoundTrip(t, key, data, tt.contentType, maxSize)
			})
		}
	})

	t.Run("random inputs", func(t *testing.T) {
		rng := rand.New(rand.NewSource(4))
		prefixes := []string{"deviations", "docs/2024", "a-b_c.d/e", "p"}
		names := []string{"report.pdf", "photo.JPG", "noext", "../../etc/passwd", "a b.txt", "ü.docx", ""}
		contentTypes := []string{"", "application/pdf", "image/jpeg", "text/plain", "application/x-custom"}

		for i := 0; i < 200; i++ {
			key, errResp := BuildObjectKey(prefixes[rng.Intn(len(prefixes))], names[rng.Intn(len(names))])
			if errResp != nil {
				t.Fatalf("iter %d: BuildObjectKey returned %v", i, errResp)
			}
			data := make([]byte, 1+rng.Int63n(maxSize)) // 1..maxSize
			rng.Read(data)
			ct := contentTypes[rng.Intn(len(contentTypes))]

			checkRoundTrip(t, key, data, ct, maxSize)
			if t.Failed() {
				t.Fatalf("iter %d failed (key=%q len=%d ct=%q)", i, key, len(data), ct)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// Property 7 (client part): Invalid keys are rejected before any SDK call
// ---------------------------------------------------------------------------

// checkInvalidKeyBlocked asserts UploadFile (with an otherwise valid file) and
// DownloadFile both return 400 and make zero SDK calls for key.
func checkInvalidKeyBlocked(t *testing.T, key string) {
	t.Helper()

	fake := newFakeAPI()
	client := newTestClient(fake, 1<<20)

	errResp := client.UploadFile(context.Background(), testBucket, key, entity.FileUpload{
		Body:        bytes.NewReader([]byte("data")),
		Size:        4,
		ContentType: "application/pdf",
	})
	if errResp == nil {
		t.Errorf("key=%q: UploadFile expected an error, got nil", key)
	} else if got := errResp.StatusCode(); got != 400 {
		t.Errorf("key=%q: UploadFile status = %d, want 400", key, got)
	}

	got, errResp := client.DownloadFile(context.Background(), testBucket, key)
	if errResp == nil {
		t.Errorf("key=%q: DownloadFile expected an error, got nil", key)
	} else if status := errResp.StatusCode(); status != 400 {
		t.Errorf("key=%q: DownloadFile status = %d, want 400", key, status)
	}
	if got.Body != nil {
		t.Errorf("key=%q: DownloadFile Body = %v, want nil", key, got.Body)
	}

	if n := len(fake.putCalls); n != 0 {
		t.Errorf("key=%q: PutObject calls = %d, want 0", key, n)
	}
	if n := len(fake.getCalls); n != 0 {
		t.Errorf("key=%q: GetObject calls = %d, want 0", key, n)
	}
}

// Feature: s3-common-file-utility, Property 7
// Validates: Requirements 3.8
func TestClient_Property7_InvalidKeysBlockSDKCalls(t *testing.T) {
	t.Run("table cases", func(t *testing.T) {
		tests := []struct {
			name string
			key  string
		}{
			{"empty", ""},
			{"leading slash", "/a/b"},
			{"double slash", "a//b"},
			{"url scheme", "https://host/x"},
			{"dot dot segment", "a/../b"},
			{"only dot dot", ".."},
			{"single dot segment", "a/./b"},
			{"only dot", "."},
			{"trailing slash", "a/b/"},
			{"space", "a b"},
			{"backslash", "a\\b"},
			{"non-ascii", "ü/x"},
			{"percent", "a%20b"},
			{"query char", "a?b"},
			{"nul byte", "a\x00b"},
			{"newline", "a\nb"},
			{"too long", strings.Repeat("a", maxObjectKeyBytes+1)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				checkInvalidKeyBlocked(t, tt.key)
			})
		}
	})

	t.Run("random inputs", func(t *testing.T) {
		rng := rand.New(rand.NewSource(7))
		const valid = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_"
		const badChars = " \\:?*#%&=+@!~|<>\"'`;,$()[]{}^\t\n\x00\x7f"
		word := func() string {
			b := make([]byte, 1+rng.Intn(10))
			for i := range b {
				b[i] = valid[rng.Intn(len(valid))]
			}
			return string(b)
		}
		bad := func() string {
			if rng.Intn(4) == 0 {
				return []string{"ü", "日本", "é"}[rng.Intn(3)]
			}
			return string(badChars[rng.Intn(len(badChars))])
		}

		const iterations = 150
		for i := 0; i < iterations; i++ {
			a, b := word(), word()
			var key string
			switch i % 8 {
			case 0:
				key = ""
			case 1:
				key = "/" + a + "/" + b
			case 2:
				key = a + "//" + b
			case 3:
				key = a + "://" + b
			case 4:
				key = a + "/" + []string{"..", "."}[rng.Intn(2)] + "/" + b
			case 5:
				key = a + "/" + b + bad() + word()
			case 6:
				key = strings.Repeat(a+"/", 1+maxObjectKeyBytes/(len(a)+1)) + b
				key = key[:maxObjectKeyBytes+1+rng.Intn(100)%(len(key)-maxObjectKeyBytes)]
			default:
				key = a + "/" + b + "/" // empty trailing segment
			}

			if validateObjectKey(key) {
				t.Fatalf("iter %d: generator produced a valid key %q", i, key)
			}
			checkInvalidKeyBlocked(t, key)
			if t.Failed() {
				t.Fatalf("iter %d failed (key=%q)", i, key)
			}
		}
	})
}

// ---------------------------------------------------------------------------
// Unit tests: per-call bucket, DeleteFile, bucket/key validation, metadata
// Validates: Requirements 6.1, 6.3, 6.4, 6.5, 6.6, 6.7, 9.4
// ---------------------------------------------------------------------------

func TestClient_PerCallBucketReachesSDKInput(t *testing.T) {
	const (
		bucketA = "deviation-bucket"
		bucketB = "other.module-bucket"
		key     = "deviation/0b0c6a53-0000-4000-8000-000000000001"
	)

	fake := newFakeAPI()
	client := newTestClient(fake, 1<<20)
	ctx := context.Background()

	if errResp := client.UploadFile(ctx, bucketA, key, entity.FileUpload{Body: strings.NewReader("x"), Size: 1}); errResp != nil {
		t.Fatalf("UploadFile: %v", errResp)
	}
	if errResp := client.UploadFile(ctx, bucketB, key, entity.FileUpload{Body: strings.NewReader("x"), Size: 1}); errResp != nil {
		t.Fatalf("UploadFile: %v", errResp)
	}
	if _, errResp := client.DownloadFile(ctx, bucketB, key); errResp != nil {
		t.Fatalf("DownloadFile: %v", errResp)
	}
	if errResp := client.DeleteFile(ctx, bucketA, key); errResp != nil {
		t.Fatalf("DeleteFile: %v", errResp)
	}

	if len(fake.putCalls) != 2 || aws.ToString(fake.putCalls[0].Bucket) != bucketA || aws.ToString(fake.putCalls[1].Bucket) != bucketB {
		t.Errorf("put buckets not passed per call: %+v", fake.putCalls)
	}
	if len(fake.getCalls) != 1 || aws.ToString(fake.getCalls[0].Bucket) != bucketB || aws.ToString(fake.getCalls[0].Key) != key {
		t.Errorf("get input wrong: %+v", fake.getCalls)
	}
	if len(fake.delCalls) != 1 || aws.ToString(fake.delCalls[0].Bucket) != bucketA || aws.ToString(fake.delCalls[0].Key) != key {
		t.Errorf("delete input wrong: %+v", fake.delCalls)
	}
}

func TestClient_DeleteFile(t *testing.T) {
	const key = "deviation/0b0c6a53-0000-4000-8000-000000000002"

	tests := []struct {
		name       string
		delErr     error
		wantStatus int // 0 means success
	}{
		{"success", nil, 0},
		{"missing key is not an error", nil, 0},
		{"typed NoSuchKey maps to 404", &types.NoSuchKey{}, 404},
		{"api error NotFound maps to 404", &smithy.GenericAPIError{Code: "NotFound", Message: "m"}, 404},
		{"access denied maps to generic 500", &smithy.GenericAPIError{Code: "AccessDenied", Message: "secret-bucket denied"}, 500},
		{"plain error maps to 500", stdErrors.New("connection reset"), 500},
		{"deadline maps to 504", fmt.Errorf("op: %w", context.DeadlineExceeded), 504},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newStoreFakeAPI() // key was never stored
			fake.delErr = tt.delErr
			client := newTestClient(fake, 1<<20)

			errResp := client.DeleteFile(context.Background(), testBucket, key)
			if tt.wantStatus == 0 {
				if errResp != nil {
					t.Fatalf("got %v, want nil", errResp)
				}
			} else {
				if errResp == nil {
					t.Fatalf("want status %d, got nil", tt.wantStatus)
				}
				if got := errResp.StatusCode(); got != tt.wantStatus {
					t.Errorf("status = %d, want %d", got, tt.wantStatus)
				}
				for _, leak := range []string{"secret-bucket", testBucket, key, "connection reset"} {
					if strings.Contains(errResp.Error(), leak) {
						t.Errorf("error %q leaks %q", errResp.Error(), leak)
					}
				}
			}
			if len(fake.delCalls) != 1 {
				t.Fatalf("DeleteObject calls = %d, want 1", len(fake.delCalls))
			}
			if aws.ToString(fake.delCalls[0].Bucket) != testBucket || aws.ToString(fake.delCalls[0].Key) != key {
				t.Errorf("unexpected delete input: %+v", fake.delCalls[0])
			}
		})
	}
}

func TestClient_DeleteFile_RemovesStoredObject(t *testing.T) {
	const key = "deviation/0b0c6a53-0000-4000-8000-000000000003"
	fake := newStoreFakeAPI()
	client := newTestClient(fake, 1<<20)
	ctx := context.Background()

	if errResp := client.UploadFile(ctx, testBucket, key, entity.FileUpload{Body: strings.NewReader("abc"), Size: 3}); errResp != nil {
		t.Fatalf("UploadFile: %v", errResp)
	}
	if errResp := client.DeleteFile(ctx, testBucket, key); errResp != nil {
		t.Fatalf("DeleteFile: %v", errResp)
	}
	if _, ok := fake.store[key]; ok {
		t.Errorf("object still stored after DeleteFile")
	}
}

func TestClient_InvalidBucketOrKeyMakesNoSDKCall(t *testing.T) {
	const validKey = "deviation/0b0c6a53-0000-4000-8000-000000000004"
	longBucket := strings.Repeat("a", 64)

	tests := []struct {
		name   string
		bucket string
		key    string
	}{
		{"empty bucket", "", validKey},
		{"short bucket", "ab", validKey},
		{"long bucket", longBucket, validKey},
		{"uppercase bucket", "Bucket-Name", validKey},
		{"underscore bucket", "bucket_name", validKey},
		{"leading hyphen bucket", "-bucket", validKey},
		{"trailing dot bucket", "bucket.", validKey},
		{"slash in bucket", "bucket/x", validKey},
		{"empty key", testBucket, ""},
		{"dot dot key", testBucket, "a/../b"},
		{"leading slash key", testBucket, "/a"},
		{"space key", testBucket, "a b"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeAPI()
			client := newTestClient(fake, 1<<20)
			ctx := context.Background()

			upErr := client.UploadFile(ctx, tt.bucket, tt.key, entity.FileUpload{Body: strings.NewReader("x"), Size: 1})
			dl, dlErr := client.DownloadFile(ctx, tt.bucket, tt.key)
			delErr := client.DeleteFile(ctx, tt.bucket, tt.key)

			for op, e := range map[string]interface{ StatusCode() int }{"upload": upErr, "download": dlErr, "delete": delErr} {
				if e == nil || e.StatusCode() != 400 {
					t.Errorf("%s: want status 400, got %v", op, e)
				}
			}
			if upErr == nil || dlErr == nil || delErr == nil {
				t.Fatalf("expected errors from all three operations")
			}
			if dl.Body != nil {
				t.Errorf("download Body = %v, want nil", dl.Body)
			}
			if len(fake.putCalls)+len(fake.getCalls)+len(fake.delCalls) != 0 {
				t.Errorf("SDK called: put=%d get=%d del=%d", len(fake.putCalls), len(fake.getCalls), len(fake.delCalls))
			}
		})
	}
}

func TestClient_UploadWritesFileNameMetadata(t *testing.T) {
	const key = "deviation/0b0c6a53-0000-4000-8000-000000000005"

	tests := []struct {
		name     string
		fileName string
		want     string // expected metadata value; "" with wantSet false means no metadata
		wantSet  bool
	}{
		{"plain name", "report.pdf", "report.pdf", true},
		{"spaces and unicode are escaped to ASCII", "my report ü.pdf", "my%20report%20%C3%BC.pdf", true},
		{"CR and LF are removed", "a\r\nb.txt", "ab.txt", true},
		{"no name writes no metadata", "", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeAPI()
			client := newTestClient(fake, 1<<20)

			errResp := client.UploadFile(context.Background(), testBucket, key, entity.FileUpload{
				Body: strings.NewReader("x"), Size: 1, FileName: tt.fileName,
			})
			if errResp != nil {
				t.Fatalf("UploadFile: %v", errResp)
			}
			if len(fake.putCalls) != 1 {
				t.Fatalf("PutObject calls = %d, want 1", len(fake.putCalls))
			}
			got, ok := fake.putCalls[0].Metadata["original-filename"]
			if ok != tt.wantSet || got != tt.want {
				t.Errorf("metadata = %q (set=%t), want %q (set=%t)", got, ok, tt.want, tt.wantSet)
			}
			if !tt.wantSet && len(fake.putCalls[0].Metadata) != 0 {
				t.Errorf("unexpected metadata: %v", fake.putCalls[0].Metadata)
			}
		})
	}
}

func TestClient_DownloadReadsFileNameMetadata(t *testing.T) {
	const key = "deviation/0b0c6a53-0000-4000-8000-000000000006"

	tests := []struct {
		name     string
		metadata map[string]string
		want     string
	}{
		{"encoded name is decoded", map[string]string{"original-filename": "my%20report%20%C3%BC.pdf"}, "my report ü.pdf"},
		{"plain name", map[string]string{"original-filename": "report.pdf"}, "report.pdf"},
		{"missing metadata gives empty name", nil, ""},
		{"malformed escape gives empty name", map[string]string{"original-filename": "bad%zz"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := newFakeAPI()
			fake.getOut = &awss3.GetObjectOutput{
				Body:     io.NopCloser(bytes.NewReader([]byte("x"))),
				Metadata: tt.metadata,
			}
			client := newTestClient(fake, 1<<20)

			got, errResp := client.DownloadFile(context.Background(), testBucket, key)
			if errResp != nil {
				t.Fatalf("DownloadFile: %v", errResp)
			}
			defer got.Body.Close()
			if got.FileName != tt.want {
				t.Errorf("FileName = %q, want %q", got.FileName, tt.want)
			}
		})
	}
}
