package core

import (
	"fmt"
	"strings"

	"github.com/xuri/excelize/v2"
)

func ReadRules(rulesPath string) (*RulesBundle, error) {
	if strings.TrimSpace(rulesPath) == "" {
		return nil, fmt.Errorf("请选择规则设置.xlsx")
	}
	file, err := excelize.OpenFile(rulesPath)
	if err != nil {
		return nil, fmt.Errorf("无法打开规则表：%w", err)
	}
	defer file.Close()

	globalRows, err := file.GetRows("全局设置")
	if err != nil {
		return nil, fmt.Errorf("规则表缺少工作表“全局设置”：%w", err)
	}
	staffRows, err := file.GetRows("人员规则")
	if err != nil {
		return nil, fmt.Errorf("规则表缺少工作表“人员规则”：%w", err)
	}
	projectRows, err := file.GetRows("人员项目匹配")
	if err != nil {
		return nil, fmt.Errorf("规则表缺少工作表“人员项目匹配”：%w", err)
	}

	global := buildGlobalConfig(readKeyValueRows(globalRows))
	staff := buildStaffRows(readTableRows(staffRows), global)
	projects := buildProjectMap(readTableRows(projectRows))
	if len(staff) == 0 {
		return nil, fmt.Errorf("人员规则表中没有可用人员：请至少启用 1 名人员，并填写人员编号、姓名、研发占比")
	}
	if err := validateProjectShares(staff, projects); err != nil {
		return nil, err
	}
	return &RulesBundle{Global: global, Staff: staff, Projects: projects}, nil
}

func readKeyValueRows(rows [][]string) map[string]string {
	result := map[string]string{}
	for _, row := range rows {
		key := rowCell(row, 0)
		if key == "" || key == "规则项" || strings.HasPrefix(key, "说明") {
			continue
		}
		result[key] = rowCell(row, 1)
	}
	return result
}

func readTableRows(rows [][]string) []map[string]string {
	headerIndex := -1
	var headers []string
	for i, row := range rows {
		hasEnabled := false
		hasStaff := false
		for _, cell := range row {
			text := strings.TrimSpace(cell)
			if text == "启用" {
				hasEnabled = true
			}
			if text == "人员编号" {
				hasStaff = true
			}
		}
		if hasEnabled && hasStaff {
			headerIndex = i
			headers = row
			break
		}
	}
	if headerIndex < 0 {
		return nil
	}

	out := make([]map[string]string, 0, len(rows)-headerIndex-1)
	for _, row := range rows[headerIndex+1:] {
		item := map[string]string{}
		nonEmpty := false
		for i, header := range headers {
			key := strings.TrimSpace(header)
			if key == "" {
				continue
			}
			value := rowCell(row, i)
			item[key] = value
			if value != "" {
				nonEmpty = true
			}
		}
		if nonEmpty {
			out = append(out, item)
		}
	}
	return out
}

func buildGlobalConfig(rules map[string]string) GlobalConfig {
	legacyMode := requiredText(rules["考勤导入模式"])
	attendanceScope := normalizeAttendanceScope(firstNonEmpty(rules["考勤对象"], legacyScope(legacyMode)))
	singleMode := normalizeSingleMode(firstNonEmpty(rules["单人考勤形式"], legacyMode))
	multiMode := normalizeMultiMode(firstNonEmpty(rules["多人考勤形式"], legacyMode))
	return GlobalConfig{
		AttendanceScope:        attendanceScope,
		SingleAttendanceMode:   singleMode,
		MultiAttendanceMode:    multiMode,
		MultiWorkbookName:      requiredText(rules["多人考勤工作簿名"]),
		HourPrecision:          toNumber(rules["小时精度"], 0.01),
		PreferredHourIncrement: toNumber(rules["优先工时倍数"], 0.5),
		MinProjectDayHours:     toNumber(rules["单项目单日最低工时"], 1.5),
		MinProjectsPerDay:      toInt(rules["每日最少项目数"], 2),
		MaxProjectsPerDay:      toInt(rules["每日最多项目数"], 5),
		ProjectShuffleStep:     toInt(rules["项目打散步长"], 7),
		NormalStandardHours:    toNumber(rules["正常标准工时"], 8),
		OutputFileSuffix:       requiredText(rules["输出文件后缀"], "_自然日排序_项目打散"),
		DayMixRules: DayMixRules{
			FullResearchWorkingDayRatio:    toRatio(rules["全研发日占上班日比例"], 0.5),
			FullNonResearchWorkingDayRatio: toRatio(rules["全非研发日占上班日比例"], 0.3),
			FineTuningDayMin:               toInt(rules["精调日最少"], 3),
			FineTuningDayMax:               toInt(rules["精调日最多"], 5),
		},
		AttendanceRules: AttendanceRules{
			WorkStatusText:       requiredText(rules["上班状态文字"], "上班"),
			LeaveStatusText:      requiredText(rules["休假状态文字"], "休假"),
			MarkNoPunchAsLeave:   toBool(rules["无打卡记为休假"], true),
			MarkLeaveRemarkLeave: toBool(rules["请假备注记为休假"], true),
			LeaveKeywords:        toList(rules["请假关键词"], []string{"年假", "事假", "病假", "请假", "调休", "休假"}),
			StatutoryHolidays:    toList(rules["法定节假日日期"], nil),
		},
	}
}

