package main

import (
	"context"
	"os/exec"
	"runtime"

	"excel-audit/src/core"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App 是前端可以调用的 Wails 后端对象。
type App struct {
	ctx context.Context
}

func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// SelectRulesFile 打开系统文件选择器，只允许用户选择 xlsx 规则表。
func (a *App) SelectRulesFile() (string, error) {
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "选择规则设置.xlsx",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
}

// SelectAttendanceWorkbook 打开考勤工作簿选择器，适合“一个工作簿多工作表/多月份表”的数据源。
func (a *App) SelectAttendanceWorkbook() (string, error) {
	return wailsruntime.OpenFileDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: "选择考勤工作簿",
		Filters: []wailsruntime.FileFilter{
			{DisplayName: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
}

// SelectDirectory 根据用途打开目录选择器。
func (a *App) SelectDirectory(title string) (string, error) {
	return wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title: title,
	})
}

// Preflight 只做识别和校验，不生成最终 Excel，方便用户先发现规则问题。
func (a *App) Preflight(req core.RunRequest) (*core.PreflightResult, error) {
	return core.Preflight(req)
}

// Generate 执行完整生成，并把关键进度通过 Wails 事件推给前端日志面板。
func (a *App) Generate(req core.RunRequest) (*core.GenerateResult, error) {
	logger := func(entry core.LogEntry) {
		wailsruntime.EventsEmit(a.ctx, "run-log", entry)
	}
	return core.Generate(req, logger)
}

// OpenDirectory 用系统默认文件管理器打开输出目录。
func (a *App) OpenDirectory(dir string) error {
	if dir == "" {
		return nil
	}
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	return cmd.Start()
}
