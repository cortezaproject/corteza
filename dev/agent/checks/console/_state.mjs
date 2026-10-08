import { basename, join, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

// Where a console suite keeps its state, screenshots and logs. dev/agent/.state
// is one directory for every worktree, so a fixed path there lets a peer
// session's run overwrite this one's results or pick up its project; this is
// the session's own scratch, as drive.mjs keeps its screenshots.
const AGENT = fileURLToPath(new URL('../..', import.meta.url))
const REPO = resolve(AGENT, '..', '..')
const SESSION = process.env.CLAUDE_CODE_SESSION_ID || 'unknown'

export const checkDir = (...parts) =>
  join(AGENT, '.state', 'sessions', SESSION, basename(REPO), 'console-checks', ...parts)
