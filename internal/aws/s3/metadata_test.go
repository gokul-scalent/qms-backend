package s3

import (
	"math/rand"
	"strings"
	"testing"
	"unicode/utf8"
)

const metadataPropertyIterations = 300

// expectedFileName is an independent model of the sanitizer: drop control
// characters, then keep the longest rune-aligned prefix of at most 255 bytes.
func expectedFileName(in string) string {
	var b strings.Builder
	for _, r := range in {
		if r < 0x20 || r == 0x7F {
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if len(out) <= 255 {
		return out
	}
	n := 0
	for _, r := range out {
		size := utf8.RuneLen(r)
		if n+size > 255 {
			break
		}
		n += size
	}
	return out[:n]
}

func randomFileName(rng *rand.Rand) string {
	pools := [][2]rune{{0x00, 0x1F}, {0x20, 0x7E}, {0x7F, 0x7F}, {0xA0, 0x7FF}, {0x800, 0xD7FF}, {0x10000, 0x1F9FF}}
	n := rng.Intn(400)
	if rng.Intn(5) == 0 {
		n = 250 + rng.Intn(10)
	}
	var b strings.Builder
	for i := 0; i < n; i++ {
		p := pools[rng.Intn(len(pools))]
		b.WriteRune(p[0] + rune(rng.Intn(int(p[1]-p[0])+1)))
	}
	return b.String()
}

func assertMetadataRoundTrip(t *testing.T, in string) {
	t.Helper()
	got := sanitizeFileNameForMetadata(in)
	for i := 0; i < len(got); i++ {
		if got[i] < 0x20 || got[i] >= 0x7F {
			t.Fatalf("Feature: deviation-s3-attachments, Property 4: non-printable-ASCII byte %#x in %q (input %q)", got[i], got, in)
		}
	}
	want := expectedFileName(in)
	dec := decodeFileNameFromMetadata(got)
	if dec != want {
		t.Fatalf("Feature: deviation-s3-attachments, Property 4: round trip got %q want %q", dec, want)
	}
	if len(dec) > maxFileNameBytes {
		t.Fatalf("Feature: deviation-s3-attachments, Property 4: decoded length %d exceeds %d", len(dec), maxFileNameBytes)
	}
}

func TestFileNameMetadata_RoundTrip_Table(t *testing.T) {
	tests := []struct{ name, in string }{
		{"empty", ""},
		{"plain", "report.pdf"},
		{"spaces and percent", "my file 100%.docx"},
		{"crlf injection", "a\r\nX-Evil: 1\r\n.pdf"},
		{"tab and nul and del", "a\tb\x00c\x7fd"},
		{"non ascii", "दस्तावेज़-é-日本語.xlsx"},
		{"emoji", "photo😀.png"},
		{"exactly 255 bytes", strings.Repeat("a", 255)},
		{"256 bytes", strings.Repeat("a", 256)},
		{"multibyte straddles bound", strings.Repeat("a", 254) + "é"},
		{"long multibyte", strings.Repeat("日", 200)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { assertMetadataRoundTrip(t, tt.in) })
	}
}

func TestFileNameMetadata_RoundTrip_Random(t *testing.T) {
	rng := rand.New(rand.NewSource(20240604))
	for i := 0; i < metadataPropertyIterations; i++ {
		assertMetadataRoundTrip(t, randomFileName(rng))
	}
}

func TestBucketNameValidation_Table(t *testing.T) {
	tests := []struct {
		name   string
		bucket string
		want   bool
	}{
		{"valid simple", "qms-deviation", true},
		{"valid with dots", "a.b.c", true},
		{"min length 3", "abc", true},
		{"too short 2", "ab", false},
		{"empty", "", false},
		{"max length 63", strings.Repeat("a", 63), true},
		{"too long 64", strings.Repeat("a", 64), false},
		{"uppercase", "Bucket", false},
		{"underscore", "my_bucket", false},
		{"leading hyphen", "-abc", false},
		{"trailing hyphen", "abc-", false},
		{"leading dot", ".abc", false},
		{"trailing dot", "abc.", false},
		{"slash", "a/b", false},
		{"space", "a b", false},
		{"non ascii", "bücket", false},
		{"newline", "abc\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validateBucketName(tt.bucket); got != tt.want {
				t.Fatalf("validateBucketName(%q) = %v, want %v", tt.bucket, got, tt.want)
			}
		})
	}
}

// bucketModel is an independent statement of the rule from the design.
func bucketModel(s string) bool {
	if len(s) < 3 || len(s) > 63 {
		return false
	}
	alnum := func(c byte) bool { return c >= 'a' && c <= 'z' || c >= '0' && c <= '9' }
	if !alnum(s[0]) || !alnum(s[len(s)-1]) {
		return false
	}
	for i := 0; i < len(s); i++ {
		if !alnum(s[i]) && s[i] != '.' && s[i] != '-' {
			return false
		}
	}
	return true
}

func TestBucketNameValidation_Random(t *testing.T) {
	rng := rand.New(rand.NewSource(20240605))
	good := "abcdefghijklmnopqrstuvwxyz0123456789.-"
	noisy := good + "ABCXYZ_/ \n:é"
	for i := 0; i < 500; i++ {
		alphabet := good
		if i%2 == 1 {
			alphabet = noisy
		}
		runes := []rune(alphabet)
		n := rng.Intn(70)
		var b strings.Builder
		for j := 0; j < n; j++ {
			b.WriteRune(runes[rng.Intn(len(runes))])
		}
		s := b.String()
		if got, want := validateBucketName(s), bucketModel(s); got != want {
			t.Fatalf("Feature: deviation-s3-attachments, Property 8: validateBucketName(%q) = %v, want %v", s, got, want)
		}
	}
}
