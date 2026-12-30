package s3

import (
	"math/rand"
	"regexp"
	"strings"
	"testing"
)

// keyTestPrefix contains none of the letters q, x, z, j, k, so file name stems
// built from those letters can never appear in a key by accident.
const keyTestPrefix = "files/deviation"

var uuidV4Key = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// assertGeneratedKey checks the Property 5 invariants for one file name.
// stems are name fragments (excluding the extension) that must not appear in the key.
func assertGeneratedKey(t *testing.T, fileName string, wantExt string, stems ...string) {
	t.Helper()
	key, errResp := BuildObjectKey(keyTestPrefix, fileName)
	if errResp != nil {
		t.Fatalf("BuildObjectKey(%q) returned error: %v", fileName, errResp)
	}
	if !validateObjectKey(key) {
		t.Fatalf("key %q for %q failed validateObjectKey", key, fileName)
	}
	if !strings.HasPrefix(key, keyTestPrefix+"/") {
		t.Fatalf("key %q does not start with %q", key, keyTestPrefix+"/")
	}
	base := strings.TrimPrefix(key, keyTestPrefix+"/")
	id, ext := base, ""
	if len(base) >= 36 {
		id, ext = base[:36], base[36:]
	}
	if !uuidV4Key.MatchString(id) {
		t.Fatalf("key %q for %q: %q is not a uuid v4", key, fileName, id)
	}
	if ext != "" && !regexp.MustCompile(`^\.[a-z0-9]{1,10}$`).MatchString(ext) {
		t.Fatalf("key %q for %q: bad extension %q", key, fileName, ext)
	}
	if wantExt != "*" && ext != wantExt {
		t.Fatalf("key %q for %q: ext %q, want %q", key, fileName, ext, wantExt)
	}
	for _, s := range stems {
		if s != "" && strings.Contains(strings.ToLower(key), strings.ToLower(s)) {
			t.Fatalf("key %q contains file name part %q", key, s)
		}
	}
}

// Feature: s3-common-file-utility, Property 5
// Validates: Requirements 3.1, 3.2, 3.3, 3.4, 3.9
func TestBuildObjectKey_Property5_Table(t *testing.T) {
	tests := []struct {
		name     string
		fileName string
		wantExt  string
		stems    []string
	}{
		{"path traversal", "../../qxzzy.pdf", ".pdf", []string{"qxzzy"}},
		{"windows traversal", `..\..\qxzzy.pdf`, ".pdf", []string{"qxzzy"}},
		{"spaces", "my qxzzy file.docx", ".docx", []string{"qxzzy"}},
		{"unicode", "रिपोर्टqxzzy.png", ".png", []string{"qxzzy", "रिपोर्ट"}},
		{"unicode extension", "qxzzy.päf", "", []string{"qxzzy"}},
		{"no extension", "qxzzykkjj", "", []string{"qxzzykkjj"}},
		{"upper-case extension", "qxzzy.PDF", ".pdf", []string{"qxzzy"}},
		{"over-long extension", "qxzzy.abcdefghijk", "", []string{"qxzzy"}},
		{"ten char extension", "qxzzy.abcdefghij", ".abcdefghij", []string{"qxzzy"}},
		{"trailing dot", "qxzzy.", "", []string{"qxzzy"}},
		{"multiple dots", "qxzzy.tar.gz", ".gz", []string{"qxzzy", "tar"}},
		{"hidden file", ".qxzzy", ".qxzzy", nil},
		{"empty name", "", "", nil},
		{"extension with symbols", "qxzzy.p-f", "", []string{"qxzzy"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertGeneratedKey(t, tt.fileName, tt.wantExt, tt.stems...)
		})
	}
}

// randString returns n characters drawn from alphabet.
func randString(r *rand.Rand, alphabet []rune, n int) string {
	out := make([]rune, n)
	for i := range out {
		out[i] = alphabet[r.Intn(len(alphabet))]
	}
	return string(out)
}

// Feature: s3-common-file-utility, Property 5
// Validates: Requirements 3.1, 3.2, 3.3, 3.4, 3.9
func TestBuildObjectKey_Property5_Random(t *testing.T) {
	r := rand.New(rand.NewSource(5))
	stemChars := []rune("qxzjkQXZJK")
	extChars := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-_ é")
	junk := []string{"../", "..\\", " ", "é", "日本", "%00", ";", "'", "\"", "\n"}

	for i := 0; i < 200; i++ {
		stem := randString(r, stemChars, 6+r.Intn(10))
		name := junk[r.Intn(len(junk))] + stem
		for d := r.Intn(3); d > 0; d-- {
			name += "." + randString(r, extChars, r.Intn(14))
		}
		name += junk[r.Intn(len(junk))]
		// The extension, if any, is validated by the invariants; "*" skips the exact check.
		assertGeneratedKey(t, name, "*", stem)
	}
}

