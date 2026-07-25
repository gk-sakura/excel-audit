import { useEffect, useMemo, useState } from "react";
import { api } from "./wails";
import type { GenerateResult, LogEntry, PreflightResult, RunRequest } from "./types";
import { CheckIcon, CloseIcon, FileIcon, FolderIcon, MaximizeIcon, MinimizeIcon, PlayIcon, WarningIcon, ZapIcon } from "./icons";

const initialPaths: RunRequest = {
  rulesPath: "",
  attendanceSourceMode: "folder",
  attendanceDir: "",
  attendanceWorkbook: "",
  outputDir: "",
};

function App() {
  const [paths, setPaths] = useState<RunRequest>(initialPaths);
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [preflight, setPreflight] = useState<PreflightResult | null>(null);
  const [result, setResult] = useState<GenerateResult | null>(null);
  const [failureReason, setFailureReason] = useState("");
  const [busy, setBusy] = useState(false);
  const [activeStep, setActiveStep] = useState(1);

  useEffect(() => {
    api.onLog((entry) => {
      setLogs((items) => [...items, entry].slice(-200));
    });
  }, []);

  const selectedAttendanceSource = paths.attendanceSourceMode === "folder" ? paths.attendanceDir : paths.attendanceWorkbook;
  const canRun = useMemo(() => Boolean(paths.rulesPath && selectedAttendanceSource && paths.outputDir), [paths.rulesPath, paths.outputDir, selectedAttendanceSource]);

  async function chooseRules() {
    const selected = await api.selectRulesFile();
    if (selected) setPaths((current) => ({ ...current, rulesPath: selected }));
  }

  async function chooseAttendanceDir() {
    const selected = await api.selectDirectory("选择考勤表文件夹");
    if (selected) setPaths((current) => ({ ...current, attendanceDir: selected }));
  }

  async function chooseAttendanceWorkbook() {
    const selected = await api.selectAttendanceWorkbook();
    if (selected) setPaths((current) => ({ ...current, attendanceWorkbook: selected }));
  }

  async function chooseOutputDir() {
    const selected = await api.selectDirectory("选择输出目录");
    if (selected) setPaths((current) => ({ ...current, outputDir: selected }));
  }

  async function runPreflight() {
    if (!canRun) return;
    setBusy(true);
    setActiveStep(2);
    setFailureReason("");
    appendLog("info", "开始预检，读取规则表和考勤文件。");
    try {
      const value = await api.preflight(paths);
      setPreflight(value);
      appendLog("success", `预检完成：${value.staffCount} 名员工，${value.monthCount} 个月份，${value.projectCount} 个项目。`);
      if (value.warnings.length > 0) {
        value.warnings.forEach((warning) => appendLog("warning", warning));
      }
    } catch (error) {
      const reason = errorMessage(error);
      setFailureReason(`预检失败：${reason}`);
      appendLog("error", `预检失败：${reason}`);
    } finally {
      setBusy(false);
    }
  }

  async function runGenerate() {
    if (!canRun) return;
    setBusy(true);
    setActiveStep(3);
    setResult(null);
    setFailureReason("");
    appendLog("info", "开始生成最终工时明细表。");
    try {
      const value = await api.generate(paths);
      setResult(value);
      appendLog("success", `生成完成：${value.outputFiles.length} 个输出文件。`);
      value.outputFiles.forEach((file) => appendLog("success", `输出文件：${basename(file)}`));
    } catch (error) {
      const reason = errorMessage(error);
      setFailureReason(`生成失败：${reason}`);
      appendLog("error", `生成失败：${reason}`);
    } finally {
      setBusy(false);
    }
  }

  function appendLog(level: LogEntry["level"], message: string) {
    const time = new Date().toLocaleTimeString("zh-CN", { hour12: false });
    setLogs((items) => [...items, { time, level, message }].slice(-200));
  }

  return (
    <main className="app-root">
      <header className="app-titlebar">
        <div className="titlebar-brand">
          <span className="titlebar-mark">工</span>
          <span>研发工时自动化工具</span>
        </div>
        <WindowControls />
      </header>

      <div className="app-body">
        <aside className="sidebar">
          <div className="brand">
            <div className="brand-mark">工</div>
            <div className="brand-copy">
              <h1>研发工时自动化工具</h1>
              <p>{api.hasBackend() ? "桌面应用" : "前端演示模式"}</p>
            </div>
          </div>
          <StepNav active={activeStep} />
          <div className="sidebar-footer">
            <div className="footer-status">
              <span className="status-dot" />
              <span>就绪</span>
            </div>
            <small>版本 {__APP_VERSION__}</small>
          </div>
        </aside>

        <section className="workspace">
          <header className="topbar">
            <div>
              <h2>生成工时明细表</h2>
              <p>选择规则表、考勤数据源和输出目录后，先预检再生成。</p>
            </div>
            <div className="topbar-actions">
              <button className="ghost-button" onClick={() => api.openDirectory(paths.outputDir)} disabled={!paths.outputDir}>
                <FolderIcon />
                打开输出目录
              </button>
            </div>
          </header>

          <section className="file-panel">
            <PathRow testId="rules-path" icon={<FileIcon />} label="规则设置.xlsx" value={paths.rulesPath} placeholder="请选择规则设置.xlsx" onBrowse={chooseRules} browseText="选择文件" />
            <div className="form-note">
              <span>规则说明</span>
              <p>沿用原 BAT 版的 <strong>规则设置.xlsx</strong> 结构，读取 <strong>全局设置</strong>、<strong>人员规则</strong>、<strong>人员项目匹配</strong> 三张表。</p>
            </div>
            <SourceModeControl value={paths.attendanceSourceMode} onChange={(value) => setPaths((current) => ({ ...current, attendanceSourceMode: value }))} />
            {paths.attendanceSourceMode === "folder" ? (
              <PathRow testId="attendance-folder" icon={<FolderIcon />} label="考勤表文件夹" value={paths.attendanceDir} placeholder="请选择考勤表文件夹" onBrowse={chooseAttendanceDir} browseText="选择文件夹" />
            ) : (
              <PathRow testId="attendance-workbook" icon={<FileIcon />} label="考勤工作簿" value={paths.attendanceWorkbook} placeholder="请选择考勤工作簿.xlsx" onBrowse={chooseAttendanceWorkbook} browseText="选择文件" />
            )}
            <PathRow testId="output-dir" icon={<FolderIcon />} label="输出目录" value={paths.outputDir} placeholder="请选择输出目录" onBrowse={chooseOutputDir} browseText="选择文件夹" />
            <div className="action-row">
              <button className="secondary-button" onClick={runPreflight} disabled={!canRun || busy}>
                <PlayIcon />
                开始预检
              </button>
              <button className="primary-button" onClick={runGenerate} disabled={!canRun || busy}>
                <ZapIcon />
                一键生成
              </button>
            </div>
          </section>

          <section className="middle-grid">
            <PreflightPanel data={preflight} />
            <LogPanel logs={logs} failureReason={failureReason} onClear={() => setLogs([])} />
          </section>

          <OutputPanel result={result} outputDir={paths.outputDir} failureReason={failureReason} />
        </section>
      </div>
    </main>
  );
}

