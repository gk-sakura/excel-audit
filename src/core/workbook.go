package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/xuri/excelize/v2"
)

func writeStaffWorkbook(results []MonthResult, outputDir string) (string, error) {
	if len(results) == 0 {
		return "", fmt.Errorf("没有可写入的人员结果")
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Month < results[j].Month
	})
	first := results[0]
	finalRows := combineFinalRows(results)
	projectCostCenters := collectCostCenters(results)

	f := excelize.NewFile()
	resultSheet := "研发人员考勤表"
	validationSheet := "人员校验"
	defaultSheet := f.GetSheetName(0)
	if defaultSheet == "" {
		defaultSheet = "Sheet1"
	}
	_ = f.SetSheetName(defaultSheet, resultSheet)
	_, _ = f.NewSheet(validationSheet)

	if err := writeResultSheet(f, resultSheet, finalRows, projectCostCenters); err != nil {
		return "", err
	}
	if err := writeValidationSheet(f, validationSheet, results, finalRows); err != nil {
		return "", err
	}
	f.SetActiveSheet(0)

	months := make([]string, 0, len(results))
	for _, result := range results {
		if result.Month != "" {
			months = append(months, result.Month)
		}
	}
	monthPart := "all"
	if len(months) == 1 {
		monthPart = months[0]
	} else if len(months) > 1 {
		monthPart = months[0] + "至" + months[len(months)-1]
	}

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", err
	}
	fileName := fmt.Sprintf("%s-%s-%s-工时明细表-%s.xlsx", safeName(first.Staff.StaffID), safeName(first.Staff.StaffName), safeName(monthPart), OutputVersion)
	outputPath := filepath.Join(outputDir, fileName)
	if err := f.SaveAs(outputPath); err != nil {
		return "", fmt.Errorf("保存最终工作簿失败：%w", err)
	}
	return outputPath, nil
}

func combineFinalRows(results []MonthResult) []FinalRow {
	var rows []FinalRow
	for _, result := range results {
		rows = append(rows, result.FinalRows...)
	}
	sort.Slice(rows, func(i, j int) bool {
		if !sameDay(rows[i].Date, rows[j].Date) {
			return rows[i].Date.Before(rows[j].Date)
		}
		if rows[i].ProjectName != rows[j].ProjectName {
			return rows[i].ProjectName < rows[j].ProjectName
		}
		return rows[i].ProjectCode < rows[j].ProjectCode
	})
	return rows
}

func collectCostCenters(results []MonthResult) map[string]string {
	out := map[string]string{}
	for _, result := range results {
		for _, project := range result.ProjectRules {
			if project.Code != "" && project.CostCenter != "" {
				out[project.Code] = project.CostCenter
			}
		}
	}
	return out
}

func writeResultSheet(f *excelize.File, sheet string, rows []FinalRow, projectCostCenters map[string]string) error {
	headerStyle, bodyStyle, dateStyle, hourStyle := createCommonStyles(f)
	headers := []interface{}{"人员编号", "成本中心编号", "研发项目名称", "考勤日期", "出勤状态", "研发工时（h）"}
	if err := setRow(f, sheet, 1, headers); err != nil {
		return err
	}
	_ = f.SetCellStyle(sheet, "A1", "F1", headerStyle)

	for i, row := range rows {
		excelRow := i + 2
		costCenter := row.CostCenter
		if costCenter == "" {
			costCenter = projectCostCenters[row.ProjectCode]
		}
		projectName := row.ProjectName
		if row.ResearchHours <= 0 {
			projectName = ""
		}
		values := []interface{}{
			row.StaffID,
			costCenter,
			projectName,
			row.Date,
			attendanceStatusForTemplate(row.AttendanceStatus),
			roundHours(row.ResearchHours),
		}
		if err := setRow(f, sheet, excelRow, values); err != nil {
			return err
		}
		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", excelRow), fmt.Sprintf("F%d", excelRow), bodyStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("D%d", excelRow), fmt.Sprintf("D%d", excelRow), dateStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("F%d", excelRow), fmt.Sprintf("F%d", excelRow), hourStyle)
	}
	_ = f.SetColWidth(sheet, "A", "A", 16)
	_ = f.SetColWidth(sheet, "B", "B", 18)
	_ = f.SetColWidth(sheet, "C", "C", 34)
	_ = f.SetColWidth(sheet, "D", "D", 14)
	_ = f.SetColWidth(sheet, "E", "E", 12)
	_ = f.SetColWidth(sheet, "F", "F", 14)
	_ = f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	return nil
}

