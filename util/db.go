package util

import (
	"database/sql"
	"errors"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

var ErrNotFound = errors.New("sql: no rows in result set")

// 如果仅是找不到sql rows则继续往下执行
func IsQueryError(err error) bool {
	if err == nil || errors.Is(err, sql.ErrNoRows) {
		return false
	}
	return true
}

func ParseDBQueryError(err error) error {
	if IsQueryError(err) {
		return err
	}
	return nil
}

func GetCurrentTime() string {
	return time.Now().Format("2006-01-02 15:04:05")
}
