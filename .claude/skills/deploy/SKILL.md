---
name: deploy
description: Deploys the bot to the live server with bin/deploy, or restarts the live service with --restart-only. Use when the user asks to deploy, release or restart the live bot.
disable-model-invocation: true
---

# Deploy the bot

1. Make sure `bin/deploy.conf` exists. It is gitignored because it holds server details. If it is missing, stop and ask the user to create it from `bin/deploy.conf.sample`. Do not guess the server values.
2. Make sure the change is merged into `master` and pushed, and that the local checkout is a clean `master` equal to `origin/master`. The script refuses anything else and has no override.
3. Run `./bin/deploy`. To restart the service without updating the code, run `./bin/deploy --restart-only`.

## What the script does

- Checks the local checkout first: it must be on `master`, clean and equal to `origin/master`. Untracked files count as changes; ignored files are allowed. Tracked files marked assume-unchanged or skip-worktree also make it refuse. `--restart-only` skips this check, because it deploys no code.
- SSHes to the box and hard-resets `/var/www/uranus_tg_bot` to the checked `master` commit. Commits or edits made only on the server are lost.
- Discards the tracked `anus-bot` binary before the pull, because a rebuild shows up as a modified file on the server too.
- Re-vendors, builds, and runs the test suite before it swaps the live binary. The old binary stays as `anus-bot.previous`.
- Restarts `tg-anus-bot.service`. Except with `--restart-only`, it rolls back automatically if the service doesn't come up. Note the unit name: the unit is still described as "Vocabulary bot".
- Exports `/usr/local/go/bin` to `PATH`, because Go is not on the default non-login `PATH` on the server.

## Server facts

- The bot runs as user `tgbot`, from a `.env` on the server that is not in git.
