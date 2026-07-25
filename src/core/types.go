package core

import "time"

const OutputVersion = "V5.0-260706"

type RunRequest struct {
	RulesPath            string `json:"rulesPath"`
	AttendanceSourceMode string `json:"attendanceSourceMode"`
	AttendanceDir        string `json:"attendanceDir"`
	AttendanceWorkbook   string `json:"attendanceWorkbook"`
	OutputDir            string `json:"outputDir"`
}

type LogEntry struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Message string `json:"message"`
}

type PreflightResult struct {
	StaffCount      int                  `json:"staffCount"`
	MonthCount      int                  `json:"monthCount"`
	ProjectCount    int                  `json:"projectCount"`
	AttendanceFiles int                  `json:"attendanceFiles"`
	Warnings        []string             `json:"warnings"`
	Staff           []PreflightStaffItem `json:"staff"`
	Sources         []SourceResolution   `json:"sources"`
}

type PreflightStaffItem struct {
	StaffID       string  `json:"staffId"`
	StaffName     string  `json:"staffName"`
	ResearchRatio float64 `json:"researchRatio"`
	ProjectCount  int     `json:"projectCount"`
	SourceFile    string  `json:"sourceFile"`
	SheetName     string  `json:"sheetName"`
	MonthCount    int     `json:"monthCount"`
}

type GenerateResult struct {
	OutputFiles []string       `json:"outputFiles"`
	Summaries   []MonthSummary `json:"summaries"`
}

type MonthSummary struct {
	StaffID        string              `json:"staffId"`
	StaffName      string              `json:"staffName"`
	Month          string              `json:"month"`
	MonthlyTotal   float64             `json:"monthlyTotal"`
	ResearchRatio  float64             `json:"researchRatio"`
	ResearchTarget float64             `json:"researchTarget"`
	AllocatedTotal float64             `json:"allocatedTotal"`
	WorkingDays    int                 `json:"workingDays"`
	LeaveDays      int                 `json:"leaveDays"`
	ProjectRows    []ProjectValidation `json:"projectRows"`
}

type GlobalConfig struct {
	AttendanceScope        string
	SingleAttendanceMode   string
	MultiAttendanceMode    string
	MultiWorkbookName      string
	HourPrecision          float64
	PreferredHourIncrement float64
	MinProjectDayHours     float64
	MinProjectsPerDay      int
	MaxProjectsPerDay      int
	ProjectShuffleStep     int
	NormalStandardHours    float64
	OutputFileSuffix       string
	DayMixRules            DayMixRules
	AttendanceRules        AttendanceRules
}

type DayMixRules struct {
	FullResearchWorkingDayRatio    float64
	FullNonResearchWorkingDayRatio float64
	FineTuningDayMin               int
	FineTuningDayMax               int
}

type AttendanceRules struct {
	WorkStatusText       string
	LeaveStatusText      string
	MarkNoPunchAsLeave   bool
	MarkLeaveRemarkLeave bool
	LeaveKeywords        []string
	StatutoryHolidays    []string
}

type StaffRule struct {
	StaffID                        string
	StaffKey                       string
	StaffName                      string
	ResearchRatio                  float64
	AttendanceFileName             string
	AttendanceSheetName            string
	MinProjectsPerResearchDay      int
	MaxProjectsPerResearchDay      int
	MinProjectDayHours             float64
	FullResearchWorkingDayRatio    float64
	FullNonResearchWorkingDayRatio float64
	FineTuningDayMin               int
	FineTuningDayMax               int
	ProjectShuffleStep             int
	DailyHourVariationFactors      []float64
}

type ProjectRule struct {
	Code          string  `json:"code"`
	Name          string  `json:"name"`
	CostCenter    string  `json:"costCenter"`
	ResearchShare float64 `json:"researchShare"`
	TotalRatio    float64 `json:"totalRatio"`
}

type RulesBundle struct {
	Global   GlobalConfig
	Staff    []StaffRule
	Projects map[string][]ProjectRule
}

type AttendanceFile struct {
	Name     string
	FullPath string
	ModTime  time.Time
}

type SheetJob struct {
	SheetName        string   `json:"sheetName"`
	SourceSheetNames []string `json:"sourceSheetNames"`
	TargetMonth      string   `json:"targetMonth"`
}

type SourceResolution struct {
	StaffID     string     `json:"staffId"`
	StaffKey    string     `json:"staffKey"`
	FileName    string     `json:"fileName"`
	SourceFile  string     `json:"sourceFile"`
	SheetName   string     `json:"sheetName"`
	MonthlyJobs []SheetJob `json:"monthlyJobs"`
}

type AttendanceDay struct {
	StaffID          string
	StaffName        string
	Date             time.Time
	DateText         string
	Month            string
	OriginalStatus   string
	AttendanceStatus string
	Reason           string
	Shift            string
	FirstPunch       string
	LastPunch        string
	WorkHours        float64
	StandardHours    float64
	OriginalHours    float64
	PaidLeave        float64
	UnpaidLeave      float64
	Absence          float64
	Dept             string
	Remark           string
	PunchData        string
	SourceSheet      string
	SourceOrder      int
}

type FinalRow struct {
	StaffID          string
	StaffName        string
	ProjectCode      string
	ProjectName      string
	CostCenter       string
	Date             time.Time
	AttendanceStatus string
	ResearchHours    float64
	DayWorkHours     float64
}

type ProjectValidation struct {
	StaffID        string  `json:"staffId"`
	StaffName      string  `json:"staffName"`
	Month          string  `json:"month"`
	ProjectCode    string  `json:"projectCode"`
	ProjectName    string  `json:"projectName"`
	ProjectShare   float64 `json:"projectShare"`
	TargetHours    float64 `json:"targetHours"`
	AllocatedHours float64 `json:"allocatedHours"`
	DiffHours      float64 `json:"diffHours"`
	Result         string  `json:"result"`
}

type MonthResult struct {
	Staff        StaffRule
	Month        string
	FinalRows    []FinalRow
	Summary      MonthSummary
	ProjectRules []ProjectRule
}
