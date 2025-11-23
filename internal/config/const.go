package config

const (
	FromStart = "0" // 从头开始
)

func IsFromStart(from string) bool {
	return from == FromStart || from == ""
}
