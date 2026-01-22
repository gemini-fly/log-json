package logjson

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"
)

// Level 日志级别
type Level int

const (
	DEBUG Level = iota
	INFO
	WARN
	ERROR
	FATAL
)

var levelNames = map[Level]string{
	DEBUG: "DEBUG",
	INFO:  "INFO",
	WARN:  "WARN",
	ERROR: "ERROR",
	FATAL: "FATAL",
}

// LogEntry 日志条目结构
type LogEntry struct {
	AppID    string    `json:"appid"`
	Level    string    `json:"level"`
	CurTime  string    `json:"cur_time"`
	File     string    `json:"file"`
	Line     int       `json:"line"`
	TraceID  string    `json:"traceid"`
	PSpanID  string    `json:"pspanid"`
	SpanID   string    `json:"spanid"`
	Msg      string    `json:"msg"`
	Err      string    `json:"err,omitempty"`
}

// Logger 日志记录器
type Logger struct {
	appID       string
	minLevel    Level
	output      *os.File
	mu          sync.Mutex
	traceID     string
	pspanID     string
	spanID      string
	callDepth   int    // 调用深度，用于获取正确的文件名和行号
	logDir      string // 日志文件目录
	fileOutput  bool   // 是否使用文件输出
	currentDate string // 当前日志文件日期
	stopRotate  chan struct{} // 停止日志切割检查的通道
	rotateWg    sync.WaitGroup // 等待日志切割 goroutine 结束
}

// NewLogger 创建新的日志记录器
func NewLogger(appID string) *Logger {
	return &Logger{
		appID:     appID,
		minLevel:  DEBUG,
		output:    os.Stdout,
		callDepth: 2, // 默认跳过2层：runtime.Caller -> log方法，然后获取Info/Debug等方法的调用者
	}
}

// SetLevel 设置最小日志级别
func (l *Logger) SetLevel(level Level) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.minLevel = level
}

// SetOutput 设置输出目标
func (l *Logger) SetOutput(w *os.File) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.fileOutput && l.output != nil && l.output != os.Stdout && l.output != os.Stderr {
		l.output.Close()
	}
	l.output = w
	l.fileOutput = false
}

// EnableFileOutput 启用按日期自动创建日志文件
// logDir: 日志文件目录，如果为空则使用当前目录
func (l *Logger) EnableFileOutput(logDir string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.logDir = logDir
	if logDir == "" {
		l.logDir = "."
	}

	// 确保目录存在
	if err := os.MkdirAll(l.logDir, 0755); err != nil {
		return fmt.Errorf("创建日志目录失败: %w", err)
	}

	// 如果已经启用了文件输出，先停止之前的切割检查
	if l.fileOutput {
		l.stopRotationChecker()
		// 关闭之前的输出文件（如果不是标准输出）
		if l.output != nil && l.output != os.Stdout && l.output != os.Stderr {
			l.output.Close()
		}
	}

	// 打开今天的日志文件
	if err := l.openTodayLogFile(); err != nil {
		return err
	}

	l.fileOutput = true
	
	// 启动日志切割检查 goroutine
	l.startRotationChecker()

	return nil
}

// startRotationChecker 启动日志切割检查 goroutine
func (l *Logger) startRotationChecker() {
	// 如果已经有运行的 goroutine，先停止它
	if l.stopRotate != nil {
		close(l.stopRotate)
		l.rotateWg.Wait()
	}
	
	l.stopRotate = make(chan struct{})
	l.rotateWg.Add(1)

	go func() {
		defer l.rotateWg.Done()
		ticker := time.NewTicker(1 * time.Minute) // 每分钟检查一次
		defer ticker.Stop()

		for {
			select {
			case <-l.stopRotate:
				return
			case <-ticker.C:
				l.mu.Lock()
				if l.fileOutput {
					today := time.Now().Format("2006-01-02")
					if l.currentDate != today {
						// 日期变化，切换日志文件
						if l.output != nil && l.output != os.Stdout && l.output != os.Stderr {
							l.output.Close()
						}
						if err := l.openTodayLogFile(); err != nil {
							// 如果切换失败，输出到标准错误
							fmt.Fprintf(os.Stderr, "日志文件切换失败: %v\n", err)
						}
					}
				}
				l.mu.Unlock()
			}
		}
	}()
}

