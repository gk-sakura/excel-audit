export type RunRequest = {
  rulesPath: string;
  attendanceSourceMode: "folder" | "workbook";
  attendanceDir: string;
  attendanceWorkbook: string;
  outputDir: string;
};

export type LogEntry = {
  time: string;
  level: "info" | "success" | "warning" | "error" | string;
  message: string;
};

export type PreflightStaffItem = {
  staffId: string;
  staffName: string;
  researchRatio: number;
  projectCount: number;
  sourceFile: string;
  sheetName: string;
  monthCount: number;
};

export type PreflightResult = {
  staffCount: number;
  monthCount: number;
  projectCount: number;
  attendanceFiles: number;
  warnings: string[];
  staff: PreflightStaffItem[];
};

export type MonthSummary = {
  staffId: string;
  staffName: string;
  month: string;
  monthlyTotal: number;
  researchRatio: number;
  researchTarget: number;
  allocatedTotal: number;
  workingDays: number;
  leaveDays: number;
};

export type GenerateResult = {
  outputFiles: string[];
  summaries: MonthSummary[];
};
