package main

import (
	awss3 "github.com/scalent.io/qms-backend/internal/aws/s3"
	microsoauth "github.com/scalent.io/qms-backend/internal/microsoftOauth"
	"github.com/scalent.io/qms-backend/internal/middleware"
	"github.com/scalent.io/qms-backend/pkg/casbin"
	"github.com/scalent.io/qms-backend/pkg/db/cache"
	"github.com/scalent.io/qms-backend/pkg/db/sqlx"
	"github.com/scalent.io/qms-backend/pkg/server"
	"github.com/scalent.io/qms-backend/services/core/service"
	"github.com/scalent.io/qms-backend/services/core/web"

	"github.com/spf13/viper"
)

type CoreConfig struct {
	Server     *server.Config
	Middleware middleware.Middleware
	DB         *sqlx.DbConfig
	CasbinImpl casbin.CasbinImplConfig
	Cache      cache.Config

	WebConfig            web.Webconfig                    `mapstructure:"web"`
	MicrosoftOAuthConfig microsoauth.MicrosoftOAuthConfig `mapstructure:"microsoftOAuthConfig"`
	AWSS3                awss3.Config                     `mapstructure:"awsS3"`
	Service              service.Config
}

var config CoreConfig

func initConfig() error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.SetEnvPrefix("core")

	err := viper.ReadInConfig()
	if err != nil {
		return err
	}

	viper.Unmarshal(&config)
	return nil
}

func NewCacheConfig() *cache.Config {
	return &config.Cache
}

func NewWebConfig() *web.Webconfig {
	return &config.WebConfig
}

func NewMicrosoftOAuthConfig() *microsoauth.MicrosoftOAuthConfig {
	return &config.MicrosoftOAuthConfig
}

func NewS3Config() *awss3.Config {
	return &config.AWSS3
}

type deviationBucketResolver struct {
	cfg *awss3.Config
}

func (r deviationBucketResolver) DeviationBucket() (string, bool) {
	return r.cfg.BucketForModule(awss3.ModuleDeviation)
}

// NewDeviationBucketResolver resolves the Deviation module bucket from the S3 config.
func NewDeviationBucketResolver(cfg *awss3.Config) service.BucketResolver {
	return deviationBucketResolver{cfg: cfg}
}

// NewDeviationAttachmentLimits builds the deviation attachment limits from the S3 config.
func NewDeviationAttachmentLimits(cfg *awss3.Config) service.DeviationAttachmentLimits {
	return service.DeviationAttachmentLimits{
		MaxAttachments:      service.DEFAULT_DEVIATION_MAX_ATTACHMENTS,
		MaxPerCategory:      service.DEFAULT_DEVIATION_MAX_PER_CATEGORY,
		AllowedExtensions:   service.DefaultDeviationAllowedExtensions(),
		MaxFileSizeBytes:    cfg.MaxUploadSizeBytes,
		AllowedContentTypes: service.DefaultDeviationAllowedContentTypes(),
	}
}

func NewServiceConfig() *service.Config {
	return &config.Service
}
