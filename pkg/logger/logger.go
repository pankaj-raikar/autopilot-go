// Package logger provides structured logging.
package logger

import (
	"io"
	"os"
	"time"

	"github.com/rs/zerolog"
)

// Logger wraps zerolog for structured logging.
type Logger struct {
	log zerolog.Logger
}

// New creates a new logger.
func New(level string, format string) *Logger {
	var output io.Writer = os.Stdout

	if format == "console" {
		output = zerolog.ConsoleWriter{Out: os.Stdout, TimeFormat: time.RFC3339}
	}

	lvl := parseLevel(level)
	log := zerolog.New(output).Level(lvl).With().Timestamp().Logger()

	return &Logger{log: log}
}

func parseLevel(level string) zerolog.Level {
	switch level {
	case "debug":
		return zerolog.DebugLevel
	case "info":
		return zerolog.InfoLevel
	case "warn":
		return zerolog.WarnLevel
	case "error":
		return zerolog.ErrorLevel
	case "fatal":
		return zerolog.FatalLevel
	case "panic":
		return zerolog.PanicLevel
	case "trace":
		return zerolog.TraceLevel
	default:
		return zerolog.InfoLevel
	}
}

// Debug logs a debug message.
func (l *Logger) Debug(msg string, fields ...Field) {
	event := l.log.Debug()
	for _, f := range fields {
		event = f.Apply(event)
	}
	event.Msg(msg)
}

// Info logs an info message.
func (l *Logger) Info(msg string, fields ...Field) {
	event := l.log.Info()
	for _, f := range fields {
		event = f.Apply(event)
	}
	event.Msg(msg)
}

// Warn logs a warning message.
func (l *Logger) Warn(msg string, fields ...Field) {
	event := l.log.Warn()
	for _, f := range fields {
		event = f.Apply(event)
	}
	event.Msg(msg)
}

// Error logs an error message.
func (l *Logger) Error(msg string, fields ...Field) {
	event := l.log.Error()
	for _, f := range fields {
		event = f.Apply(event)
	}
	event.Msg(msg)
}

// Fatal logs a fatal message and exits.
func (l *Logger) Fatal(msg string, fields ...Field) {
	event := l.log.Fatal()
	for _, f := range fields {
		event = f.Apply(event)
	}
	event.Msg(msg)
}

// Field represents a log field.
type Field struct {
	key   string
	value interface{}
}

// Apply applies the field to the event.
func (f Field) Apply(event *zerolog.Event) *zerolog.Event {
	switch v := f.value.(type) {
	case string:
		return event.Str(f.key, v)
	case int:
		return event.Int(f.key, v)
	case int64:
		return event.Int64(f.key, v)
	case bool:
		return event.Bool(f.key, v)
	case error:
		if f.key == "error" || f.key == "" {
			return event.Err(v)
		}
		return event.AnErr(f.key, v)
	default:
		return event.Interface(f.key, v)
	}
}

// String creates a string field.
func String(key, value string) Field {
	return Field{key: key, value: value}
}

// Int creates an int field.
func Int(key string, value int) Field {
	return Field{key: key, value: value}
}

// Int64 creates an int64 field.
func Int64(key string, value int64) Field {
	return Field{key: key, value: value}
}

// Bool creates a bool field.
func Bool(key string, value bool) Field {
	return Field{key: key, value: value}
}

// Err creates an error field.
func Err(err error) Field {
	return Field{key: "error", value: err}
}

// Any creates an interface field.
func Any(key string, value interface{}) Field {
	return Field{key: key, value: value}
}

// Field function creates a field from key-value pair (convenience).
func FieldKV(key string, value interface{}) Field {
	return Field{key: key, value: value}
}
