# cc-connect

把飞书（Lark）消息桥接到本地代码 Agent。

## 当前精简范围

- Agent：`claudecode`、`codex`、`gemini`
- 平台：`feishu`
- 保留模块：会话聊天、provider 管理、守护进程、CLI send
- 已移除：`cron`、`speech`、`tts`、`relay`

## 快速开始

1. 安装任一 Agent CLI：
- Claude Code
- Codex（`npm i -g @openai/codex`）
- Gemini CLI（`npm i -g @google/gemini-cli`）

2. 生成配置：

```bash
mkdir -p ~/.cc-connect
cp config.example.toml ~/.cc-connect/config.toml
```

3. 编辑 `~/.cc-connect/config.toml`：

```toml
[[projects]]
name = "my-project"

[projects.agent]
type = "claudecode" # "claudecode" | "codex" | "gemini"

[projects.agent.options]
work_dir = "/path/to/project"
mode = "default"

[[projects.platforms]]
type = "feishu"

[projects.platforms.options]
app_id = "your-feishu-app-id"
app_secret = "your-feishu-app-secret"
```

4. 启动：

```bash
cc-connect
```

## 常用命令

- `/new`、`/list`、`/switch`、`/current`、`/history`
- `/model`、`/mode`、`/reasoning`、`/provider`、`/help`
- CLI：
  - `cc-connect send ...`
  - `cc-connect provider ...`
  - `cc-connect daemon ...`
  - `cc-connect update`、`cc-connect check-update`

## 说明

- 本分支已移除 `cron/speech/tts/relay`。
- 本构建仅支持飞书平台。

## 链接

- 安装说明：[INSTALL.md](./INSTALL.md)
- 飞书接入：[docs/feishu.md](./docs/feishu.md)
- 配置模板：[config.example.toml](./config.example.toml)
