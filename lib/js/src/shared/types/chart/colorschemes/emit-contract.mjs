#!/usr/bin/env node
//
// Emit the colour schemes the server embeds, name to colours, at
// server/compose/agentic/chart_color_schemes.json: compose_chart_create checks a
// colorScheme against the names, and the colour scheme lookup lists the colours.
//
// These tables are the source of truth; the server only holds a copy so it can
// refuse a scheme the webapp cannot resolve. contract.test.ts asserts the copy
// matches what actually imports, so a family added here without a rerun of this
// script fails the suite rather than shipping a stale list.
//
//   node lib/js/src/shared/types/chart/colorschemes/emit-contract.mjs

import { readFileSync, writeFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const HERE = dirname(fileURLToPath(import.meta.url))
const FAMILIES = ['brewer', 'office', 'tableau']
const OUT = resolve(HERE, '../../../../../../../server/compose/agentic/chart_color_schemes.json')

// Each family file is `export default { Name: [...colours], ... }`; the keys are
// at one indent level, which is what separates them from the colour literals,
// and an array never nests, so it runs to the first closing bracket.
const schemes = {}
for (const family of FAMILIES) {
  const src = readFileSync(resolve(HERE, `${family}.ts`), 'utf8')
  for (const m of src.matchAll(/^ {2}([A-Za-z0-9_]+): \[([^\]]*)\]/gm)) {
    schemes[`${family}.${m[1]}`] = [...m[2].matchAll(/'(#[0-9A-Fa-f]{3,8})'/g)].map(c => c[1])
  }
}

const names = Object.keys(schemes).sort()

if (names.length < 400 || names.some(n => !schemes[n].length)) {
  console.error(`refusing to write ${names.length} schemes — the parse looks wrong`)
  process.exit(1)
}

// One scheme per line, so a diff names the scheme that changed.
const lines = names.map(n => `  ${JSON.stringify(n)}: ${JSON.stringify(schemes[n])}`)
writeFileSync(OUT, `{\n${lines.join(',\n')}\n}\n`)
console.log(`${names.length} schemes -> ${OUT}`)
