package config

import (
	"os"
	"path/filepath"
	"time"
)

const (
	defaultHttpHost = ""
	defaultHttpPort = "8080"
	defaultReadHeaderTimeout = 5 * time.Second
	defaultReadTimeout = 10 * time.Second
	defaultWriteTimeout      = 10 * time.Second

	defaultConfigDir            = "configs/"
	defaultLoggerConfigFileName = "logger.yml"
	defaultVPPConfigFileName = "vpp.yml"
	defaultLoggerLevel          = "debug"
	defaultLoggerOutputPaths    = "stdout"
)

type (
	Config struct {
		HTTP   HTTPConfig
		Logger LoggerConfig
		VPP    VPPConfig
	}
	HTTPConfig struct {
		Host string `mapstructure:"host"`
		Port string `mapstructure:"port"`
		ReadHeaderTimeout time.Duration `mapstructure:"read_header_timeout"`
		ReadTimeout       time.Duration `mapstructure:"read_timeout"`
		WriteTimeout      time.Duration `mapstructure:"write_timeout"`
	}
	LoggerConfig struct {
		NameConfigFile string   `mapstructure:"name_config_file"`
		Level          string   `mapstructure:"level" yaml:"level"`
		OutputPaths    []string `mapstructure:"output_paths" yaml:"output_paths"`
		EncoderTime    string   `mapstructure:"encode_time" yaml:"encode_time"`
	}
	VPPConfig struct {
		NameConfigFile string  `mapstructure:"name_config_file"`
		Socket         string  `mapstructure:"api_socket"`
		StreamPoolSize int     `mapstructure:"stream_pool_size"`
	}
)

func Init() *Config {
	cfg := Config{}
	cfg.HTTP.Port = defaultHttpPort
	cfg.HTTP.Host = defaultHttpHost
	cfg.HTTP.ReadHeaderTimeout = defaultReadHeaderTimeout
	cfg.HTTP.ReadTimeout = defaultReadTimeout
	cfg.HTTP.WriteTimeout = defaultWriteTimeout


	configDir := os.Getenv("CONFIG_DIR")
	if configDir == "" {
		configDir = defaultConfigDir
	}

	loggerConfigPath := filepath.Join(configDir, defaultLoggerConfigFileName)
	cfg.Logger.NameConfigFile = loggerConfigPath
	cfg.Logger.Level = defaultLoggerLevel
	cfg.Logger.OutputPaths = []string{
		defaultLoggerOutputPaths,
	}

	cfg.VPP.NameConfigFile = filepath.Join(configDir, defaultVPPConfigFileName)
	return &cfg
}