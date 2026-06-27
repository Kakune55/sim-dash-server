# sim-dash-server

一个轻量 Go 上位机程序，用 Codex Hook 记录当前状态，并通过串口把状态发送给 ESP32-C3 下位机仪表盘。

## 命令

```powershell
sim-dash-server s
sim-dash-server hook
```

- `s`：启动无 GUI 守护进程，监听状态文件变化，发送串口指令，并每 60 秒发送 `PING` 心跳。
- `hook`：一次性 stdio 程序，从 stdin 读取 Codex Hook JSON，提取状态后写入状态文件。

`s` 启动后会先执行一次自检：`PING`、`GET`、配置固件软休眠、设置亮度、执行固件 `SELFTEST`，再进入绿色待机状态。任意一步串口返回非 `OK` 或超时，server 会启动失败并打印失败命令。

自动扫描会优先尝试 USB 串口，再尝试其他串口。如果某些本机串口响应很慢，可以直接设置 `SIM_DASH_PORT` 跳过扫描。

server 使用文件系统事件监听 `state_file` 所在目录，因此 hook 写入状态后会立即刷新仪表；心跳只负责确认串口仍然活着，不再靠高频轮询刷新显示。进入 `idle` 后会先显示绿色，15 秒后逐渐熄灭并进入休眠，下一次状态变化会自动唤醒。

## 配置

推荐使用配置文件，命令行参数保持只有 `s` 和 `hook` 两个模式。`s` 和 `hook` 都会读取同一个配置文件，因此 Codex hook 里不需要再塞复杂环境变量。

默认配置文件路径：

- Windows: `%APPDATA%\sim-dash-server\config.json`
- macOS: `~/Library/Application Support/sim-dash-server/config.json`
- Linux: `~/.config/sim-dash-server/config.json`

示例：

```json
{
  "serial_port": "",
  "baud_rate": 115200,
  "state_file": "C:\\Users\\Xiao_\\AppData\\Roaming\\sim-dash-server\\state.json",
  "rate_limit_id": "codex",
  "app_server_timeout_seconds": 4,
  "log_file": "",
  "state_max_age_seconds": 300,
  "display_brightness": 16,
  "meter_smooth_ms": 450,
  "device_sleep_timeout_seconds": 180
}
```

字段说明：

| 字段 | 说明 |
| --- | --- |
| `serial_port` | 串口名，例如 `COM9`。留空时，`s` 会自动扫描串口并用 `PING` 查找下位机 |
| `baud_rate` | 波特率，默认 `115200` |
| `state_file` | 共享状态文件路径。server 和 hook 必须使用同一个文件 |
| `rate_limit_id` | app-server rate limit bucket id，默认 `codex`。程序只接受该 bucket 里的 5 小时窗口 |
| `app_server_timeout_seconds` | app-server 查询超时，默认 `4` 秒 |
| `log_file` | 可选日志文件 |
| `state_max_age_seconds` | 状态文件最长有效时间，默认 `300`。超时后仪表自动回到 idle，避免旧状态常亮 |
| `display_brightness` | WS2812 全局亮度，范围 `0-255`，默认 `16` |
| `meter_smooth_ms` | 指针平滑移动时间，`0` 表示关闭平滑，默认 `450` |
| `device_sleep_timeout_seconds` | 下位机软休眠超时，`0` 表示禁用，默认 `180` |

环境变量仍然可用，并且优先级高于配置文件：

| 变量 | 说明 |
| --- | --- |
| `SIM_DASH_CONFIG` | 配置文件路径 |
| `SIM_DASH_PORT` | 覆盖 `serial_port` |
| `SIM_DASH_BAUD` | 波特率，默认 `115200` |
| `SIM_DASH_STATE_FILE` | 覆盖 `state_file` |
| `SIM_DASH_RATE_LIMIT_ID` | 覆盖 `rate_limit_id` |
| `SIM_DASH_APP_SERVER_TIMEOUT_SECONDS` | 覆盖 `app_server_timeout_seconds` |
| `SIM_DASH_LOG_FILE` | 覆盖 `log_file` |
| `SIM_DASH_STATE_MAX_AGE_SECONDS` | 覆盖 `state_max_age_seconds` |
| `SIM_DASH_DISPLAY_BRIGHTNESS` | 覆盖 `display_brightness` |
| `SIM_DASH_METER_SMOOTH_MS` | 覆盖 `meter_smooth_ms` |
| `SIM_DASH_DEVICE_SLEEP_TIMEOUT_SECONDS` | 覆盖 `device_sleep_timeout_seconds` |

