# 文件作用说明

## 根目录

- `go.mod`：Go 模块和后端依赖声明，主要依赖 Wails 和 Excelize。
- `main.go`：Wails 桌面应用入口，负责嵌入前端产物、启动无边框窗口，并让前端自绘窗口控制按钮。
- `app.go`：暴露给前端调用的后端 API，包括规则表选择、考勤工作簿选择、目录选择、预检、生成和打开目录。
- `wails.json`：Wails 项目配置，定义应用名称、前端构建命令和输出文件名。
- `.gitignore`：忽略构建产物、依赖目录、系统文件和本地生成的 Excel 文件。
- `README.md`：项目总体说明、开发环境、运行和打包命令。

## `build`

- `build/appicon.png`：Wails 默认应用图标源文件，后续可以替换为正式图标。
- `build/darwin/Info.plist`：macOS 应用包元信息模板。
- `build/windows/icon.ico`：Windows 可执行文件和安装器图标。
- `build/windows/info.json`：Windows 版本信息配置。
- `build/windows/wails.exe.manifest`：Windows 应用清单，用于声明运行时行为。
- `build/windows/installer/project.nsi`：NSIS 安装包脚本，Windows 安装器由它生成。
- `build/windows/installer/wails_tools.nsh`：Wails 提供的 NSIS 辅助脚本。
- `build/bin`：本地构建产物目录，包含 `.exe`、安装包和 `.app`，不纳入版本管理。
- `build/bin/go.mod`：构建产物目录的隔离模块文件，避免二次打包 macOS `.app` 时 Go 扫描已生成的中文路径应用包。

## `src/core`

- `types.go`：核心业务类型定义，包括规则、考勤数据源模式、考勤日、输出行、预检结果和生成结果。
- `helpers.go`：通用工具函数，包括中文规则值解析、比例/数值转换、日期时间解析、工时四舍五入和状态转换。
- `rules.go`：读取 `规则设置.xlsx`，解析 `全局设置`、`人员规则`、`人员项目匹配`，并校验项目研发工时占比。
- `sources.go`：根据界面选择读取考勤文件夹或单个考勤工作簿，按人员编号/姓名匹配考勤文件或工作表，并识别多月份工作表。
- `attendance.go`：读取原始考勤 Excel，识别字段、计算计入总工时、判断出勤/休假状态，并按日期去重。
- `allocation.go`：根据人员研发占比和项目研发工时占比分配每日/每项目研发工时。
- `workbook.go`：生成最终 Excel 工作簿，写入 `研发人员考勤表` 和 `人员校验`。
- `service.go`：连接完整业务流程，提供预检和生成两个入口。

## `frontend`

- `frontend/package.json`：前端依赖和脚本，使用 React、TypeScript 和 Vite。
- `frontend/package-lock.json`：前端依赖锁定文件，用于保证不同机器安装到一致版本。
- `frontend/index.html`：前端 HTML 入口。
- `frontend/vite.config.ts`：Vite 配置，包含开发端口和应用版本常量。
- `frontend/tsconfig.json`：TypeScript 编译配置。
- `frontend/dist/.gitkeep`：保留空的构建目录，避免 Go embed 在首次构建前找不到目录。

## `frontend/src`

- `main.tsx`：React 挂载入口。
- `App.tsx`：主界面和交互流程，包括窗口控制按钮、规则说明、考勤源模式切换、预检、生成、失败提示、日志和输出列表。
- `types.ts`：前端使用的数据类型，与 Go 后端 JSON 字段对应。
- `wails.ts`：封装前端调用 Wails 后端和窗口控制的方法，并提供浏览器演示模式。
- `icons.tsx`：轻量 SVG 图标组件，避免引入额外图标依赖以控制包体积。
- `styles.css`：应用界面样式，采用轻量、克制的内部工具风格。
- `env.d.ts`：声明 Vite 注入的应用版本常量。
