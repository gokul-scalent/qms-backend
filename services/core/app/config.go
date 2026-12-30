package main

import (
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

func NewServiceConfig() *service.Config {
	return &config.Service
}
