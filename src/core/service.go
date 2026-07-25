package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func Preflight(req RunRequest) (*PreflightResult, error) {
	rules, err := ReadRules(req.RulesPath)
	if err != nil {
		return nil, err
	}
	files, err := listAttendanceFilesFromRequest(req)
	if err != nil {
		return nil, err
	}
	sources, err := resolveSources(rules.Global, rules.Staff, files)
	if err != nil {
		return nil, err
	}

	sourceByStaff := map[string]SourceResolution{}
	for _, source := range sources {
		sourceByStaff[source.StaffKey] = source
	}

	monthSet := map[string]bool{}
	projectCount := 0
	staffItems := make([]PreflightStaffItem, 0, len(rules.Staff))
	var warnings []string
	for _, staff := range rules.Staff {
		projects := rules.Projects[staff.StaffKey]
		projectCount += len(projects)
		source := sourceByStaff[staff.StaffKey]
		monthCount := len(source.MonthlyJobs)
		if monthCount == 0 {
			days, err := readAttendanceDays(source, SheetJob{SheetName: source.SheetName}, staff, rules.Global)
			if err == nil {
				months := uniqueMonths(days)
				monthCount = len(months)
				for _, month := range months {
					monthSet[month] = true
				}
			} else {
				warnings = append(warnings, err.Error())
			}
		} else {
			for _, job := range source.MonthlyJobs {
				monthSet[job.TargetMonth] = true
			}
		}
		if len(projects) > 0 {
			shareSum := 0.0
			for _, project := range projects {
				shareSum += project.ResearchShare
			}
			if shareSum <= 0 {
				warnings = append(warnings, fmt.Sprintf("人员 %s 未填写项目研发工时占比，将按项目数平均分配。", staff.StaffID))
			}
		}
		staffItems = append(staffItems, PreflightStaffItem{
			StaffID:       staff.StaffID,
			StaffName:     staff.StaffName,
			ResearchRatio: staff.ResearchRatio,
			ProjectCount:  len(projects),
			SourceFile:    source.FileName,
			SheetName:     source.SheetName,
			MonthCount:    monthCount,
		})
	}

	return &PreflightResult{
		StaffCount:      len(rules.Staff),
		MonthCount:      len(monthSet),
		ProjectCount:    projectCount,
		AttendanceFiles: len(files),
		Warnings:        warnings,
		Staff:           staffItems,
		Sources:         sources,
	}, nil
}

func Generate(req RunRequest, emit func(LogEntry)) (*GenerateResult, error) {
	log := func(level, message string) {
		if emit != nil {
			emit(nowLog(level, message))
		}
	}

	if req.OutputDir == "" {
		return nil, fmt.Errorf("请选择输出目录")
	}
	if err := os.MkdirAll(req.OutputDir, 0755); err != nil {
		return nil, fmt.Errorf("无法创建输出目录：%w", err)
	}

	log("info", "正在读取规则设置...")
	rules, err := ReadRules(req.RulesPath)
	if err != nil {
		return nil, err
	}
	log("success", fmt.Sprintf("规则读取完成：%d 名人员", len(rules.Staff)))

	files, err := listAttendanceFilesFromRequest(req)
	if err != nil {
		return nil, err
	}
	log("info", fmt.Sprintf("扫描到考勤文件：%d 个", len(files)))

	sources, err := resolveSources(rules.Global, rules.Staff, files)
	if err != nil {
		return nil, err
	}
	log("success", "考勤来源匹配完成")

	sourceByKey := map[string]SourceResolution{}
	for _, source := range sources {
		sourceByKey[source.StaffKey] = source
	}

	resultsByStaff := map[string][]MonthResult{}
	var summaries []MonthSummary
	for _, staff := range rules.Staff {
		projects := rules.Projects[staff.StaffKey]
		source := sourceByKey[staff.StaffKey]
		jobs := source.MonthlyJobs
		if len(jobs) == 0 {
			jobs = []SheetJob{{SheetName: source.SheetName}}
		}
		log("info", fmt.Sprintf("开始生成：%s %s", staff.StaffID, staff.StaffName))
		for _, job := range jobs {
			days, err := readAttendanceDays(source, job, staff, rules.Global)
			if err != nil {
				return nil, err
			}
			dayGroups := groupDaysByMonth(days, job.TargetMonth)
			months := sortedMonthKeys(dayGroups)
			for _, month := range months {
				monthDays := dayGroups[month]
				result, err := buildMonthResult(staff, projects, monthDays, rules.Global)
				if err != nil {
					return nil, err
				}
				resultsByStaff[staff.StaffKey] = append(resultsByStaff[staff.StaffKey], result)
				summaries = append(summaries, result.Summary)
				log("success", fmt.Sprintf("%s %s 生成完成：计入总工时 %.2f，研发目标 %.2f", staff.StaffID, month, result.Summary.MonthlyTotal, result.Summary.ResearchTarget))
			}
		}
	}

	var outputFiles []string
	keys := make([]string, 0, len(resultsByStaff))
	for key := range resultsByStaff {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		path, err := writeStaffWorkbook(resultsByStaff[key], req.OutputDir)
		if err != nil {
			return nil, err
		}
		outputFiles = append(outputFiles, path)
		log("success", "已输出："+filepath.Base(path))
	}
	log("success", "全部生成完成")
	return &GenerateResult{OutputFiles: outputFiles, Summaries: summaries}, nil
}

func uniqueMonths(days []AttendanceDay) []string {
	set := map[string]bool{}
	for _, day := range days {
		set[day.Month] = true
	}
	return sortedKeys(set)
}

func groupDaysByMonth(days []AttendanceDay, requestedMonth string) map[string][]AttendanceDay {
	out := map[string][]AttendanceDay{}
	for _, day := range days {
		if requestedMonth != "" && day.Month != requestedMonth {
			continue
		}
		out[day.Month] = append(out[day.Month], day)
	}
	return out
}

func sortedMonthKeys(groups map[string][]AttendanceDay) []string {
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func sortedKeys(set map[string]bool) []string {
	keys := make([]string, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