如果之前在 PowerShell 里设置过旧状态文件环境变量，可以清掉它，避免覆盖配置文件：

```powershell
Remove-Item Env:SIM_DASH_STATE_FILE -ErrorAction SilentlyContinue
```

## Codex Hook 示例

`hooks.json` 可按需放在 `~/.codex/hooks.json` 或项目 `.codex/hooks.json`。因为状态文件路径已经在 `config.json` 里，所以 hook 命令只需要调用 exe。

```json
{
  "hooks": {
    "SessionStart": [
      {
        "matcher": "startup|resume|clear|compact",
        "hooks": [
          {
            "type": "command",
            "command": "C:\\\\Users\\\\Xiao_\\\\Desktop\\\\sim-dash-server\\\\bin\\\\sim-dash-server.exe hook",
            "statusMessage": "Updating dashboard"
          }
        ]
      }
    ],
    "UserPromptSubmit": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "C:\\\\Users\\\\Xiao_\\\\Desktop\\\\sim-dash-server\\\\bin\\\\sim-dash-server.exe hook"
          }
        ]
      }
    ],
    "PreToolUse": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "C:\\\\Users\\\\Xiao_\\\\Desktop\\\\sim-dash-server\\\\bin\\\\sim-dash-server.exe hook"
          }
        ]
      }
    ],
    "PostToolUse": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "C:\\\\Users\\\\Xiao_\\\\Desktop\\\\sim-dash-server\\\\bin\\\\sim-dash-server.exe hook"
          }
        ]
      }
    ],
    "PermissionRequest": [
      {
        "matcher": "*",
        "hooks": [
          {
            "type": "command",
            "command": "C:\\\\Users\\\\Xiao_\\\\Desktop\\\\sim-dash-server\\\\bin\\\\sim-dash-server.exe hook"
          }
        ]
      }
    ],
    "Stop": [
      {
        "hooks": [
          {
            "type": "command",
            "command": "C:\\\\Users\\\\Xiao_\\\\Desktop\\\\sim-dash-server\\\\bin\\\\sim-dash-server.exe hook"
          }
        ]
      }
    ]
  }
}
```

Codex 文档说明命令 hook 会通过 stdin 传递事件上下文，但公开手册没有固定完整 schema。程序会保存原始 JSON，并从常见字段如 `event`、`tool`、`matcher`、`status`、`cwd` 中提取展示状态。

## 显示映射

指针显示真实 5 小时额度剩余百分比：程序从 `codex app-server` 的 `account/rateLimits/read` 读取 `codex` bucket 中 `windowDurationMins` 约为 `300` 的窗口。没有这个真实窗口时不会使用本地估算，避免显示错误额度。

灯光显示当前 Codex 状态：

| 状态 | 灯效 |
| --- | --- |
| `working` | `FX FLOW WHITE 1200` |
| `tool` | `FX FLOW CYAN 900` |
| `waiting_permission` | `FX BREATH ORANGE 700` |
| `idle` | `SET ALL GREEN` |
| `error` | `FX BREATH RED 600` |

Hook 到状态的映射：

| Codex Hook | 状态 | 说明 |
| --- | --- | --- |
| `UserPromptSubmit` | `working` | 用户提交后，模型开始工作 |
| `SessionStart` | `working` | 会话启动或恢复 |
| `PreToolUse` | `tool` | 工具即将执行 |
| `PostToolUse` | `working` | 工具已经结束，模型继续思考或整理结果 |
| `PermissionRequest` | `waiting_permission` | 等待用户审批 |
| `PreCompact` / `PostCompact` | `working` | 上下文压缩期间仍视为工作中 |
| `SubagentStart` / `SubagentStop` | `working` | 子代理活动仍视为工作中 |
| `Stop` | `idle` | 本轮结束 |

额度只来自 `codex app-server` 的真实 5 小时窗口；hook 会用 1 分钟 TTL 复用上一次可信额度，避免每个 Hook 事件都启动 app-server。TTL 过期时，hook 会先立即写入状态文件让灯效刷新，再启动后台刷新进程查询额度；查询完成后会补写状态文件，server 监听到变化后更新指针。如果临时查询失败，hook 会保留上一次可信的 app-server 额度，不生成本地估算值。

## 构建

源码放在 `cmd/sim-dash-server`，示例配置在 `configs`，下位机协议文档在 `docs`。

```powershell
go mod tidy
go build -buildvcs=false -o bin\sim-dash-server.exe .\cmd\sim-dash-server
```
