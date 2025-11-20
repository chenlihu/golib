package common

import "time"

func Format(value string) string {
	return value
}

func FormatDate(date time.Time) string {
	return date.Format("2006-01-02")
}

func FormatTime(time time.Time) string {
	return time.Format("15:04:05")
}

func FormatDateTime(dateTime time.Time) string {
	return dateTime.Format("2006-01-02 15:04:05")
}
