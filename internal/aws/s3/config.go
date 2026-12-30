package s3

import "errors"

// ModuleBuckets holds the bucket name of each module under "awsS3.modules".
type ModuleBuckets struct {
	Deviation          string `mapstructure:"deviation"`
	DocumentManagement string `mapstructure:"documentManagement"`
	ChangeManagement   string `mapstructure:"changeManagement"`
	CSR                string `mapstructure:"csr"`
}

// Module identifies a QMS module that owns an S3 bucket.
type Module string

// Supported modules.
const (
	ModuleDeviation          Module = "deviation"
	ModuleDocumentManagement Module = "documentManagement"
	ModuleChangeManagement   Module = "changeManagement"
	ModuleCSR                Module = "csr"
)

// Config holds config.yaml values under the "awsS3" key.
// It has no credential fields: the SDK default credential chain is used.
type Config struct {
	Region             string        `mapstructure:"region"`
	Endpoint           string        `mapstructure:"endpoint"`     // optional, for LocalStack or MinIO in development only
	UsePathStyle       bool          `mapstructure:"usePathStyle"` // needed with a custom Endpoint
	MaxUploadSizeBytes int64         `mapstructure:"maxUploadSizeBytes"`
	Modules            ModuleBuckets `mapstructure:"modules"`
}

// BucketForModule returns the configured bucket of a module. The boolean is
// false when the module is unknown or its bucket is empty.
func (c Config) BucketForModule(m Module) (string, bool) {
	var bucket string
	switch m {
	case ModuleDeviation:
		bucket = c.Modules.Deviation
	case ModuleDocumentManagement:
		bucket = c.Modules.DocumentManagement
	case ModuleChangeManagement:
		bucket = c.Modules.ChangeManagement
	case ModuleCSR:
		bucket = c.Modules.CSR
	default:
		return "", false
	}
	if bucket == "" {
		return "", false
	}
	return bucket, true
}

// validate checks the required settings. It makes no network calls.
// Only the Deviation bucket is required at startup; other modules are
// checked when used, through BucketForModule.
func (c Config) validate() error {
	if c.Region == "" {
		return errors.New("s3 config: region is required")
	}
	if c.MaxUploadSizeBytes <= 0 {
		return errors.New("s3 config: maxUploadSizeBytes must be greater than 0")
	}
	if c.Modules.Deviation == "" {
		return errors.New("s3 config: modules.deviation bucket is required")
	}
	return nil
}
