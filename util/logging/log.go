package logging

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
    "time"
)

type LogLevel int 

const (
	DEBUG LogLevel = iota
	INFO 
	WARNING
	ERROR 
	CRITICAL
)

func (l LogLevel) String() string {
	switch l {
	case DEBUG:
		return "DEBUG"
	case INFO:
		return "INFO"
    case WARNING:
        return "WARNING"
	case ERROR:
		return "ERROR"
	case CRITICAL:
		return "CRITICAL"
	default:
		return "UNKNOWN"
	}
}

type Channel struct {
	name	string
	file	*os.File 
	logger	*log.Logger
	level	LogLevel
	mu	sync.RWMutex
}

type Logger struct {
	channels	map[string]*Channel
	mu	sync.RWMutex
}

var globalLogger *Logger 

// Log is the main logger instance for chaining
var Log *Logger

// InitLogging initializes the logging system with default channels
func InitLogging() {
    globalLogger = &Logger{
        channels: make(map[string]*Channel),
    }

    Log = globalLogger
    
    // Create default channels
    err := globalLogger.CreateChannel("app", "logs/app.log", INFO)
    if err != nil {
        log.Fatalf("Failed to create app channel: %v", err)
    }
    
    err = globalLogger.CreateChannel("admin", "logs/admin.log", INFO)
    if err != nil {
        log.Fatalf("Failed to create admin channel: %v", err)
    }
    
    err = globalLogger.CreateChannel("customer", "logs/customer.log", INFO)
    if err != nil {
        log.Fatalf("Failed to create customer channel: %v", err)
    }
    
    log.Println("Logger initialized successfully with channels")
}

// CreateChannel creates a new logging channel
func (l *Logger) CreateChannel(name, filepath string, level LogLevel) error {
    l.mu.Lock()
    defer l.mu.Unlock()
    
    // Create directory if it doesn't exist
    dir := filepath[:strings.LastIndex(filepath, "/")]
    if err := os.MkdirAll(dir, 0755); err != nil {
        return fmt.Errorf("failed to create directory %s: %w", dir, err)
    }
    
    // Open log file
    file, err := os.OpenFile(filepath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
    if err != nil {
        return fmt.Errorf("failed to open log file %s: %w", filepath, err)
    }
    
    // Create logger with custom format
    logger := log.New(file, "", 0) // We'll handle formatting ourselves
    
    channel := &Channel{
        name:   name,
        file:   file,
        logger: logger,
        level:  level,
    }
    
    l.channels[name] = channel
    return nil
}

// GetChannel returns a channel by name
func (l *Logger) Channel(name string) *Channel {
    l.mu.RLock()
    defer l.mu.RUnlock()
    
    channel, exists := l.channels[name]
    if !exists {
        // Return a no-op channel if not found to prevent panics
        return &Channel{
            name:   "unknown",
            logger: log.New(os.Stderr, "", 0),
            level:  CRITICAL, // Only log critical errors for unknown channels
        }
    }
    return channel
}

// getCallerInfo returns information about the caller
func getCallerInfo(skip int) (string, string, int) {
    pc, file, line, ok := runtime.Caller(skip)
    if !ok {
        return "unknown", "unknown", 0
    }
    
    // Get function name
    funcName := runtime.FuncForPC(pc).Name()
    if lastSlash := strings.LastIndex(funcName, "/"); lastSlash >= 0 {
        funcName = funcName[lastSlash+1:]
    }
    
    fileName := filepath.Base(file)
    
    return funcName, fileName, line
}

// log writes a log message to the channel
func (c *Channel) log(level LogLevel, format string, args ...interface{}) {
    if level < c.level {
        return
    }
    
    c.mu.Lock()
    defer c.mu.Unlock()
    
    // Get caller information (skip 3 frames: log -> LogInfo/LogError -> actual caller)
    funcName, filePath, line := getCallerInfo(3)
    
    // Format timestamp
    timestamp := time.Now().Format("2006-01-02 15:04:05")
    
    // Create log message
    message := fmt.Sprintf(format, args...)
    logEntry := fmt.Sprintf("[%s] %s [%s:%d] %s - %s\n", 
        level.String(), 
        timestamp, 
        filePath, 
        line, 
        funcName, 
        message)
    
    c.logger.Print(logEntry)
}

// Channel-specific logging methods
func (c *Channel) Debug(format string, args ...interface{}) {
    c.log(DEBUG, format, args...)
}

func (c *Channel) Info(format string, args ...interface{}) {
    c.log(INFO, format, args...)
}

func (c *Channel) Warning(format string, args ...interface{}) {
    c.log(WARNING, format, args...)
}

func (c *Channel) Error(format string, args ...interface{}) {
    c.log(ERROR, format, args...)
}

func (c *Channel) Critical(format string, args ...interface{}) {
    c.log(CRITICAL, format, args...)
}

// Global convenience functions
func ChannelByName(name string) *Channel {
    return globalLogger.Channel(name)
}

// GetChannel returns a channel by name (with error handling)
func GetChannel(name string) (*Channel, error) {
    globalLogger.mu.RLock()
    defer globalLogger.mu.RUnlock()
    
    channel, exists := globalLogger.channels[name]
    if !exists {
        return nil, fmt.Errorf("channel '%s' not found", name)
    }
    return channel, nil
}

// CreateChannel creates a new channel globally
func CreateChannel(name, filepath string, level LogLevel) error {
    return globalLogger.CreateChannel(name, filepath, level)
}

// Quick logging functions for default app channel
func LogDebug(format string, args ...interface{}) {
    Log.Channel("app").log(DEBUG, format, args...)
}

func LogInfo(format string, args ...interface{}) {
    Log.Channel("app").log(INFO, format, args...)
}

func LogWarning(format string, args ...interface{}) {
    Log.Channel("app").log(WARNING, format, args...)
}

func LogError(format string, args ...interface{}) {
    Log.Channel("app").log(ERROR, format, args...)
}

func LogCritical(format string, args ...interface{}) {
    Log.Channel("app").log(CRITICAL, format, args...)
}

// CloseLogging closes all channels
func CloseLogging() {
    if globalLogger == nil {
        return
    }
    
    globalLogger.mu.Lock()
    defer globalLogger.mu.Unlock()
    
    for _, channel := range globalLogger.channels {
        if channel.file != nil {
            channel.file.Close()
        }
    }
}

// Most elegant and readable
// logging.Log.Channel("admin").Info("Admin user logged in: %s", "admin@example.com")
// logging.Log.Channel("customer").Error("Payment failed")
// logging.Log.Channel("orders").Critical("System down")