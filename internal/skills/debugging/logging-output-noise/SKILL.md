---
name: logging-output-noise
description: Suppress stray slog stderr output before UI starts.
trigger: Unexpected model name lines appear before TUI launches.
---
## Overview
Default `slog.New` writes to **stderr**. Provider checks log model names (e.g., `laguna-xs-2`). Bubble Tea AltScreen doesn't clear stderr, leaving stray lines.

## Fixes
1. Delay logger init until after `tea.NewProgram` starts or replace handler after UI init.
2. Redirect slog to file or discard early messages:
   ```go
   old := slog.Default()
   slog.SetDefault(slog.New(slog.NewJSONHandler(io.Discard, nil)))
   // run checkGateway()
   slog.SetDefault(old)
   ```
3. Use `InfoPersist`/`DebugPersist` after UI ready to avoid terminal noise.
4. Optionally set default logger to write to stdout after UI starts.

## Pitfalls
- Disabling logger globally hides debug info; re‑enable post‑UI.
- Redirecting to stdout may mix with UI output; prefer file logging.
- Ensure persistence calls occur after UI init.

## References
- references/model-name-stderr.md (transcript and example patches).
