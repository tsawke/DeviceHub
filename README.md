[English](README.en.md)

# DeviceHub

个人设备任务中枢。通过一个 Web 控制台管理桌面 Worker 与已有 SSH 设备，提交 Python / Shell 任务，追踪日志并收集结果。第一阶段面向个人可信设备，默认仅在本机开放服务。

## 开始使用

在项目根目录打开 PowerShell 7，安装前端依赖并启动服务。

```powershell
npm --prefix web ci
./scripts/Start.ps1 -Build
```

打开 http://127.0.0.1:8787，在同一台主机读取 `data/hub/admin.token` 并登录。首次启动自动生成随机访问令牌，并启动独立本机 Worker。另开终端可执行 `Get-Content ./data/hub/admin.token`。控制台的“创建任务”已提供一个会真实执行并产生 `result.json` 的 Python 示例。

Go 工具链和缓存保存在本项目 `work/` 中。如已有 Go 1.26+，也可自行运行 `npm --prefix web run build` 与 `go build ./cmd/devicehub`。构建顺序必须是前端先于 Go 嵌入。

完整说明见 [快速开始](docs/QUICKSTART.md)、[架构](docs/ARCHITECTURE.md)、[功能边界与后续计划](docs/ROADMAP.md)、[版本日志](CHANGELOG.md) 和 [迭代记录](docs/iterations/2026-11-10-v0.1.0.md)。

## 第一版能力

真实本机与远端 Worker 执行、一次性设备接入令牌、按运行环境和资源条件匹配、每设备串行队列、日志增量同步、取消进程树、执行次数与历史日志、结果文件收集及下载。Hub 重启后将活动任务暂记为待确认，独立 Worker 可继续执行并重连上报。

已有 POSIX SSH 设备可复用 Hub 主机上的密钥和别名执行脚本。SSH 路径保留严格主机密钥校验；第一版收集日志，结果文件收集需使用 Worker。SSH 断线后的远端进程状态需检查，系统不会自动重试未知执行。

AI 工作台支持配置真实模型接口，生成结构化候选计划或基于所选任务分析错误。生成的计划需要进入创建页审阅后提交。未配置时保持明确的未配置状态。原生 iPad Worker、自动跨架构适配与正确性验证、容器、资源硬限制、检查点恢复和屏幕控制列入后续版本。

## 构建与验证

```powershell
./scripts/Test.ps1
./scripts/Build.ps1 -AllPlatforms
```

构建输出在 `releases/current/`，测试与中间文件在 `work/`，用户数据在 `data/`，均不加入 Git。跨平台构建通过只说明可编译，实机验证情况记录在迭代日志。

## 信任与访问

Worker 执行的是用户授权的程序，独立工作目录用于组织任务，不能作为运行不可信代码的安全沙箱。首版不提供多用户隔离。通过其他设备访问前，应配置 HTTPS 反向代理或可信专网，并妥善保管访问令牌、Worker 身份文件与任务数据。没有请求或执行任何已有远端设备的安装与登录操作。

## 许可证

DeviceHub 采用 [MIT 许可证](LICENSE)。