func writeValidationSheet(f *excelize.File, sheet string, results []MonthResult, finalRows []FinalRow) error {
	headerStyle, bodyStyle, _, hourStyle := createCommonStyles(f)
	titleStyle, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"1F4E79"}},
		Font: &excelize.Font{Bold: true, Color: "FFFFFF", Size: 15},
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
	})

	first := results[0].Staff
	_ = f.MergeCell(sheet, "A1", "I1")
	_ = f.SetCellValue(sheet, "A1", fmt.Sprintf("%s-%s-人员校验（%s）", first.StaffID, first.StaffName, OutputVersion))
	_ = f.SetCellStyle(sheet, "A1", "I1", titleStyle)
	_ = f.SetRowHeight(sheet, 1, 26)

	nextRow := 3
	for _, result := range results {
		nextRow = writeValidationBlock(f, sheet, nextRow, result, finalRows, headerStyle, bodyStyle, hourStyle)
	}
	_ = f.SetColWidth(sheet, "A", "A", 18)
	_ = f.SetColWidth(sheet, "B", "B", 16)
	_ = f.SetColWidth(sheet, "C", "C", 14)
	_ = f.SetColWidth(sheet, "D", "I", 16)
	_ = f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})
	return nil
}

func writeValidationBlock(f *excelize.File, sheet string, startRow int, result MonthResult, allRows []FinalRow, headerStyle, bodyStyle, hourStyle int) int {
	summary := result.Summary
	actual := sumResearchHoursForMonth(allRows, result.Month)
	diff := roundHours(actual - summary.ResearchTarget)
	checkResult := "通过"
	if abs(diff) > 0.1 {
		checkResult = "不通过"
	}

	_ = setRow(f, sheet, startRow, []interface{}{"人员编号", "姓名", "月份", "计入总工时", "目标研发占比", "目标研发工时", "实际研发工时", "差异", "结果"})
	_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", startRow), fmt.Sprintf("I%d", startRow), headerStyle)
	_ = setRow(f, sheet, startRow+1, []interface{}{
		summary.StaffID,
		summary.StaffName,
		summary.Month,
		summary.MonthlyTotal,
		summary.ResearchRatio,
		summary.ResearchTarget,
		actual,
		diff,
		checkResult,
	})
	_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", startRow+1), fmt.Sprintf("I%d", startRow+1), bodyStyle)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("D%d", startRow+1), fmt.Sprintf("H%d", startRow+1), hourStyle)
	percentFmt := "0.00%"
	percentStyle, _ := f.NewStyle(&excelize.Style{CustomNumFmt: &percentFmt})
	_ = f.SetCellStyle(sheet, fmt.Sprintf("E%d", startRow+1), fmt.Sprintf("E%d", startRow+1), percentStyle)

	projectStart := startRow + 3
	_ = setRow(f, sheet, projectStart, []interface{}{"人员编号", "姓名", "月份", "项目编号", "项目名称", "项目研发工时占比", "目标工时", "分配工时", "差异/结果"})
	_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", projectStart), fmt.Sprintf("I%d", projectStart), headerStyle)
	for i, project := range summary.ProjectRows {
		row := projectStart + 1 + i
		_ = setRow(f, sheet, row, []interface{}{
			project.StaffID,
			project.StaffName,
			project.Month,
			project.ProjectCode,
			project.ProjectName,
			project.ProjectShare,
			project.TargetHours,
			project.AllocatedHours,
			fmt.Sprintf("%.2f / %s", project.DiffHours, project.Result),
		})
		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("I%d", row), bodyStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("F%d", row), percentStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("G%d", row), fmt.Sprintf("H%d", row), hourStyle)
	}
	return projectStart + len(summary.ProjectRows) + 3
}

func createCommonStyles(f *excelize.File) (int, int, int, int) {
	header, _ := f.NewStyle(&excelize.Style{
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"D9EAF7"}},
		Font: &excelize.Font{Bold: true, Color: "17365D"},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: thinBorders(),
	})
	body, _ := f.NewStyle(&excelize.Style{
		Alignment: &excelize.Alignment{
			Horizontal: "left",
			Vertical:   "center",
		},
		Border: thinBorders(),
	})
	dateFmt := "yyyy-mm-dd"
	dateStyle, _ := f.NewStyle(&excelize.Style{CustomNumFmt: &dateFmt, Border: thinBorders()})
	hourFmt := "0.0#"
	hourStyle, _ := f.NewStyle(&excelize.Style{CustomNumFmt: &hourFmt, Border: thinBorders()})
	return header, body, dateStyle, hourStyle
}

func thinBorders() []excelize.Border {
	return []excelize.Border{
		{Type: "left", Color: "D9E2EC", Style: 1},
		{Type: "right", Color: "D9E2EC", Style: 1},
		{Type: "top", Color: "D9E2EC", Style: 1},
		{Type: "bottom", Color: "D9E2EC", Style: 1},
	}
}

func setRow(f *excelize.File, sheet string, row int, values []interface{}) error {
	cell, err := excelize.CoordinatesToCellName(1, row)
	if err != nil {
		return err
	}
	return f.SetSheetRow(sheet, cell, &values)
}

func sumResearchHoursForMonth(rows []FinalRow, month string) float64 {
	total := 0.0
	for _, row := range rows {
		if fmtMonth(row.Date) == month {
			total += row.ResearchHours
		}
	}
	return roundHours(total)
}

func sameDay(a, b time.Time) bool {
	return fmtDate(a) == fmtDate(b)
}
