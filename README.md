# 研发工时自动化工具

这是基于 **Wails + Go + Excelize + React** 的桌面版研发工时 Excel 自动化工具。

目标是替代原 BAT 免安装版，同时尽量减小最终 Windows 安装包体积。核心变化是：不再内置 Node runtime，也不使用 Electron。

## 当前能力

- 读取 `规则设置.xlsx` 中的 `全局设置`、`人员规则`、`人员项目匹配`。
- 规则表沿用原 BAT 版的 `规则设置.xlsx` 结构，界面中会提示当前读取的三张表。
- 考勤数据源支持两种方式：扫描 `考勤表` 文件夹中的 `.xlsx`，或直接选择单个考勤工作簿。
- 支持单人考勤、多人多工作簿、多人单工作簿多工作表、单人多月份表。
- 按现有 V5 口径识别考勤字段。
- 研发工时口径优先使用实际出勤字段，其次打卡时间，再其次原表总出勤工时；不把 `应出勤时数` 计入总工时。
- 每个人输出一个最终工作簿，包含 `研发人员考勤表` 和 `人员校验` 两张表。
- 运行日志会显示预检/生成过程、最终输出文件；生成失败时会在日志和输出区直接显示失败原因。
- Windows 版使用应用内窗口按钮，支持最小化、最大化/还原和关闭。

## Mac 开发环境

需要安装：

```bash
brew install go node nsis
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails doctor
```

如果只运行前端界面预览：

```bash
cd frontend
npm install
npm run dev
```

## 本地运行桌面应用

```bash
wails dev
```

## 打包 Windows 版本

在 Mac 上可以先交叉打包：

```bash
wails build -platform windows/amd64 -nsis
```

建议最后在 Windows 真机或虚拟机上验收一次，重点检查 WebView2、中文路径、Excel 输出和安装器行为。

## 文件说明

见 [docs/FILE_MAP.md](docs/FILE_MAP.md)。
