package core

import (
	"fmt"
	"sort"
	"strings"

	"github.com/xuri/excelize/v2"
)

type attendanceColumnIndex struct {
	id            int
	name          int
	status        int
	date          int
	shift         int
	first         int
	last          int
	actualTotal   int
	originalTotal int
	expectedTotal int
	paidLeave     int
	unpaidLeave   int
	absence       int
	dept          int
	remark        int
	punchData     int
}

func readAttendanceDays(source SourceResolution, job SheetJob, staff StaffRule, global GlobalConfig) ([]AttendanceDay, error) {
	f, err := excelize.OpenFile(source.SourceFile)
	if err != nil {
		return nil, fmt.Errorf("无法打开考勤文件 %s：%w", source.FileName, err)
	}
	defer f.Close()

	sheetNames := sheetNamesForJob(f, source, job)
	var collected []AttendanceDay
	for order, sheetName := range sheetNames {
		rows, err := f.GetRows(sheetName)
		if err != nil {
			continue
		}
		headerIndex := findAttendanceHeader(rows)
		if headerIndex < 0 {
			if len(sheetNames) == 1 {
				return nil, fmt.Errorf("无法识别原始考勤表表头（工作表：%s）", sheetName)
			}
			continue
		}
		headers := rows[headerIndex]
		idx, err := buildAttendanceIndex(headers, sheetName)
		if err != nil {
			return nil, err
		}
		for _, row := range rows[headerIndex+1:] {
			if !rowHasValue(row) {
				continue
			}
			day, ok := parseAttendanceRow(row, idx, sheetName, order, staff, global)
			if !ok {
				continue
			}
			if job.TargetMonth != "" && day.Month != job.TargetMonth {
				continue
			}
			collected = append(collected, day)
		}
	}
	if len(collected) == 0 {
		if job.TargetMonth != "" {
			return nil, fmt.Errorf("未找到 %s 的考勤记录", job.TargetMonth)
		}
		return nil, fmt.Errorf("未找到可用考勤记录")
	}
	return dedupeAttendanceDays(collected), nil
}

func sheetNamesForJob(f *excelize.File, source SourceResolution, job SheetJob) []string {
	if len(job.SourceSheetNames) > 0 {
		return job.SourceSheetNames
	}
	if job.SheetName != "" {
		return []string{job.SheetName}
	}
	if source.SheetName != "" {
		return []string{source.SheetName}
	}
	if len(f.GetSheetList()) > 0 {
		return []string{f.GetSheetList()[0]}
	}
	return nil
}

func findAttendanceHeader(rows [][]string) int {
	for i, row := range rows {
		hasID := false
		hasDate := false
		for _, cell := range row {
			text := strings.TrimSpace(cell)
			if text == "虚拟号" {
				hasID = true
			}
			if text == "考勤日期" {
				hasDate = true
			}
		}
		if hasID && hasDate {
			return i
		}
	}
	return -1
}

func buildAttendanceIndex(headers []string, sheetName string) (attendanceColumnIndex, error) {
	idx := attendanceColumnIndex{
		id:            indexOf(headers, "虚拟号"),
		name:          optionalIndex(headers, "姓名", "人员姓名", "员工姓名", "姓名/名称", "名称"),
		status:        indexOf(headers, "考勤状态"),
		date:          indexOf(headers, "考勤日期"),
		shift:         optionalIndex(headers, "当前班次", "班次", "考勤班次", "排班班次", "班次信息"),
		first:         optionalIndex(headers, "首打卡(不带日期+)", "首打卡(不带日期)", "首打卡", "首次打卡", "第一段上班时间", "上班打卡", "上班时间"),
		last:          optionalIndex(headers, "末打卡(不带日期)", "末打卡", "末次打卡", "第一段下班时间", "下班打卡", "下班时间"),
		actualTotal:   optionalIndex(headers, "每日实际出勤时数", "实际出勤时数", "实际出勤工时", "实际出勤小时", "出勤时数", "出勤工时", "实际工时", "出勤时长"),
		originalTotal: optionalIndex(headers, "总出勤工时", "出勤总工时", "总出勤时数"),
		expectedTotal: optionalIndex(headers, "应出勤时数", "应出勤工时", "标准出勤时数", "标准出勤工时"),
		paidLeave:     optionalIndex(headers, "带薪假总时长", "请假时长（天）", "请假时长(天)"),
		unpaidLeave:   optionalIndex(headers, "扣薪假总时长"),
		absence:       optionalIndex(headers, "缺勤时长", "旷工小时数"),
		dept:          optionalIndex(headers, "部门", "行政组织", "考勤地点", "考勤业务组织", "考勤组织"),
		remark:        optionalIndex(headers, "备注"),
		punchData:     optionalIndex(headers, "打卡数据", "打卡记录", "打卡时间", "打卡明细"),
	}
	if idx.id < 0 || idx.status < 0 || idx.date < 0 {
		return idx, fmt.Errorf("缺少必需字段：虚拟号/考勤状态/考勤日期（工作表：%s）", sheetName)
	}
	hasHourSource := idx.actualTotal >= 0 || idx.originalTotal >= 0 || idx.punchData >= 0 || idx.first >= 0 || idx.last >= 0
	if !hasHourSource {
		return idx, fmt.Errorf("缺少可计算工时的字段：每日实际出勤时数/实际出勤工时/出勤时长/总出勤工时/打卡数据/首末打卡/第一段上下班时间（工作表：%s）", sheetName)
	}
	return idx, nil
}

