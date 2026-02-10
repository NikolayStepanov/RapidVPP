package logger

import (
	"context"
	"log"
	"os"

	"github.com/NikolayStepanov/RapidVPP/internal/config"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/yaml.v3"

	"github.com/fsnotify/fsnotify"
)

var global *zap.Logger

func ObserveLoggerConfigFile(ctx context.Context, cfg *config.Config) *fsnotify.Watcher {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatalf("observe logger create watcher: %v", err)
	}

	err = watcher.Add(cfg.Logger.NameConfigFile)
	if err != nil {
		log.Fatalf("observe logger level: %v", err)
	}

	go func() {
		for {
			select {
			case event := <-watcher.Events:
				if event.Op&fsnotify.Write == fsnotify.Write {
					if global != nil {
						_ = global.Sync()
					}
					InitLogger(&cfg.Logger)
				}
			case err = <-watcher.Errors:
				if err != nil {
					Error("error while tracking changes in the logger configuration file", zap.Error(err))
				}
			case <-ctx.Done():
				return
			}
		}
	}()
	return watcher
}

func InitLogger(configLogger *config.LoggerConfig) {
	configFile, err := os.Open(configLogger.NameConfigFile)
	if err != nil {
		log.Fatalf("init logger open file: %v", err)
	}
	defer func(configFile *os.File) {
		errCloseConfig := configFile.Close()
		if errCloseConfig != nil {
			log.Fatalf("close file error: %v", errCloseConfig)
		}
	}(configFile)

	decoder := yaml.NewDecoder(configFile)
	if err = decoder.Decode(configLogger); err != nil {
		log.Fatalf("init logger yaml decode: %v", err)
	}

	level := zapcore.InvalidLevel
	if err = level.UnmarshalText([]byte(configLogger.Level)); err != nil {
		log.Fatalf("init logger yaml decode level: %v", err)
	}
	var timeEncoder zapcore.TimeEncoder
	if err = timeEncoder.UnmarshalText([]byte(configLogger.EncoderTime)); err != nil {
		log.Fatalf("init logger yaml decode time encoder: %v", err)
	}

	configZap := zap.NewProductionConfig()
	levelZap := zap.NewAtomicLevelAt(level)
	configZap.OutputPaths = configLogger.OutputPaths
	configZap.Level = levelZap
	log.Printf("Config logger level %s",configZap.Level.String())
	configZap.DisableCaller = true
	configZap.DisableStacktrace = true
	configZap.EncoderConfig.EncodeTime = timeEncoder
	newLogger, err := configZap.Build()
	if err != nil {
		Fatal("init logger build constructs", zap.Error(err))
	}
	global = newLogger
}

func Sync() error {
	return global.Sync()
}

func With(fields ...zap.Field) *zap.Logger {
	return global.With(fields...)
}

func Debug(msg string, fields ...zap.Field) {
	global.Debug(msg, fields...)
}

func Info(msg string, fields ...zap.Field) {
	global.Info(msg, fields...)
}

func Warn(msg string, fields ...zap.Field) {
	global.Warn(msg, fields...)
}

func Error(msg string, fields ...zap.Field) {
	global.Error(msg, fields...)
}

func Fatal(msg string, fields ...zap.Field) {
	global.Fatal(msg, fields...)
}
