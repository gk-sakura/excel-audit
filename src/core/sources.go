package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/xuri/excelize/v2"
)

func listAttendanceFiles(inputDir string) ([]AttendanceFile, error) {
	if strings.TrimSpace(inputDir) == "" {
		return nil, fmt.Errorf("请选择考勤表文件夹")
	}
	entries, err := os.ReadDir(inputDir)
	if err != nil {
		return nil, fmt.Errorf("无法读取考勤表文件夹：%w", err)
	}
	files := make([]AttendanceFile, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.EqualFold(filepath.Ext(name), ".xlsx") || strings.HasPrefix(name, "~$") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, AttendanceFile{
			Name:     name,
			FullPath: filepath.Join(inputDir, name),
			ModTime:  info.ModTime(),
		})
	}
	sort.Slice(files, func(i, j int) bool {
		return files[i].ModTime.After(files[j].ModTime)
	})
	return files, nil
}

func listAttendanceFilesFromRequest(req RunRequest) ([]AttendanceFile, error) {
	mode := requiredText(req.AttendanceSourceMode, "folder")
	if mode == "workbook" {
		if strings.TrimSpace(req.AttendanceWorkbook) == "" {
			return nil, fmt.Errorf("请选择考勤工作簿")
		}
		if !strings.EqualFold(filepath.Ext(req.AttendanceWorkbook), ".xlsx") {
			return nil, fmt.Errorf("考勤工作簿必须是 .xlsx 文件")
		}
		info, err := os.Stat(req.AttendanceWorkbook)
		if err != nil {
			return nil, fmt.Errorf("无法读取考勤工作簿：%w", err)
		}
		if info.IsDir() {
			return nil, fmt.Errorf("请选择一个 .xlsx 考勤工作簿，而不是文件夹")
		}
		name := filepath.Base(req.AttendanceWorkbook)
		if strings.HasPrefix(name, "~$") {
			return nil, fmt.Errorf("不能选择 Excel 临时文件：%s", name)
		}
		return []AttendanceFile{{
			Name:     name,
			FullPath: req.AttendanceWorkbook,
			ModTime:  info.ModTime(),
		}}, nil
	}
	return listAttendanceFiles(req.AttendanceDir)
}

func resolveSources(global GlobalConfig, staffRows []StaffRule, attendanceFiles []AttendanceFile) ([]SourceResolution, error) {
	if len(attendanceFiles) == 0 {
		return nil, fmt.Errorf("请先把考勤 Excel 文件放到考勤表文件夹")
	}
	if global.AttendanceScope == "单人考勤" && len(staffRows) != 1 {
		return nil, fmt.Errorf("当前“考勤对象”为单人考勤，请在“人员规则”中只启用 1 名人员")
	}

	useMultiSheet := global.AttendanceScope == "多人考勤" && global.MultiAttendanceMode == "一个工作簿多张工作表"
	useSingleMonthlySheets := global.AttendanceScope == "单人考勤" && global.SingleAttendanceMode == "一个工作簿多张月份表"

	var globalWorkbook *AttendanceFile
	var globalSheets []string
	if useMultiSheet {
		if file := findFileByName(attendanceFiles, global.MultiWorkbookName); file != nil {
			globalWorkbook = file
		} else if len(attendanceFiles) == 1 {
			globalWorkbook = &attendanceFiles[0]
		}
		if globalWorkbook == nil {
			return nil, fmt.Errorf("无法确定多人考勤工作簿，请在“全局设置”的“多人考勤工作簿名”填写准确文件名")
		}
		sheets, err := getSheetNames(globalWorkbook.FullPath)
		if err != nil {
			return nil, err
		}
		globalSheets = sheets
	}

	resolved := make([]SourceResolution, 0, len(staffRows))
	for _, staff := range staffRows {
		if useMultiSheet {
			sheetName := pickSheetName(globalSheets, staff, len(staffRows) == 1)
			if sheetName == "" {
				return nil, fmt.Errorf("未找到人员 %s %s 对应的工作表", staff.StaffID, staff.StaffName)
			}
			resolved = append(resolved, SourceResolution{
				StaffID:    staff.StaffID,
				StaffKey:   staff.StaffKey,
				FileName:   globalWorkbook.Name,
				SourceFile: globalWorkbook.FullPath,
				SheetName:  sheetName,
			})
			continue
		}

		allowSingleFallback := global.AttendanceScope == "单人考勤" && len(staffRows) == 1
		file := findFileForStaff(attendanceFiles, staff, allowSingleFallback)
		if file == nil {
			return nil, fmt.Errorf("未找到人员 %s %s 对应的考勤文件", staff.StaffID, staff.StaffName)
		}
		source := SourceResolution{
			StaffID:    staff.StaffID,
			StaffKey:   staff.StaffKey,
			FileName:   file.Name,
			SourceFile: file.FullPath,
		}
		if useSingleMonthlySheets {
			sheets, err := getSheetNames(file.FullPath)
			if err != nil {
				return nil, err
			}
			requested := sheets
			if staff.AttendanceSheetName != "" {
				requested = nil
				for _, sheet := range sheets {
					if sheet == staff.AttendanceSheetName || strings.Contains(sheet, staff.AttendanceSheetName) {
						requested = append(requested, sheet)
					}
				}
			}
			jobs, err := detectMonthsBySheet(file.FullPath, requested)
			if err != nil {
				return nil, err
			}
			if len(jobs) == 0 {
				return nil, fmt.Errorf("未能在 %s 中识别到带“考勤日期”的月份工作表", file.Name)
			}
			source.MonthlyJobs = jobs
			if len(jobs) == 1 {
				source.SheetName = jobs[0].SheetName
			}
		}
		resolved = append(resolved, source)
	}
	return resolved, nil
}

