package core

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

func nowLog(level, message string) LogEntry {
	return LogEntry{
		Time:    time.Now().Format("15:04:05"),
		Level:   level,
		Message: message,
	}
}

func requiredText(value string, fallback ...string) string {
	text := strings.TrimSpace(value)
	if text != "" {
		return text
	}
	if len(fallback) > 0 {
		return fallback[0]
	}
	return ""
}

func staffKey(value string) string {
	return strings.ToUpper(requiredText(value))
}

func safeName(text string) string {
	value := requiredText(text, "未命名")
	replacer := strings.NewReplacer("\\", "_", "/", "_", ":", "_", "*", "_", "?", "_", "\"", "_", "<", "_", ">", "_", "|", "_")
	return replacer.Replace(value)
}

func toBool(value string, fallback bool) bool {
	text := strings.ToLower(requiredText(value))
	if text == "" {
		return fallback
	}
	return text == "是" || text == "true" || text == "yes" || text == "y" || text == "1"
}

func toNumber(value string, fallback float64) float64 {
	text := strings.ReplaceAll(requiredText(value), "，", ".")
	text = strings.ReplaceAll(text, "%", "")
	text = strings.TrimSpace(text)
	if text == "" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return fallback
	}
	return parsed
}

func toInt(value string, fallback int) int {
	return int(math.Trunc(toNumber(value, float64(fallback))))
}

func toRatio(value string, fallback float64) float64 {
	text := requiredText(value)
	if text == "" {
		return fallback
	}
	numeric := toNumber(text, fallback)
	if strings.Contains(text, "%") || numeric > 1 {
		return numeric / 100
	}
	return numeric
}

func toList(value string, fallback []string) []string {
	text := requiredText(value)
	if text == "" {
		return fallback
	}
	parts := regexp.MustCompile(`[,\x{FF0C};\x{FF1B}\s]+`).Split(text, -1)
	out := make([]string, 0, len(parts))
	for _, item := range parts {
		if trimmed := strings.TrimSpace(item); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

func toNumberList(value string, fallback []float64) []float64 {
	items := toList(value, nil)
	out := make([]float64, 0, len(items))
	for _, item := range items {
		parsed := toNumber(item, math.NaN())
		if !math.IsNaN(parsed) && parsed > 0 {
			out = append(out, parsed)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

func roundTo(value, precision float64) float64 {
	if precision <= 0 {
		precision = 0.01
	}
	return math.Round((value/precision)+1e-9) * precision
}

func roundHours(value float64) float64 {
	return math.Round((value+1e-9)*100) / 100
}

func roundOneDecimal(value float64) float64 {
	return math.Round((value+1e-9)*10) / 10
}

func fmtDate(date time.Time) string {
	return date.UTC().Format("2006-01-02")
}

func fmtMonth(date time.Time) string {
	return date.UTC().Format("2006-01")
}

func parseDate(value string) (time.Time, bool) {
	text := strings.TrimSpace(value)
	if text == "" {
		return time.Time{}, false
	}

	// Excel 原始序列号会被某些表保留下来，这里兼容数字日期。
	if serial, err := strconv.ParseFloat(text, 64); err == nil && serial > 10000 {
		base := time.Date(1899, 12, 30, 0, 0, 0, 0, time.UTC)
		return base.Add(time.Duration(serial*24) * time.Hour), true
	}

	text = strings.ReplaceAll(text, "年", "-")
	text = strings.ReplaceAll(text, "月", "-")
	text = strings.ReplaceAll(text, "日", "")
	text = strings.ReplaceAll(text, ".", "-")
	text = strings.ReplaceAll(text, "/", "-")
	if strings.Contains(text, " ") {
		text = strings.Fields(text)[0]
	}

	layouts := []string{"2006-01-02", "2006-1-2", "06-01-02", "06-1-2"}
	for _, layout := range layouts {
		if parsed, err := time.ParseInLocation(layout, text, time.UTC); err == nil {
			return parsed, true
		}
	}
	return time.Time{}, false
}

func numericHours(value string, fallback float64) float64 {
	text := strings.ReplaceAll(value, "，", ".")
	re := regexp.MustCompile(`[^\d.\-]`)
	text = re.ReplaceAllString(text, "")
	if text == "" || text == "-" {
		return fallback
	}
	parsed, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
		return fallback
	}
	return parsed
}

func parseTimeToMinutes(value string) (int, bool) {
	text := strings.TrimSpace(value)
	if text == "" {
		return 0, false
	}
	if serial, err := strconv.ParseFloat(text, 64); err == nil {
		fraction := serial - math.Floor(serial)
		minutes := int(math.Round(fraction * 24 * 60))
		return minutes % (24 * 60), true
	}
	match := regexp.MustCompile(`(\d{1,2}):(\d{2})`).FindStringSubmatch(text)
	if len(match) != 3 {
		return 0, false
	}
	hour, _ := strconv.Atoi(match[1])
	minute, _ := strconv.Atoi(match[2])
	return hour*60 + minute, true
}

func extractPunchMinutes(first, last, punchData string) (int, int, float64, bool) {
	minutes := make([]int, 0, 8)
	if value, ok := parseTimeToMinutes(first); ok {
		minutes = append(minutes, value)
	}
	if value, ok := parseTimeToMinutes(last); ok {
		minutes = append(minutes, value)
	}
	for _, match := range regexp.MustCompile(`(\d{1,2}):(\d{2})`).FindAllStringSubmatch(punchData, -1) {
		hour, _ := strconv.Atoi(match[1])
		minute, _ := strconv.Atoi(match[2])
		minutes = append(minutes, hour*60+minute)
	}
	if len(minutes) == 0 {
		return 0, 0, 0, false
	}
	sort.Ints(minutes)
	unique := make([]int, 0, len(minutes))
	for _, item := range minutes {
		if len(unique) == 0 || unique[len(unique)-1] != item {
			unique = append(unique, item)
		}
	}
	if len(unique) < 2 {
		return unique[0], unique[0], 0, false
	}
	span := unique[len(unique)-1] - unique[0]
	if span < 0 {
		span += 24 * 60
	}
	return unique[0], unique[len(unique)-1], roundHours(float64(span) / 60), span > 0
}

func minuteText(minute int, ok bool) string {
	if !ok {
		return ""
	}
	return fmt.Sprintf("%02d:%02d", minute/60, minute%60)
}

func hasLeaveKeyword(rules AttendanceRules, values ...string) bool {
	text := strings.Join(values, " ")
	for _, keyword := range rules.LeaveKeywords {
		if keyword != "" && strings.Contains(text, keyword) {
			return true
		}
	}
	return false
}

func isHoliday(rules AttendanceRules, date time.Time) bool {
	key := fmtDate(date)
	for _, item := range rules.StatutoryHolidays {
		if strings.TrimSpace(item) == key {
			return true
		}
	}
	return false
}

func containsAny(text string, keywords ...string) bool {
	for _, keyword := range keywords {
		if strings.Contains(text, keyword) {
			return true
		}
	}
	return false
}

func rowCell(row []string, index int) string {
	if index < 0 || index >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[index])
}

func indexOf(headers []string, name string) int {
	for i, header := range headers {
		if strings.TrimSpace(header) == name {
			return i
		}
	}
	return -1
}

func optionalIndex(headers []string, names ...string) int {
	for _, name := range names {
		if idx := indexOf(headers, name); idx >= 0 {
			return idx
		}
	}
	return -1
}

func attendanceStatusForTemplate(status string) string {
	if strings.Contains(status, "休") {
		return "休"
	}
	return "勤"
}
