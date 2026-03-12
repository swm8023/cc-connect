# INSTALL

This branch is a simplified build:

- Agents: `claudecode`, `codex`, `gemini`
- Platform: `feishu` only
- Removed: `cron`, `speech`, `tts`, `relay`

## 1. Install cc-connect

```bash
npm i -g cc-connect
# or build from source
# make build
```

## 2. Install one agent CLI

- Claude Code
- Codex: `npm i -g @openai/codex`
- Gemini CLI: `npm i -g @google/gemini-cli`

## 3. Create config

```bash
mkdir -p ~/.cc-connect
cp config.example.toml ~/.cc-connect/config.toml
```

Edit `~/.cc-connect/config.toml`:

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

## 4. Run

```bash
cc-connect
# or
cc-connect --config ~/.cc-connect/config.toml
```

## 5. Optional commands

```bash
cc-connect send -m "hello"
cc-connect provider list --project my-project
cc-connect daemon install --config ~/.cc-connect/config.toml
cc-connect daemon status
```

## 6. Upgrade

```bash
cc-connect update
cc-connect check-update
```
