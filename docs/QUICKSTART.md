# 快速开始

## 本机运行

以下命令从项目根目录开始执行。Windows 需要 PowerShell 7、Node.js 22+、npm；Python 任务需要系统中实际可用的 Python。项目脚本按已记录的 SHA-256 校验 Go 1.27.3 官方压缩包，并将工具链安装到 `work/tools/go`。Go 依赖要求 1.26 或更新版本。

```powershell
Set-Location ./web
npm ci
Set-Location ..
./scripts/Start.ps1 -Build
```

浏览器打开 `http://127.0.0.1:8787`。在另一个终端执行 `Get-Content ./data/hub/admin.token`，把令牌粘贴到登录页。可用已有令牌时，`./scripts/Start.ps1 -ShowToken` 也会先显示令牌再启动。

控制台选择“创建任务”，保留 Python 示例并提交。成功后打开“结果文件”，下载 `result.json`。Python 与 Shell 任务均在 Worker 的独立执行目录运行，使用 Worker 启动时继承的系统环境。依赖应提前安装在启动 Worker 的环境中。首版不自动上传本地项目目录或安装任意依赖。

## 接入另一台电脑

先运行 `./scripts/Build.ps1 -AllPlatforms`。将相应程序复制到目标设备。控制台“设备 → 接入设备 → 独立 Worker”生成一次性接入令牌。令牌有效期为 24 小时；使用一次后失效。

Windows 目标在 PowerShell 7 中运行：

```powershell
$env:DEVICEHUB_ENROLLMENT_TOKEN='<控制台生成的一次性令牌>'
./devicehub.exe worker --hub https://hub.example.com --name 我的电脑 --data ./devicehub-data
```

Linux 或 macOS 目标运行：

```sh
chmod +x ./devicehub
export DEVICEHUB_ENROLLMENT_TOKEN='<控制台生成的一次性令牌>'
./devicehub worker --hub https://hub.example.com --name my-device --data ./devicehub-data
```

上述域名仅为配置示例。Hub 默认仅监听本机；跨设备使用应由用户配置可信网络及 HTTPS 入口。可信局域网测试可以显式设置 Hub 的 `--listen 0.0.0.0:8787`，并在 Worker 加 `--allow-insecure-http`；此选项不提供传输加密，不应在不可信网络使用。首次接入后保留 `identity.json`，重启 Worker 可省略一次性令牌。系统服务安装尚未自动化，Worker 需保持运行。

每设备同时执行一个任务。暂停接收只阻止新任务，当前任务继续执行。Hub 中断时 Worker 保留本地日志并重试连接；恢复后核对原任务和执行次数。Worker 本身重启时，将原执行上报为中断，不自动重跑。退出 Hub 后，本机 Worker 仍在运行；停止它需在任务管理器或终端中根据命令行中的数据目录识别对应进程。

## 已有 SSH 设备

在 Hub 主机先独立验证目标的密钥登录和 `known_hosts` 记录。控制台添加 SSH 别名或主机名，然后点击“测试连接”。支持远端 `sh` 和指定的 Python 命令。第一版仅支持 POSIX 远端。

SSH 任务的“收集结果文件”必须留空。工作位置为远端用户的 `$HOME/.devicehub/runs/<task-id>/<attempt>/`。任务日志返回 Hub。连接中断或超时不保证远端程序退出，需检查后再手动重试。对可靠执行、取消与结果收集有要求的设备优先安装 Worker。

## 可选 AI 接入

AI 的全称是 Artificial Intelligence，人工智能；API 的全称是 Application Programming Interface，应用程序编程接口。配置以下变量后启动 Hub：

```powershell
$env:DEVICEHUB_AI_API_KEY='<你的密钥>'
$env:DEVICEHUB_AI_MODEL='<账户中实际可用的模型名>'
$env:DEVICEHUB_AI_BASE_URL='https://api.openai.com/v1'
$env:DEVICEHUB_AI_MODE='responses'
./scripts/Start.ps1
```

支持 Responses 模式与 `chat` 模式的结构化输出接口。其他供应商或本地服务需自行提供相同接口语义；仅本机地址可使用 HTTP。配置后，用户在 AI 工作台明确选择发送任务描述、参考脚本与设备能力摘要；分析已有任务时还会发送末尾最多约 8 KB 日志。设备密钥、环境变量和 SSH 配置不作为模型上下文。每次请求最长 90 秒，失败直接显示错误，不伪造模型输出。

模型计划会保存到 Hub 数据库，并可进入创建页审阅。第一版 AI 可以生成候选脚本和修复建议，尚无自动迭代构建、架构转换或实机正确性验证闭环。

## 文件与限制

每次执行日志最多同步 16 MiB，Worker 本地日志最多保留 64 MiB。结果文件最多 64 个，每个最多 32 MiB，要求为任务目录内的普通文件；声明输出缺失会将该次执行标记失败。首次版本中资源条件用于匹配，不提供内存、处理器或显卡的系统级硬隔离。CUDA 标签来自 NVIDIA 硬件探测，具体框架及算子依赖仍须准备和验证。
