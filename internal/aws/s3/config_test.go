package s3

import (
	"math/rand"
	"testing"
)

// Feature: s3-common-file-utility, Property 10
// Validates: Requirements 6.2
func TestConfig_Validate_Table(t *testing.T) {
	tests := []struct {
		name    string
		cfg     Config
		wantErr bool
	}{
		{"valid", Config{Region: "ap-south-1", Modules: ModuleBuckets{Deviation: "b"}, MaxUploadSizeBytes: 1}, false},
		{"valid with endpoint", Config{Region: "r", Modules: ModuleBuckets{Deviation: "b"}, Endpoint: "http://localhost:9000", UsePathStyle: true, MaxUploadSizeBytes: 26214400}, false},
		{"empty region", Config{Modules: ModuleBuckets{Deviation: "b"}, MaxUploadSizeBytes: 1}, true},
		{"empty deviation bucket", Config{Region: "r", MaxUploadSizeBytes: 1}, true},
		{"zero max size", Config{Region: "r", Modules: ModuleBuckets{Deviation: "b"}}, true},
		{"negative max size", Config{Region: "r", Modules: ModuleBuckets{Deviation: "b"}, MaxUploadSizeBytes: -1}, true},
		{"all empty", Config{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.cfg.validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// Feature: s3-common-file-utility, Property 10
// Validates: Requirements 6.2
func TestConfig_Validate_Random(t *testing.T) {
	rng := rand.New(rand.NewSource(10))
	randStr := func() string {
		if rng.Intn(3) == 0 {
			return ""
		}
		b := make([]byte, 1+rng.Intn(20))
		for i := range b {
			b[i] = byte('a' + rng.Intn(26))
		}
		return string(b)
	}
	randSize := func() int64 {
		switch rng.Intn(4) {
		case 0:
			return 0
		case 1:
			return -rng.Int63n(1 << 40)
		case 2:
			return 1
		default:
			return 1 + rng.Int63n(1<<40)
		}
	}

	const iterations = 500
	for i := 0; i < iterations; i++ {
		cfg := Config{
			Region:             randStr(),
			Modules:            ModuleBuckets{Deviation: randStr()},
			Endpoint:           randStr(),
			UsePathStyle:       rng.Intn(2) == 0,
			MaxUploadSizeBytes: randSize(),
		}
		wantErr := cfg.Region == "" || cfg.Modules.Deviation == "" || cfg.MaxUploadSizeBytes <= 0
		err := cfg.validate()
		if (err != nil) != wantErr {
			t.Fatalf("iteration %d: cfg=%+v: got err=%v, wantErr=%v", i, cfg, err, wantErr)
		}
	}
}

// Feature: deviation-s3-attachments, Property 9: Module bucket resolution and config validation
// Validates: Requirements 7.2, 7.3, 7.4
func TestConfig_BucketForModule_Table(t *testing.T) {
	full := ModuleBuckets{Deviation: "dev-b", DocumentManagement: "dms-b", ChangeManagement: "cms-b", CSR: "csr-b"}
	tests := []struct {
		name       string
		modules    ModuleBuckets
		module     Module
		wantBucket string
		wantOK     bool
	}{
		{"deviation set", full, ModuleDeviation, "dev-b", true},
		{"document management set", full, ModuleDocumentManagement, "dms-b", true},
		{"change management set", full, ModuleChangeManagement, "cms-b", true},
		{"csr set", full, ModuleCSR, "csr-b", true},
		{"deviation empty", ModuleBuckets{}, ModuleDeviation, "", false},
		{"document management empty", ModuleBuckets{Deviation: "d"}, ModuleDocumentManagement, "", false},
		{"change management empty", ModuleBuckets{Deviation: "d"}, ModuleChangeManagement, "", false},
		{"csr empty", ModuleBuckets{Deviation: "d"}, ModuleCSR, "", false},
		{"unknown module", full, Module("unknown"), "", false},
		{"empty module name", full, Module(""), "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := Config{Region: "r", MaxUploadSizeBytes: 1, Modules: tt.modules}
			got, ok := cfg.BucketForModule(tt.module)
			if got != tt.wantBucket || ok != tt.wantOK {
				t.Fatalf("BucketForModule(%q) = (%q, %v), want (%q, %v)", tt.module, got, ok, tt.wantBucket, tt.wantOK)
			}
		})
	}
}

// Feature: deviation-s3-attachments, Property 9: Module bucket resolution and config validation
// Validates: Requirements 7.2, 7.3, 7.4
func TestConfig_ModuleBuckets_Random(t *testing.T) {
	rng := rand.New(rand.NewSource(9))
	randBucket := func() string {
		if rng.Intn(2) == 0 {
			return ""
		}
		b := make([]byte, 3+rng.Intn(20))
		for i := range b {
			b[i] = byte('a' + rng.Intn(26))
		}
		return string(b)
	}
	randRegion := func() string {
		if rng.Intn(3) == 0 {
			return ""
		}
		return "ap-south-1"
	}
	randSize := func() int64 {
		switch rng.Intn(3) {
		case 0:
			return 0
		case 1:
			return -1 - rng.Int63n(1<<20)
		default:
			return 1 + rng.Int63n(1<<30)
		}
	}

	const iterations = 500
	for i := 0; i < iterations; i++ {
		mods := ModuleBuckets{
			Deviation:          randBucket(),
			DocumentManagement: randBucket(),
			ChangeManagement:   randBucket(),
			CSR:                randBucket(),
		}
		cfg := Config{Region: randRegion(), MaxUploadSizeBytes: randSize(), Modules: mods}

		wantErr := cfg.Region == "" || cfg.MaxUploadSizeBytes <= 0 || mods.Deviation == ""
		if err := cfg.validate(); (err != nil) != wantErr {
			t.Fatalf("iteration %d: cfg=%+v: validate() err=%v, wantErr=%v", i, cfg, err, wantErr)
		}

		expected := map[Module]string{
			ModuleDeviation:          mods.Deviation,
			ModuleDocumentManagement: mods.DocumentManagement,
			ModuleChangeManagement:   mods.ChangeManagement,
			ModuleCSR:                mods.CSR,
		}
		for m, want := range expected {
			got, ok := cfg.BucketForModule(m)
			if ok != (want != "") || got != want {
				t.Fatalf("iteration %d: BucketForModule(%q) = (%q, %v), want (%q, %v)", i, m, got, ok, want, want != "")
			}
		}
		if got, ok := cfg.BucketForModule(Module("other")); ok || got != "" {
			t.Fatalf("iteration %d: unknown module returned (%q, %v)", i, got, ok)
		}
	}
}