// stopRotationChecker 停止日志切割检查
func (l *Logger) stopRotationChecker() {
	if l.stopRotate != nil {
		close(l.stopRotate)
		l.rotateWg.Wait()
		l.stopRotate = nil
	}
}

// Close 关闭日志记录器，释放资源
func (l *Logger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// 停止日志切割检查
	l.stopRotationChecker()

	// 关闭文件输出
	if l.fileOutput && l.output != nil && l.output != os.Stdout && l.output != os.Stderr {
		err := l.output.Close()
		l.output = os.Stdout
		l.fileOutput = false
		return err
	}

	return nil
}

// getLogFileName 获取日志文件名
func (l *Logger) getLogFileName(date string) string {
	return filepath.Join(l.logDir, fmt.Sprintf("%s.log-json.%s", l.appID, date))
}

// openTodayLogFile 打开今天的日志文件
func (l *Logger) openTodayLogFile() error {
	today := time.Now().Format("2006-01-02")
	fileName := l.getLogFileName(today)

	file, err := os.OpenFile(fileName, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("打开日志文件失败: %w", err)
	}

	l.output = file
	l.currentDate = today
	return nil
}

// checkAndRotateLogFile 检查日期并切换日志文件（如果需要）
func (l *Logger) checkAndRotateLogFile() error {
	today := time.Now().Format("2006-01-02")
	if l.currentDate == today {
		return nil // 日期未变化，不需要切换
	}

	// 日期变化，关闭旧文件，打开新文件
	if l.output != nil && l.output != os.Stdout && l.output != os.Stderr {
		l.output.Close()
	}

	return l.openTodayLogFile()
}

// SetCallDepth 设置调用深度（用于调整文件名和行号的获取）
func (l *Logger) SetCallDepth(depth int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.callDepth = depth
}

// SetTraceID 设置追踪ID
func (l *Logger) SetTraceID(traceID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.traceID = traceID
}

// SetPSpanID 设置父Span ID
func (l *Logger) SetPSpanID(pspanID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.pspanID = pspanID
}

// SetSpanID 设置Span ID
func (l *Logger) SetSpanID(spanID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.spanID = spanID
}

// SetTraceInfo 批量设置追踪信息
func (l *Logger) SetTraceInfo(traceID, pspanID, spanID string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.traceID = traceID
	l.pspanID = pspanID
	l.spanID = spanID
}

// log 内部日志记录方法
func (l *Logger) log(level Level, msg string, err error, callDepth int) {
	if level < l.minLevel {
		return
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	// 如果使用文件输出，检查日期并切换文件（双重检查，确保及时切换）
	if l.fileOutput {
		if err := l.checkAndRotateLogFile(); err != nil {
			// 如果切换文件失败，输出到标准错误
			fmt.Fprintf(os.Stderr, "日志文件切换失败: %v\n", err)
		}
	}

	// 获取调用者信息
	_, file, line, ok := runtime.Caller(callDepth)
	if !ok {
		file = "unknown"
		line = 0
	}

	// 构建日志条目
	entry := LogEntry{
		AppID:   l.appID,
		Level:   levelNames[level],
		CurTime: time.Now().Format(time.RFC3339Nano),
		File:    file,
		Line:    line,
		TraceID: l.traceID,
		PSpanID: l.pspanID,
		SpanID:  l.spanID,
		Msg:     msg,
	}

	// 如果有错误，添加错误信息
	if err != nil {
		entry.Err = err.Error()
	}

	// 序列化为JSON
	jsonData, jsonErr := json.Marshal(entry)
	if jsonErr != nil {
		// 如果JSON序列化失败，输出原始信息
		fmt.Fprintf(l.output, "{\"error\":\"failed to marshal log entry: %s\"}\n", jsonErr.Error())
		return
	}

	// 输出JSON日志
	fmt.Fprintln(l.output, string(jsonData))
}

// Debug 记录DEBUG级别日志
func (l *Logger) Debug(msg string) {
	l.log(DEBUG, msg, nil, l.callDepth)
}

// Debugf 记录DEBUG级别日志（格式化）
func (l *Logger) Debugf(format string, args ...interface{}) {
	l.log(DEBUG, fmt.Sprintf(format, args...), nil, l.callDepth)
}

// Info 记录INFO级别日志
func (l *Logger) Info(msg string) {
	l.log(INFO, msg, nil, l.callDepth)
}

// Infof 记录INFO级别日志（格式化）
func (l *Logger) Infof(format string, args ...interface{}) {
	l.log(INFO, fmt.Sprintf(format, args...), nil, l.callDepth)
}

// Warn 记录WARN级别日志
func (l *Logger) Warn(msg string) {
	l.log(WARN, msg, nil, l.callDepth)
}

// Warnf 记录WARN级别日志（格式化）
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.log(WARN, fmt.Sprintf(format, args...), nil, l.callDepth)
}