func parseAttendanceRow(row []string, idx attendanceColumnIndex, sheetName string, sourceOrder int, staff StaffRule, global GlobalConfig) (AttendanceDay, bool) {
	date, ok := parseDate(rowCell(row, idx.date))
	if !ok {
		return AttendanceDay{}, false
	}

	firstMinute, lastMinute, punchSpanHours, validPunch := extractPunchMinutes(rowCell(row, idx.first), rowCell(row, idx.last), rowCell(row, idx.punchData))
	actualHours := numericHours(rowCell(row, idx.actualTotal), 0)
	originalHours := numericHours(rowCell(row, idx.originalTotal), 0)
	expectedHours := numericHours(rowCell(row, idx.expectedTotal), 0)
	paidLeave := numericHours(rowCell(row, idx.paidLeave), 0)
	unpaidLeave := numericHours(rowCell(row, idx.unpaidLeave), 0)
	absence := numericHours(rowCell(row, idx.absence), 0)

	// 与“应出勤不计入修正版”保持一致：应出勤只作为参考标准，不参与计入总工时。
	workHours := 0.0
	reason := "无有效上下班打卡"
	switch {
	case actualHours > 0:
		workHours = actualHours
		reason = "每日实际出勤时数"
	case validPunch:
		workHours = punchSpanHours
		reason = "上下班打卡时长"
	case originalHours > 0:
		workHours = originalHours
		reason = "原表总出勤工时"
	}

	leaveByData := paidLeave > 0 || unpaidLeave > 0 || absence > 0
	leaveByRemark := global.AttendanceRules.MarkLeaveRemarkLeave && hasLeaveKeyword(global.AttendanceRules, rowCell(row, idx.remark), rowCell(row, idx.status), rowCell(row, idx.punchData))
	holiday := isHoliday(global.AttendanceRules, date)
	status := global.AttendanceRules.LeaveStatusText
	if workHours > 0 && !leaveByData && !leaveByRemark && !holiday {
		status = global.AttendanceRules.WorkStatusText
	} else if leaveByData {
		reason = "请假/缺勤时长"
	} else if leaveByRemark {
		reason = "请假备注"
	} else if holiday {
		reason = "法定节假日"
	}

	firstOK := validPunch || rowCell(row, idx.first) != ""
	lastOK := validPunch || rowCell(row, idx.last) != ""
	return AttendanceDay{
		StaffID:          requiredText(rowCell(row, idx.id), staff.StaffID),
		StaffName:        requiredText(rowCell(row, idx.name), staff.StaffName),
		Date:             date,
		DateText:         fmtDate(date),
		Month:            fmtMonth(date),
		OriginalStatus:   rowCell(row, idx.status),
		AttendanceStatus: status,
		Reason:           reason,
		Shift:            rowCell(row, idx.shift),
		FirstPunch:       minuteText(firstMinute, firstOK),
		LastPunch:        minuteText(lastMinute, lastOK),
		WorkHours:        roundHours(workHours),
		StandardHours:    expectedHours,
		OriginalHours:    originalHours,
		PaidLeave:        paidLeave,
		UnpaidLeave:      unpaidLeave,
		Absence:          absence,
		Dept:             rowCell(row, idx.dept),
		Remark:           rowCell(row, idx.remark),
		PunchData:        rowCell(row, idx.punchData),
		SourceSheet:      sheetName,
		SourceOrder:      sourceOrder,
	}, true
}

func rowHasValue(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return true
		}
	}
	return false
}

func dedupeAttendanceDays(rows []AttendanceDay) []AttendanceDay {
	byDate := map[string]AttendanceDay{}
	for _, row := range rows {
		current, exists := byDate[row.DateText]
		if !exists || attendanceSourceScore(row) >= attendanceSourceScore(current) {
			byDate[row.DateText] = row
		}
	}
	out := make([]AttendanceDay, 0, len(byDate))
	for _, row := range byDate {
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Date.Before(out[j].Date)
	})
	return out
}

func attendanceSourceScore(row AttendanceDay) int {
	score := row.SourceOrder
	if row.WorkHours > 0 {
		score += 1000
	}
	return score
}
