import type { GenerateResult, LogEntry, PreflightResult, RunRequest } from "./types";

type WailsWindow = Window & {
  go?: {
    main?: {
      App?: Record<string, (...args: unknown[]) => Promise<unknown>>;
    };
  };
  runtime?: {
    EventsOn?: (name: string, callback: (payload: unknown) => void) => void;
    WindowMinimise?: () => void;
    WindowToggleMaximise?: () => void;
    Quit?: () => void;
  };
};

const wailsWindow = window as WailsWindow;

function hasBackend() {
  return Boolean(wailsWindow.go?.main?.App);
}

async function callBackend<T>(method: string, ...args: unknown[]): Promise<T> {
  const fn = wailsWindow.go?.main?.App?.[method];
  if (!fn) {
    return mockCall<T>(method, ...args);
  }
  return (await fn(...args)) as T;
}

// 浏览器单独打开前端时提供模拟数据，方便没有 Wails 环境时先看界面。
async function mockCall<T>(method: string, ...args: unknown[]): Promise<T> {
  await new Promise((resolve) => window.setTimeout(resolve, 260));
  if (method === "SelectRulesFile") return "/Users/demo/规则设置.xlsx" as T;
  if (method === "SelectAttendanceWorkbook") return "/Users/demo/考勤总表.xlsx" as T;
  if (method === "SelectDirectory") {
    const title = String(args[0] || "");
    if (title.includes("输出")) return "/Users/demo/输出结果" as T;
    return "/Users/demo/考勤表" as T;
  }
  if (method === "Preflight") {
    return {
      staffCount: 3,
      monthCount: 2,
      projectCount: 8,
      attendanceFiles: 3,
      warnings: ["演示模式：当前前端未连接 Wails 后端。"],
      staff: [
        { staffId: "NT111", staffName: "张三", researchRatio: 0.65, projectCount: 3, sourceFile: "NT111_张三_考勤.xlsx", sheetName: "2024-05", monthCount: 1 },
        { staffId: "NT112", staffName: "李四", researchRatio: 0.7, projectCount: 2, sourceFile: "NT112_李四_考勤.xlsx", sheetName: "2024-05", monthCount: 1 },
        { staffId: "NT113", staffName: "王五", researchRatio: 0.6, projectCount: 3, sourceFile: "NT113_王五_考勤.xlsx", sheetName: "2024-06", monthCount: 1 },
      ],
    } as T;
  }
  if (method === "Generate") {
    return {
      outputFiles: ["/Users/demo/输出结果/NT111-张三-2024-05-工时明细表-V5.0-260706.xlsx"],
      summaries: [],
    } as T;
  }
  return undefined as T;
}

export const api = {
  hasBackend,
  selectRulesFile: () => callBackend<string>("SelectRulesFile"),
  selectAttendanceWorkbook: () => callBackend<string>("SelectAttendanceWorkbook"),
  selectDirectory: (title: string) => callBackend<string>("SelectDirectory", title),
  preflight: (request: RunRequest) => callBackend<PreflightResult>("Preflight", request),
  generate: (request: RunRequest) => callBackend<GenerateResult>("Generate", request),
  openDirectory: (dir: string) => callBackend<void>("OpenDirectory", dir),
  minimizeWindow: () => wailsWindow.runtime?.WindowMinimise?.(),
  toggleMaximizeWindow: () => wailsWindow.runtime?.WindowToggleMaximise?.(),
  closeWindow: () => wailsWindow.runtime?.Quit?.(),
  onLog: (callback: (entry: LogEntry) => void) => {
    wailsWindow.runtime?.EventsOn?.("run-log", (payload) => callback(payload as LogEntry));
  },
};