func legacyScope(legacyMode string) string {
	if strings.Contains(legacyMode, "多") {
		return "多人考勤"
	}
	return "单人考勤"
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func normalizeAttendanceScope(value string) string {
	if strings.Contains(requiredText(value, "单人考勤"), "多") {
		return "多人考勤"
	}
	return "单人考勤"
}

func normalizeMultiMode(value string) string {
	text := requiredText(value, "一个文件夹多个工作簿")
	if containsAny(text, "工作表", "工作簿多人", "多张表") {
		return "一个工作簿多张工作表"
	}
	return "一个文件夹多个工作簿"
}

func normalizeSingleMode(value string) string {
	text := requiredText(value, "一个工作簿单张工作表")
	if containsAny(text, "多张", "多月份", "多个月", "月份表") {
		return "一个工作簿多张月份表"
	}
	return "一个工作簿单张工作表"
}

func buildStaffRows(rows []map[string]string, global GlobalConfig) []StaffRule {
	staff := make([]StaffRule, 0, len(rows))
	for _, row := range rows {
		if !toBool(row["启用"], false) {
			continue
		}
		item := StaffRule{
			StaffID:                        requiredText(row["人员编号"]),
			StaffName:                      requiredText(row["姓名"]),
			ResearchRatio:                  toRatio(row["研发占比"], 0),
			AttendanceFileName:             requiredText(row["考勤文件名"]),
			AttendanceSheetName:            requiredText(row["考勤工作表名"]),
			MinProjectsPerResearchDay:      toInt(row["每日最少项目数"], global.MinProjectsPerDay),
			MaxProjectsPerResearchDay:      toInt(row["每日最多项目数"], global.MaxProjectsPerDay),
			MinProjectDayHours:             toNumber(row["单项目单日最低工时"], global.MinProjectDayHours),
			FullResearchWorkingDayRatio:    toRatio(row["全研发日占上班日比例"], global.DayMixRules.FullResearchWorkingDayRatio),
			FullNonResearchWorkingDayRatio: toRatio(row["全非研发日占上班日比例"], global.DayMixRules.FullNonResearchWorkingDayRatio),
			FineTuningDayMin:               toInt(row["精调日最少"], global.DayMixRules.FineTuningDayMin),
			FineTuningDayMax:               toInt(row["精调日最多"], global.DayMixRules.FineTuningDayMax),
			ProjectShuffleStep:             toInt(row["项目打散步长"], global.ProjectShuffleStep),
			DailyHourVariationFactors:      toNumberList(row["工时分散系数"], []float64{0.7, 1.35, 0.85, 1.2, 0.95, 1.5}),
		}
		item.StaffKey = staffKey(item.StaffID)
		if item.StaffID != "" && item.StaffName != "" && item.ResearchRatio > 0 {
			staff = append(staff, item)
		}
	}
	return staff
}

func buildProjectMap(rows []map[string]string) map[string][]ProjectRule {
	result := map[string][]ProjectRule{}
	for _, row := range rows {
		if !toBool(row["启用"], false) {
			continue
		}
		key := staffKey(row["人员编号"])
		code := requiredText(row["项目编号"])
		if key == "" || code == "" {
			continue
		}
		project := ProjectRule{
			Code:          code,
			Name:          requiredText(row["项目名称"], code+"项目"),
			CostCenter:    firstNonEmpty(row["成本中心编号"], row["成本中心"], row["成本中心代码"]),
			ResearchShare: toRatio(row["项目研发工时占比"], 0),
			TotalRatio:    toRatio(row["项目总工时占比"], 0),
		}
		result[key] = append(result[key], project)
	}
	return result
}

func validateProjectShares(staffRows []StaffRule, projectMap map[string][]ProjectRule) error {
	var errors []string
	for _, staff := range staffRows {
		projects := projectMap[staff.StaffKey]
		if len(projects) == 0 {
			errors = append(errors, fmt.Sprintf("人员 %s 未配置启用项目。", staff.StaffID))
			continue
		}
		sum := 0.0
		for _, project := range projects {
			sum += project.ResearchShare
		}
		if sum > 0 && abs(sum-1) > 0.001 {
			errors = append(errors, fmt.Sprintf("人员 %s 的“项目研发工时占比”合计为 %.2f%%，应为 100%%。", staff.StaffID, sum*100))
		}
	}
	if len(errors) > 0 {
		return fmt.Errorf("%s\n请在“人员项目匹配”中调整后重新运行。", strings.Join(errors, "\n"))
	}
	return nil
}

func abs(value float64) float64 {
	if value < 0 {
		return -value
	}
	return value
}
