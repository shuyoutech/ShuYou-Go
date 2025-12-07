package utils

import "time"

// Now 获取当前时间
func Now() time.Time {
	return time.Now()
}

// FormatTime 格式化时间
func FormatTime(t time.Time, layout string) string {
	if layout == "" {
		layout = "2006-01-02 15:04:05"
	}
	return t.Format(layout)
}

// ParseTime 解析时间字符串
func ParseTime(timeStr, layout string) (time.Time, error) {
	if layout == "" {
		layout = "2006-01-02 15:04:05"
	}
	return time.Parse(layout, timeStr)
}

// UnixToTime 时间戳转时间
func UnixToTime(timestamp int64) time.Time {
	return time.Unix(timestamp, 0)
}

// TimeToUnix 时间转时间戳
func TimeToUnix(t time.Time) int64 {
	return t.Unix()
}
