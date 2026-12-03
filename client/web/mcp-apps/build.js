// Builds every view in src/views into its own self-contained HTML file,
// named <view>.gen.html where the server embeds it: a view_* page beside the
// system tools that use it, a run_* page beside the automation tools, the rest
// beside the compose tools.
import { readdirSync, renameSync } from 'node:fs'
import { fileURLToPath } from 'node:url'
import { build } from 'vite'

const src = new URL('./src/views/', import.meta.url)
const outOf = view => {
  if (view.startsWith('view_'))
    return new URL('../../../server/system/agentic/mcpui/', import.meta.url)
  if (view.startsWith('run_'))
    return new URL('../../../server/automation/agentic/mcpui/', import.meta.url)
  return new URL('../../../server/compose/agentic/mcpui/', import.meta.url)
}

const views = readdirSync(src)
  .filter(f => f.endsWith('.html'))
  .map(f => f.replace(/\.html$/, ''))

for (const view of views) {
  const out = outOf(view)
  process.env.VIEW = view
  process.env.VIEW_OUT = fileURLToPath(out)
  await build({ configFile: new URL('./vite.config.js', import.meta.url).pathname })
  renameSync(new URL(`${view}.html`, out), new URL(`${view}.gen.html`, out))
}
