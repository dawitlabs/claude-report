# claude-report

A zero-auth CLI that shows your Claude Code token usage directly from local session files — no API key, no login required.

```
╔══════════════════════════════════════════════╗
║  claude-report v0.2.0  ·  2026-05-22 13:05  ║
╚══════════════════════════════════════════════╝

TODAY  2026-05-22
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  sonnet-4-6              25,683 in  /   1,128,180 out
  opus-4-7                 3,448 in  /     184,989 out
  haiku-4-5-20251001      32,889 in  /      34,462 out

LAST 7 DAYS  by model
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Model                      Input        Output     Msgs
  ──────────────────────────────────────────────────────
  sonnet-4-6               664,886    13,919,914   24,072
  opus-4-7                  20,518       583,229      982
  haiku-4-5-20251001       424,604       245,627    2,005
  ──────────────────────────────────────────────────────
  Total                  1,110,008    14,748,770   27,059

DAILY CHART  last 7 days · total tokens
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  2026-05-15  ██████████████░░░░░░░░░░   1,924,346
  2026-05-16  ██████████████████████░░   3,084,421
  2026-05-19  ███████████████████████░   3,205,484
  2026-05-22  ██████████░░░░░░░░░░░░░░   1,409,651  ← today

ALL TIME  1042 session files
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Model                      Input        Output     Cache read      Msgs
  ────────────────────────────────────────────────────────────────────
  sonnet-4-6             1,127,771    30,876,233  4,123,914,188   47,973
  opus-4-6               1,067,471    13,166,522  2,436,869,004   32,482
  haiku-4-5-20251001     2,641,425     2,212,235    736,756,609   18,152
  opus-4-7                  43,205     3,426,083    911,195,397    4,741
  ────────────────────────────────────────────────────────────────────
  Total                  4,879,872    49,681,073              —  103,348

Data source: ~/.claude/projects/**/*.jsonl  ·  no auth required
```

## How it works

Claude Code writes every session to `~/.claude/projects/**/*.jsonl`. Each assistant message includes a `usage` object with exact token counts. `claude-report` scans those files and aggregates by model, day, and all-time — no API call, no credentials.

## Install

**Requires Go 1.22+**

```bash
go install github.com/dawitlabs/claude-report@latest
```

Or build from source:

```bash
git clone https://github.com/dawitlabs/claude-report
cd claude-report
go build -o claude-report .
```

## Usage

```bash
# Last 7 days (default)
claude-report

# Last 30 days
claude-report --days 30
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--days N` | `7` | How many days of history to show in the daily chart and model breakdown |

## Data source

Reads `~/.claude/projects/**/*.jsonl` — the local session files written by [Claude Code](https://claude.ai/code). No network requests, no authentication, no API keys.

Works on any machine where Claude Code has been used.

## License

MIT