// Feature: s3-common-file-utility, Property 6
// Validates: Requirements 3.5
func TestBuildObjectKey_Property6_Unique(t *testing.T) {
	r := rand.New(rand.NewSource(6))
	fileChars := []rune("abcdefghijklmnopqrstuvwxyz0123456789-_ ")

	// Same prefix and file name every time: keys must still differ.
	fixedNames := []string{"report.pdf", "", "../../etc/passwd", "noext", "a.tar.gz"}
	for _, name := range fixedNames {
		seen := make(map[string]struct{}, 500)
		for i := 0; i < 500; i++ {
			key, errResp := BuildObjectKey(keyTestPrefix, name)
			if errResp != nil {
				t.Fatalf("BuildObjectKey(%q) returned error: %v", name, errResp)
			}
			if _, dup := seen[key]; dup {
				t.Fatalf("duplicate key %q for file name %q at iteration %d", key, name, i)
			}
			seen[key] = struct{}{}
		}
	}

	// Randomly chosen file names under the same prefix, all keys distinct overall.
	seen := make(map[string]struct{}, 500)
	for i := 0; i < 500; i++ {
		name := randString(r, fileChars, 1+r.Intn(12)) + "." + randString(r, fileChars[:36], r.Intn(5))
		key, errResp := BuildObjectKey(keyTestPrefix, name)
		if errResp != nil {
			t.Fatalf("BuildObjectKey(%q) returned error: %v", name, errResp)
		}
		if _, dup := seen[key]; dup {
			t.Fatalf("duplicate key %q for file name %q at iteration %d", key, name, i)
		}
		seen[key] = struct{}{}
	}
}

// refKeyCharset is written independently of validateObjectKey: Requirement 3.7 character set.
var refKeyCharset = regexp.MustCompile(`^[A-Za-z0-9._/-]*$`)

// refValidKey is a reference implementation of Requirement 3.7.
func refValidKey(key string) bool {
	if len(key) == 0 || len(key) > 512 {
		return false
	}
	if !refKeyCharset.MatchString(key) {
		return false
	}
	if key[0] == '/' {
		return false
	}
	if strings.Contains(key, "//") || strings.Contains(key, "://") {
		return false
	}
	// A trailing '/' yields an empty last segment.
	segStart := 0
	for i := 0; i <= len(key); i++ {
		if i == len(key) || key[i] == '/' {
			seg := key[segStart:i]
			if seg == "" || seg == "." || seg == ".." {
				return false
			}
			segStart = i + 1
		}
	}
	return true
}

// Feature: s3-common-file-utility, Property 7
// Validates: Requirements 3.6, 3.7
func TestValidateObjectKey_Property7_Table(t *testing.T) {
	tests := []struct {
		name string
		key  string
		want bool
	}{
		{"empty", "", false},
		{"512 bytes", strings.Repeat("a", 512), true},
		{"513 bytes", strings.Repeat("a", 513), false},
		{"leading slash", "/a/b", false},
		{"double slash", "a//b", false},
		{"scheme", "http://a/b", false},
		{"colon only", "a:b", false},
		{"single dot", ".", false},
		{"dot segment", "a/./b", false},
		{"double dot", "..", false},
		{"dotdot segment", "a/../b", false},
		{"dotdot prefix segment", "../a", false},
		{"empty segment middle", "a//b", false},
		{"trailing slash", "a/b/", false},
		{"only slash", "/", false},
		{"space", "a b", false},
		{"backslash", `a\b`, false},
		{"unicode", "a/é.png", false},
		{"question mark", "a/b?x=1", false},
		{"percent", "a/%2e%2e/b", false},
		{"hidden file segment", "a/.hidden", true},
		{"three dots segment", "a/.../b", true},
		{"simple", "files/deviation/abc.pdf", true},
		{"all allowed chars", "A-Z_a.z/0-9", true},
		{"single char", "a", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validateObjectKey(tt.key); got != tt.want {
				t.Fatalf("validateObjectKey(%q) = %v, want %v", tt.key, got, tt.want)
			}
			if got := refValidKey(tt.key); got != tt.want {
				t.Fatalf("reference refValidKey(%q) = %v, want %v", tt.key, got, tt.want)
			}
		})
	}
}

// Feature: s3-common-file-utility, Property 7
// Validates: Requirements 3.6, 3.7
func TestValidateObjectKey_Property7_Random(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	alphabet := []rune("abcXYZ019-_./././:? %\\é日")
	segments := []string{"a", "B1", "file-1_x", ".", "..", "", "...", ".hid", "é", "a b", "x.pdf", "a:", "a?b"}

	check := func(s string) {
		t.Helper()
		if got, want := validateObjectKey(s), refValidKey(s); got != want {
			t.Fatalf("validateObjectKey(%q) = %v, reference = %v", s, got, want)
		}
	}

	for i := 0; i < 300; i++ {
		check(randString(r, alphabet, r.Intn(24)))
	}
	for i := 0; i < 300; i++ {
		n := 1 + r.Intn(5)
		parts := make([]string, n)
		for j := range parts {
			parts[j] = segments[r.Intn(len(segments))]
		}
		s := strings.Join(parts, "/")
		if r.Intn(6) == 0 {
			s = "/" + s
		}
		if r.Intn(6) == 0 {
			s += "/"
		}
		check(s)
	}
	// Boundary lengths around 512 bytes.
	for _, n := range []int{510, 511, 512, 513, 514} {
		check(strings.Repeat("a", n))
		check(strings.Repeat("a/", n/2))
	}
}
