package utils

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

type LogLevel string

const (
	DEBUG LogLevel = "DEBUG"
	INFO  LogLevel = "INFO"
	WARN  LogLevel = "WARN"
	ERROR LogLevel = "ERROR"
	FATAL LogLevel = "FATAL"
)

type LogEntry struct {
	Timestamp time.Time              `json:"timestamp"`
	Level     LogLevel               `json:"level"`
	Service   string                 `json:"service"`
	Message   string                 `json:"message"`
	Fields    map[string]interface{} `json:"fields,omitempty"`
	RequestID string                 `json:"request_id,omitempty"`
	UserID    string                 `json:"user_id,omitempty"`
	IP        string                 `json:"ip,omitempty"`
	UserAgent string                 `json:"user_agent,omitempty"`
}

type Logger struct {
	service string
	level   LogLevel
}

var (
	DefaultLogger *Logger
)

func init() {
	DefaultLogger = NewLogger("upload-service")
}

func NewLogger(service string) *Logger {
	return &Logger{
		service: service,
		level:   INFO,
	}
}

func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

func (l *Logger) log(level LogLevel, message string, fields map[string]interface{}) {
	if !l.shouldLog(level) {
		return
	}

	entry := LogEntry{
		Timestamp: time.Now(),
		Level:     level,
		Service:   l.service,
		Message:   message,
		Fields:    fields,
	}

	jsonData, err := json.Marshal(entry)
	if err != nil {
		log.Printf("Failed to marshal log entry: %v", err)
		return
	}

	log.Println(string(jsonData))
}

func (l *Logger) shouldLog(level LogLevel) bool {
	levels := map[LogLevel]int{
		DEBUG: 0,
		INFO:  1,
		WARN:  2,
		ERROR: 3,
		FATAL: 4,
	}

	return levels[level] >= levels[l.level]
}

func (l *Logger) Debug(message string, fields ...map[string]interface{}) {
	l.log(DEBUG, message, mergeFields(fields...))
}

func (l *Logger) Info(message string, fields ...map[string]interface{}) {
	l.log(INFO, message, mergeFields(fields...))
}

func (l *Logger) Warn(message string, fields ...map[string]interface{}) {
	l.log(WARN, message, mergeFields(fields...))
}

func (l *Logger) Error(message string, err error, fields ...map[string]interface{}) {
	allFields := mergeFields(fields...)
	if err != nil {
		allFields["error"] = err.Error()
	}
	l.log(ERROR, message, allFields)
}

func (l *Logger) Fatal(message string, err error, fields ...map[string]interface{}) {
	allFields := mergeFields(fields...)
	if err != nil {
		allFields["error"] = err.Error()
	}
	l.log(FATAL, message, allFields)
	os.Exit(1)
}

func mergeFields(fields ...map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	for _, field := range fields {
		for k, v := range field {
			result[k] = v
		}
	}
	return result
}

// Convenience functions for DefaultLogger
func Debug(message string, fields ...map[string]interface{}) {
	DefaultLogger.Debug(message, fields...)
}

func Info(message string, fields ...map[string]interface{}) {
	DefaultLogger.Info(message, fields...)
}

func Warn(message string, fields ...map[string]interface{}) {
	DefaultLogger.Warn(message, fields...)
}

func Error(message string, err error, fields ...map[string]interface{}) {
	DefaultLogger.Error(message, err, fields...)
}

func Fatal(message string, err error, fields ...map[string]interface{}) {
	DefaultLogger.Fatal(message, err, fields...)
}

// Request-specific logging helpers
func LogRequest(method, path, userID, requestID, ip, userAgent string, duration time.Duration, statusCode int) {
	fields := map[string]interface{}{
		"method":      method,
		"path":        path,
		"user_id":     userID,
		"request_id":  requestID,
		"ip":          ip,
		"user_agent":  userAgent,
		"duration_ms": duration.Milliseconds(),
		"status_code": statusCode,
	}

	level := INFO
	if statusCode >= 400 {
		level = ERROR
	}

	DefaultLogger.log(level, fmt.Sprintf("%s %s", method, path), fields)
}

func LogFileUpload(filename, userID, requestID string, size int64, duration time.Duration, success bool) {
	fields := map[string]interface{}{
		"filename":    filename,
		"user_id":     userID,
		"request_id":  requestID,
		"file_size":   size,
		"duration_ms": duration.Milliseconds(),
		"success":     success,
	}

	message := fmt.Sprintf("File upload: %s", filename)
	if success {
		DefaultLogger.Info(message, fields)
	} else {
		DefaultLogger.Error(message, nil, fields)
	}
}