function WindowControls() {
  return (
    <div className="window-controls" aria-label="窗口控制">
      <button className="window-button" type="button" aria-label="最小化" title="最小化" onClick={api.minimizeWindow}>
        <MinimizeIcon size={16} />
      </button>
      <button className="window-button" type="button" aria-label="最大化" title="最大化" onClick={api.toggleMaximizeWindow}>
        <MaximizeIcon size={16} />
      </button>
      <button className="window-button close" type="button" aria-label="关闭" title="关闭" onClick={api.closeWindow}>
        <CloseIcon size={16} />
      </button>
    </div>
  );
}

function StepNav({ active }: { active: number }) {
  return (
    <nav className="steps" aria-label="处理步骤">
      {["选择文件", "预检识别", "生成结果"].map((label, index) => {
        const step = index + 1;
        return (
          <div key={label} className={`step ${active === step ? "active" : ""}`}>
            <span>{step}</span>
            <strong>{label}</strong>
          </div>
        );
      })}
    </nav>
  );
}

function PathRow(props: { testId: string; icon: React.ReactNode; label: string; value: string; placeholder: string; browseText: string; onBrowse: () => void }) {
  return (
    <div className="path-row" data-testid={props.testId}>
      <div className="path-icon">{props.icon}</div>
      <label>{props.label}</label>
      <div className={`path-value ${props.value ? "" : "empty"}`}>{props.value || props.placeholder}</div>
      <button className="browse-button" data-testid={`${props.testId}-browse`} onClick={props.onBrowse}>{props.browseText}</button>
    </div>
  );
}

function SourceModeControl({ value, onChange }: { value: RunRequest["attendanceSourceMode"]; onChange: (value: RunRequest["attendanceSourceMode"]) => void }) {
  return (
    <div className="source-mode-row">
      <span>考勤数据源</span>
      <div className="segmented-control" role="group" aria-label="考勤数据源类型">
        <button className={value === "folder" ? "selected" : ""} type="button" onClick={() => onChange("folder")}>文件夹</button>
        <button className={value === "workbook" ? "selected" : ""} type="button" onClick={() => onChange("workbook")}>工作簿</button>
      </div>
      <p>{value === "folder" ? "适合每人一个考勤文件的场景。" : "适合一个 Excel 内含多张人员表或多张月份表的场景。"}</p>
    </div>
  );
}

