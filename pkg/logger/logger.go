package logger

import (
	"fmt"
	"log"
	"time"
)

// Logger 日志结构体
type Logger struct {
	prefix string
}

// NewLogger 创建新的日志实例
func NewLogger(prefix string) *Logger {
	return &Logger{prefix: prefix}
}

// getTime 获取格式化的时间戳
func (l *Logger) getTime() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

// Info 普通信息日志
func (l *Logger) Info(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("%s [INFO] %s: %s", l.getTime(), l.prefix, msg)
}

// Error 错误日志
func (l *Logger) Error(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("%s [ERROR] %s: %s", l.getTime(), l.prefix, msg)
}

// Fatal 致命错误日志
func (l *Logger) Fatal(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Fatalf("%s [FATAL] %s: %s", l.getTime(), l.prefix, msg)
}

// Debug 调试日志
func (l *Logger) Debug(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("%s [DEBUG] %s: %s", l.getTime(), l.prefix, msg)
}

// Success 成功日志
func (l *Logger) Success(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("%s [SUCCESS] %s: %s", l.getTime(), l.prefix, msg)
}

// Banner 标题横幅
func (l *Logger) Banner(title string) {
	fmt.Printf("\n=== %s ===\n", title)
}

// Section 分段标题
func (l *Logger) Section(title string) {
	fmt.Printf("\n%s\n", title)
}

// Result 结果输出
func (l *Logger) Result(key string, value interface{}) {
	fmt.Printf("   %s: %v\n", key, value)
}

// Separator 分隔符
func (l *Logger) Separator() {
	fmt.Println("---")
}

// 全局函数

// Info 全局信息日志
func Info(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("%s [INFO] %s", getGlobalTime(), msg)
}

// Error 全局错误日志
func Error(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("%s [ERROR] %s", getGlobalTime(), msg)
}

// Fatal 全局致命错误日志
func Fatal(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Fatalf("%s [FATAL] %s", getGlobalTime(), msg)
}

// Debug 全局调试日志
func Debug(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("%s [DEBUG] %s", getGlobalTime(), msg)
}

// Success 全局成功日志
func Success(format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	log.Printf("%s [SUCCESS] %s", getGlobalTime(), msg)
}

// Banner 全局标题横幅
func Banner(title string) {
	fmt.Printf("\n=== %s ===\n", title)
}

// Section 全局分段标题
func Section(title string) {
	fmt.Printf("\n%s\n", title)
}

// Result 全局结果输出
func Result(key string, value interface{}) {
	fmt.Printf("   %s: %v\n", key, value)
}

// Separator 全局分隔符
func Separator() {
	fmt.Println("---")
}

// getGlobalTime 获取全局时间戳
func getGlobalTime() string {
	return time.Now().Format("2006-01-02 15:04:05")
}