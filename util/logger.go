package util

// Logger 日志记录器接口
type Logger interface {
	Printf(format string, v ...interface{})
}
