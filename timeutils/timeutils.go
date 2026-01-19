package timeutils

import (
	"time"
)

func NowString() string { // Текущая дата в виде строки
	return time.Now().Format("2006-01-02 15:04:05")
}
