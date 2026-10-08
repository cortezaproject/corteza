---
kind: folder
covers: recursive
backfilled: true
owner: fe
depends-on: []
touched-by: []
tests:
  - lib/vue/src/components/chart/registerAll.test.ts
  - lib/vue/src/components/chart/CChart.test.ts
  - lib/vue/src/components/chart/customSeries.test.ts
---

# chart/

## Intention

The single shared ECharts wrapper so every app renders charts with the same
renderer, registered chart types, and theme handling.

## Map

- `CChart.vue` — vue-echarts `<v-chart>` wrapper; `chart` prop is a raw
  ECharts option object passed through untouched. `replace` makes every update
  a rebuild (`notMerge`) for an option whose components come and go wholesale.
  It runs vue-echarts in `manual-update` mode and calls `setOption` itself, on
  mount and on every (deep) change of `chart`, so that what echarts throws is
  caught: echarts draws inside `setOption`, and an option it cannot draw (a map
  series whose map is not registered) throws there. The error is emitted as
  `error` and the instance is swapped for a fresh one, since an instance whose
  `setOption` threw stays mid-process and refuses every later option and
  resize; the next option draws on the fresh instance.
- `registerAll.ts` — `registerAllEchartsModules()`: registers every series
  type, component and feature echarts ships, once (the promise is kept; a
  failed load is retried on the next call). It dynamic-imports
  `echartsModules.ts`, so all of them load as one lazy chunk only when an
  option the app did not write (a custom chart's) is about to be drawn. The
  chunk also installs the custom series a `"type": "custom"` series draws by
  naming one as its `renderItem`: `liquidFill`, `segmentedDoughnut`, `stage`
  and `wordCloud` from `@echarts-x`, and `barRange` and `violin` from
  `customSeries.ts` — a floating bar per `[x, low, high]` labelled with both
  ends as numbers print elsewhere, and a violin per x over `[x, value]` whose
  density spans the group's own values, every violin scaled by the densest.

## Contracts consumers rely on

- Tree-shaken ECharts: only registered types render (bar, line, pie, scatter,
  radar, funnel, gauge + title/tooltip/legend/grid/dataset/toolbox/dataZoom).
  A new built-in chart kind means registering its module here first; anything
  else waits on `registerAllEchartsModules`, whose chunk the eager bundle must
  never pull in — `CChart` imports named modules only, never a whole barrel.
- Theme is chosen from `chart.darkMode` on the option object — callers embed
  the flag rather than passing a separate prop.
- The option reaches echarts untouched, but the **update** is not left to
  vue-echarts to plan: `series`, `xAxis` and `yAxis` are replaced wholesale on
  every option change, everything else merges. A consumer that rebuilds its
  whole option — which is what the compose renderer does — gets the removals it
  expects rather than components merged over by index.
- The palette (`color`) is deliberately not in that list. vue-echarts' own diff
  treats every top-level array as a component list and puts any that lost an
  entry into `replaceMerge`; echarts then refuses `color` as a main type, and
  the update after it lands mid-process. Swapping a 13-colour scheme for a
  10-colour one was enough.
- Autoresizes to its container; the instance is disposed on unmount.
- An option echarts throws on never escapes as an uncaught error: `CChart`
  emits it as `error` and draws nothing for it. Left to vue-echarts, the first
  draw throws inside a `nextTick` (an unhandled rejection) and an update inside
  its option watcher. A consumer that shows nothing for `error` shows an empty
  chart.

## When changing this

The `chart` prop is a pass-through contract: consumers hand-build ECharts
options, so never transform or "fix up" the option object here. `update-options`
is the exception the contract allows — it says how `setOption` is called, not
what is in the option — and widening it is a change every app renders through.