// Error 记录ERROR级别日志
func (l *Logger) Error(msg string, err error) {
	l.log(ERROR, msg, err, l.callDepth)
}

// Errorf 记录ERROR级别日志（格式化）
func (l *Logger) Errorf(format string, err error, args ...interface{}) {
	l.log(ERROR, fmt.Sprintf(format, args...), err, l.callDepth)
}

// Fatal 记录FATAL级别日志并退出程序
func (l *Logger) Fatal(msg string, err error) {
	l.log(FATAL, msg, err, l.callDepth)
	os.Exit(1)
}

// Fatalf 记录FATAL级别日志（格式化）并退出程序
func (l *Logger) Fatalf(format string, err error, args ...interface{}) {
	l.log(FATAL, fmt.Sprintf(format, args...), err, l.callDepth)
	os.Exit(1)
}

// 全局日志记录器
var defaultLogger *Logger
var defaultLoggerOnce sync.Once

// Init 初始化全局日志记录器
func Init(appID string) {
	defaultLoggerOnce.Do(func() {
		defaultLogger = NewLogger(appID)
	})
}

// GetLogger 获取全局日志记录器
func GetLogger() *Logger {
	if defaultLogger == nil {
		Init("default")
	}
	return defaultLogger
}

// 全局便捷方法
func Debug(msg string) {
	GetLogger().Debug(msg)
}

func Debugf(format string, args ...interface{}) {
	GetLogger().Debugf(format, args...)
}

func Info(msg string) {
	GetLogger().Info(msg)
}

func Infof(format string, args ...interface{}) {
	GetLogger().Infof(format, args...)
}

func Warn(msg string) {
	GetLogger().Warn(msg)
}

func Warnf(format string, args ...interface{}) {
	GetLogger().Warnf(format, args...)
}

func Error(msg string, err error) {
	GetLogger().Error(msg, err)
}

func Errorf(format string, err error, args ...interface{}) {
	GetLogger().Errorf(format, err, args...)
}

func Fatal(msg string, err error) {
	GetLogger().Fatal(msg, err)
}

func Fatalf(format string, err error, args ...interface{}) {
	GetLogger().Fatalf(format, err, args...)
}

func SetLevel(level Level) {
	GetLogger().SetLevel(level)
}

func SetTraceID(traceID string) {
	GetLogger().SetTraceID(traceID)
}

func SetPSpanID(pspanID string) {
	GetLogger().SetPSpanID(pspanID)
}

func SetSpanID(spanID string) {
	GetLogger().SetSpanID(spanID)
}

func SetTraceInfo(traceID, pspanID, spanID string) {
	GetLogger().SetTraceInfo(traceID, pspanID, spanID)
}

func EnableFileOutput(logDir string) error {
	return GetLogger().EnableFileOutput(logDir)
}

func Close() error {
	return GetLogger().Close()
}
