# cc-connect

Bridge Feishu (Lark) messages to local coding agents.

## Current Scope

- Agents: `claudecode`, `codex`, `gemini`
- Platform: `feishu`
- Kept modules: session/chat, provider management, daemon mode, CLI send
- Removed modules: `cron`, `speech`, `tts`, `relay`

## Quick Start

1. Install an agent CLI:
- Claude Code
- Codex (`npm i -g @openai/codex`)
- Gemini CLI (`npm i -g @google/gemini-cli`)

2. Create config:

```bash
mkdir -p ~/.cc-connect
cp config.example.toml ~/.cc-connect/config.toml
```

3. Edit `~/.cc-connect/config.toml`:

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

4. Run:

```bash
cc-connect
```

## Commands

- `/new`, `/list`, `/switch`, `/current`, `/history`
- `/model`, `/mode`, `/reasoning`, `/provider`, `/help`
- CLI:
  - `cc-connect send ...`
  - `cc-connect provider ...`
  - `cc-connect daemon ...`
  - `cc-connect update`, `cc-connect check-update`

## Notes

- `cron/speech/tts/relay` are intentionally removed in this branch.
- Feishu is the only supported platform in this build.

## Links

- Install guide: [INSTALL.md](./INSTALL.md)
- Feishu setup: [docs/feishu.md](./docs/feishu.md)
- Config template: [config.example.toml](./config.example.toml)