function PreflightPanel({ data }: { data: PreflightResult | null }) {
  return (
    <section className="panel">
      <div className="panel-title">
        <h3>识别结果</h3>
        {data ? <span className="success-label"><CheckIcon size={16} />预检完成</span> : <span className="muted-label">待预检</span>}
      </div>
      <div className="metric-row">
        <Metric label="员工" value={data?.staffCount ?? 0} />
        <Metric label="月份" value={data?.monthCount ?? 0} />
        <Metric label="项目" value={data?.projectCount ?? 0} />
        <Metric label="考勤文件" value={data?.attendanceFiles ?? 0} />
      </div>
      <div className="table-wrap">
        <table>
          <thead>
            <tr>
              <th>人员编号</th>
              <th>姓名</th>
              <th>研发占比</th>
              <th>项目数</th>
              <th>来源</th>
            </tr>
          </thead>
          <tbody>
            {(data?.staff ?? []).map((item) => (
              <tr key={item.staffId}>
                <td>{item.staffId}</td>
                <td>{item.staffName}</td>
                <td>{percent(item.researchRatio)}</td>
                <td>{item.projectCount}</td>
                <td title={item.sourceFile}>{item.sourceFile || "-"}</td>
              </tr>
            ))}
            {!data && (
              <tr>
                <td colSpan={5} className="empty-cell">预检后显示人员、月份、项目和文件匹配结果。</td>
              </tr>
            )}
          </tbody>
        </table>
      </div>
      {data?.warnings?.length ? (
        <div className="warning-strip">
          <WarningIcon size={16} />
          发现 {data.warnings.length} 条提示，请在生成前确认。
        </div>
      ) : null}
    </section>
  );
}

function Metric({ label, value }: { label: string; value: number }) {
  return (
    <div className="metric">
      <span>{label}</span>
      <strong>{value}</strong>
    </div>
  );
}

function LogPanel({ logs, failureReason, onClear }: { logs: LogEntry[]; failureReason: string; onClear: () => void }) {
  return (
    <section className="panel log-panel">
      <div className="panel-title">
        <h3>运行日志</h3>
        <button className="text-button" onClick={onClear}>清空日志</button>
      </div>
      {failureReason ? (
        <div className="failure-banner">
          <WarningIcon size={16} />
          {failureReason}
        </div>
      ) : null}
      <div className="logs">
        {logs.length === 0 ? <p className="empty-log">日志会实时显示预检和生成过程；生成成功会列出输出文件，生成失败会直接显示原因。</p> : null}
        {logs.map((log, index) => (
          <div className={`log-line ${log.level}`} key={`${log.time}-${index}`}>
            <span>{log.time}</span>
            <p>{log.message}</p>
          </div>
        ))}
      </div>
    </section>
  );
}

function OutputPanel({ result, outputDir, failureReason }: { result: GenerateResult | null; outputDir: string; failureReason: string }) {
  const files = result?.outputFiles ?? [];
  const statusText = failureReason ? "生成失败" : files.length ? `${files.length} 个文件` : "待生成";
  return (
    <section className="panel output-panel">
      <div className="panel-title">
        <h3>输出文件</h3>
        <span className={failureReason ? "error-label" : "muted-label"}>{statusText}</span>
      </div>
      <div className="table-wrap">
        <table>
          <thead>
            <tr>
              <th>文件名</th>
              <th>状态</th>
              <th>保存位置</th>
            </tr>
          </thead>
          <tbody>
            {files.map((file) => (
              <tr key={file}>
                <td>{basename(file)}</td>
                <td><span className="status-pill">已生成</span></td>
                <td title={file}>{outputDir || dirname(file)}</td>
              </tr>
            ))}
            {files.length === 0 ? (
              <tr>
                <td colSpan={3} className={failureReason ? "error-cell" : "empty-cell"}>
                  {failureReason || "生成完成后会显示每个人的最终工时明细表；如果生成失败，此处会直接显示失败原因。"}
                </td>
              </tr>
            ) : null}
          </tbody>
        </table>
      </div>
    </section>
  );
}

function percent(value: number) {
  return `${(value * 100).toFixed(2)}%`;
}

function basename(path: string) {
  return path.split(/[\\/]/).filter(Boolean).pop() || path;
}

function dirname(path: string) {
  const parts = path.split(/[\\/]/).filter(Boolean);
  parts.pop();
  return parts.join("/");
}

function errorMessage(error: unknown) {
  if (error instanceof Error) return error.message;
  return String(error);
}

export default App;
