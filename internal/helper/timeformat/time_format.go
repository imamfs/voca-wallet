package timeformat

import "time"

const (
	TimeFormatUTC  = "2006-01-02T15:04:05.000Z"
	TimeFormatGMT7 = "2006-01-02T15:04:05.000-07:00"
)

var (
	gmt7 = time.FixedZone("WIB", 7*60*60)
	utc  = time.UTC
)

func TimeNowGMT7() time.Time {
	return time.Now().In(gmt7)
}

func TimeNowUTC() time.Time {
	return time.Now().In(utc)
}

func ConvertTimeToGMT7(time time.Time) time.Time {
	return time.In(gmt7)
}

func ConvertTimeToUTC(time time.Time) time.Time {
	return time.In(utc)
}

func FormatTimeGMT7(time time.Time) string {
	return time.In(gmt7).Format(TimeFormatGMT7)
}

func FormatTimeUTC(time time.Time) string {
	return time.In(utc).Format(TimeFormatUTC)
}

func ParseTimeGMT7(value string) (time.Time, error) {
	return time.ParseInLocation(TimeFormatGMT7, value, gmt7)
}

func ParseTimeUTC(value string) (time.Time, error) {
	return time.ParseInLocation(TimeFormatUTC, value, utc)
}

func TimeNowGMT7String() string {
	return FormatTimeGMT7(time.Now())
}

func TimeNowUTCString() string {
	return FormatTimeUTC(time.Now())
}
