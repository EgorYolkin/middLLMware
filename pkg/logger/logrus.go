package logger

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

var Log *logrus.Logger

func NewLogger(cfg LoggerConfig) Logger {
	logger := logrus.New()

	logger.SetLevel(parseLogLevel(cfg.Level))
	logger.SetOutput(io.Discard)

	formatter := createFormatter(cfg.Format, cfg.TimestampFormat)

	if cfg.EnableConsole {
		consoleHook := &writerHook{
			Writer:    os.Stdout,
			Formatter: formatter,
			LogLevels: logrus.AllLevels,
		}
		logger.AddHook(consoleHook)
	}

	if cfg.EnableFile {
		if err := os.MkdirAll(cfg.Directory, os.ModePerm); err != nil {
			panic("failed to create log directory: " + err.Error())
		}

		logFileName := fmt.Sprintf("%s/app-%s.log", cfg.Directory, time.Now().Format("2006-01-02"))
		logFile, err := os.OpenFile(logFileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			panic("failed to open log file: " + err.Error())
		}

		fileHook := &writerHook{
			Writer:    logFile,
			Formatter: formatter,
			LogLevels: logrus.AllLevels,
		}
		logger.AddHook(fileHook)
	}

	if !cfg.EnableConsole && !cfg.EnableFile {
		panic("at least one output (console or file) must be enabled for logger")
	}

	return logger
}

func InitLogger(cfg LoggerConfig) {
	Log = logrus.New()

	Log.SetLevel(parseLogLevel(cfg.Level))
	Log.SetOutput(io.Discard)

	formatter := createFormatter(cfg.Format, cfg.TimestampFormat)

	if cfg.EnableConsole {
		consoleHook := &writerHook{
			Writer:    os.Stdout,
			Formatter: formatter,
			LogLevels: logrus.AllLevels,
		}
		Log.AddHook(consoleHook)
	}

	if cfg.EnableFile {
		if err := os.MkdirAll(cfg.Directory, os.ModePerm); err != nil {
			panic("failed to create log directory: " + err.Error())
		}

		logFileName := fmt.Sprintf("%s/app-%s.log", cfg.Directory, time.Now().Format("2006-01-02"))
		logFile, err := os.OpenFile(logFileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			panic("failed to open log file: " + err.Error())
		}

		fileHook := &writerHook{
			Writer:    logFile,
			Formatter: formatter,
			LogLevels: logrus.AllLevels,
		}
		Log.AddHook(fileHook)
	}

	if !cfg.EnableConsole && !cfg.EnableFile {
		panic("at least one output (console or file) must be enabled for logger")
	}
}

type writerHook struct {
	Writer    io.Writer
	Formatter logrus.Formatter
	LogLevels []logrus.Level
}

func (h *writerHook) Fire(entry *logrus.Entry) error {
	msg, err := h.Formatter.Format(entry)
	if err != nil {
		return err
	}
	_, err = h.Writer.Write(msg)
	return err
}

func (h *writerHook) Levels() []logrus.Level {
	return h.LogLevels
}

func parseLogLevel(level string) logrus.Level {
	switch strings.ToLower(level) {
	case "debug":
		return logrus.DebugLevel
	case "info":
		return logrus.InfoLevel
	case "warn", "warning":
		return logrus.WarnLevel
	case "error":
		return logrus.ErrorLevel
	case "fatal":
		return logrus.FatalLevel
	case "panic":
		return logrus.PanicLevel
	default:
		return logrus.InfoLevel
	}
}

func createFormatter(format string, timestampFormat string) logrus.Formatter {
	switch strings.ToLower(format) {
	case "json":
		return &logrus.JSONFormatter{
			TimestampFormat: timestampFormat,
		}
	case "text":
		return &logrus.TextFormatter{
			TimestampFormat: timestampFormat,
			FullTimestamp:   true,
		}
	default:
		return &logrus.JSONFormatter{
			TimestampFormat: timestampFormat,
		}
	}
}

func ParseBool(value string) bool {
	return strings.ToLower(strings.TrimSpace(value)) == "true"
}