func findFileByName(files []AttendanceFile, requestedName string) *AttendanceFile {
	name := requiredText(requestedName)
	if name == "" {
		return nil
	}
	lower := strings.ToLower(name)
	for i := range files {
		if files[i].Name == name {
			return &files[i]
		}
	}
	for i := range files {
		if strings.Contains(strings.ToLower(files[i].Name), lower) {
			return &files[i]
		}
	}
	return nil
}

func findFileForStaff(files []AttendanceFile, staff StaffRule, allowSingleFallback bool) *AttendanceFile {
	if file := findFileByName(files, staff.AttendanceFileName); file != nil {
		return file
	}
	var byID []int
	for i, file := range files {
		if strings.Contains(strings.ToUpper(file.Name), staff.StaffKey) {
			byID = append(byID, i)
		}
	}
	if len(byID) == 1 {
		return &files[byID[0]]
	}
	var byName []int
	for i, file := range files {
		if staff.StaffName != "" && strings.Contains(file.Name, staff.StaffName) {
			byName = append(byName, i)
		}
	}
	if len(byName) == 1 {
		return &files[byName[0]]
	}
	if allowSingleFallback && len(files) == 1 {
		return &files[0]
	}
	return nil
}

func getSheetNames(filePath string) ([]string, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("无法打开考勤工作簿：%w", err)
	}
	defer f.Close()
	return f.GetSheetList(), nil
}

func pickSheetName(sheetNames []string, staff StaffRule, allowSingleFallback bool) string {
	if staff.AttendanceSheetName != "" {
		for _, name := range sheetNames {
			if name == staff.AttendanceSheetName {
				return name
			}
		}
	}
	var byID []string
	for _, name := range sheetNames {
		if strings.Contains(strings.ToUpper(name), staff.StaffKey) {
			byID = append(byID, name)
		}
	}
	if len(byID) == 1 {
		return byID[0]
	}
	var byName []string
	for _, name := range sheetNames {
		if staff.StaffName != "" && strings.Contains(name, staff.StaffName) {
			byName = append(byName, name)
		}
	}
	if len(byName) == 1 {
		return byName[0]
	}
	if allowSingleFallback && len(sheetNames) == 1 {
		return sheetNames[0]
	}
	return ""
}

func detectMonthsBySheet(filePath string, sheetNames []string) ([]SheetJob, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("无法打开考勤工作簿：%w", err)
	}
	defer f.Close()

	if len(sheetNames) == 0 {
		sheetNames = f.GetSheetList()
	}
	monthSheets := map[string]map[string]bool{}
	for _, sheetName := range sheetNames {
		rows, err := f.GetRows(sheetName)
		if err != nil {
			continue
		}
		headerIndex := findAttendanceHeader(rows)
		if headerIndex < 0 {
			continue
		}
		headers := rows[headerIndex]
		dateCol := indexOf(headers, "考勤日期")
		if dateCol < 0 {
			continue
		}
		for _, row := range rows[headerIndex+1:] {
			date, ok := parseDate(rowCell(row, dateCol))
			if !ok {
				continue
			}
			month := fmtMonth(date)
			if monthSheets[month] == nil {
				monthSheets[month] = map[string]bool{}
			}
			monthSheets[month][sheetName] = true
		}
	}

	months := make([]string, 0, len(monthSheets))
	for month := range monthSheets {
		months = append(months, month)
	}
	sort.Strings(months)
	jobs := make([]SheetJob, 0, len(months))
	for _, month := range months {
		names := make([]string, 0, len(monthSheets[month]))
		for name := range monthSheets[month] {
			names = append(names, name)
		}
		sort.Strings(names)
		job := SheetJob{TargetMonth: month, SourceSheetNames: names}
		if len(names) == 1 {
			job.SheetName = names[0]
		}
		jobs = append(jobs, job)
	}
	return jobs, nil
}
