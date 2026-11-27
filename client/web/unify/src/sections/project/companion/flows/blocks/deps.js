import { useFileUpload } from '@planetcrust/human-vue'
import { isID } from '../../../config/pages'
import { chartPayload, pageFacts, recordPagePayload, titles } from '../pages'
import { listAll } from '@/utils/listAll'

// What a page block can depend on, by key: how the dependency step reads it
// (`check`) and, for one the companion can set up with the block, the apply
// steps that do it (`steps`). A spec names its dependencies in `deps`; the
// label and the reason of each are the kind's own copy.

const D = 'project.console.companion.blocks.deps'

const staged = (r, key) => r.a.stage?.[key] !== false

const kindDep = (r, key) => `project.console.companion.blocks.kinds.${r.spec.kind}.deps.${key}`

// Common to every check row: the kind's label and reason for the dependency.
const row = (r, key, rest) => {
  const K = kindDep(r, key)
  return { key, label: r.t(`${K}.label`), why: r.t(`${K}.why`), blocks: false, ...rest }
}

// A dependency on things of the project the block picks one of and never
// makes: there when at least one can be picked, else it holds the flow with
// a pointer to the section that makes them.
const picked = (key, list, count) => ({
  check: (r, t) => {
    const K = kindDep(r, key)
    const all = list(r)
    const n = count(all)
    return row(r, key, {
      ok: n > 0,
      blocks: true,
      value: n
        ? t(`${K}.some`, { count: n }, n)
        : all.length
          ? t(`${K}.noneReady`, { count: all.length }, all.length)
          : t(`${K}.none`),
      where: t(`${K}.where`),
      gate: t(`${K}.gate`),
    })
  },
})

export const DEPS = {
  // A module of the namespace to read from, picked on the details step.
  // Blocks are never given a module that does not exist yet.
  // A kind with `moduleFits` needs a module it can read: one with the right
  // kind of field.
  modules: {
    check: (r, t) => {
      const unfit = !r.module && !!r.spec.moduleFits && r.modules.length > 0
      const K = kindDep(r, 'modules')
      return row(r, 'modules', {
        ok: !!r.module,
        blocks: true,
        value: r.module
          ? t(`${D}.modules.picked`, { module: r.module.name })
          : unfit
            ? t(`${K}.none`)
            : t(`${D}.modules.none`),
        where: t(`${D}.modules.where`),
        gate: unfit ? t(`${K}.gate`) : t(`${D}.modules.gate`),
      })
    },
  },

  // Agents of the project that can answer: switched on, with a provider and
  // a model.
  agents: picked(
    'agents',
    r => r.live.agents || [],
    all => all.filter(a => !a.missing.length).length,
  ),

  // TAQs of the project a button can run: switched on, with a manual trigger.
  automations: picked(
    'automations',
    r => r.live.targets || [],
    all => all.filter(x => x.enabled).length,
  ),

  // Chatbots of the project; a switched-off one can be picked, its inbox
  // stays empty until it is switched on.
  chatbots: picked(
    'chatbots',
    r => r.live.chatbots || [],
    all => all.length,
  ),

  // The pages a navigation bar can link to: every page that is not a record
  // page. It needs two, so there is somewhere to go.
  pages: {
    check: (r, t) => {
      const K = kindDep(r, 'pages')
      const n = r.pages.filter(p => !p.moduleID).length
      return row(r, 'pages', {
        ok: n >= 2,
        blocks: true,
        value: t(`${K}.count`, { count: n }, n),
        where: t(`${K}.where`),
        gate: t(`${K}.gate`),
      })
    },
  },

  // A chart of the namespace to show; picking "a new one" sets one up with
  // the block, counting a module's records by one of its Select fields.
  chart: {
    check: (r, t) => {
      const K = kindDep(r, 'chart')
      const charts = r.live.charts || []
      const chosen = charts.find(c => c.chartID === r.a.chartID)
      if (chosen)
        return row(r, 'chart', { ok: true, value: t(`${K}.picked`, { name: chosen.name }) })
      if (r.a.chartID === NEW_CHART && chartSelect(r)) {
        const on = staged(r, 'chart')
        return row(r, 'chart', {
          ok: false,
          canCreate: true,
          staged: on,
          blocks: !on,
          value: t(`${K}.missing`, { name: newChartName(r) }),
          made: t(`${K}.made`, { name: newChartName(r) }),
          where: t(`${K}.where`),
          gate: t(`${K}.gateOff`),
        })
      }
      return row(r, 'chart', {
        ok: false,
        blocks: true,
        value: t(`${K}.none`),
        where: t(`${K}.where`),
        gate: t(`${K}.gate`),
      })
    },
    steps: (r, { t, composeAPI, namespaceID }) => {
      const dep = r.deps.find(d => d.key === 'chart')
      if (!dep || dep.ok || !dep.staged) return []
      const name = newChartName(r)
      const field = chartSelect(r)
      return [
        {
          type: 'chart',
          key: 'chart',
          label: t(`${kindDep(r, 'chart')}.apply`, { name }),
          run: async () => {
            const { set = [] } =
              (await listAll(composeAPI, 'chartList', { namespaceID, limit: 1000 })) || {}
            const there = (set || []).find(
              c =>
                String(c.name || '')
                  .trim()
                  .toLowerCase() === name.trim().toLowerCase(),
            )
            if (there) return there
            return composeAPI.chartCreate(
              chartPayload({
                namespaceID,
                module: {
                  moduleID: r.module.moduleID,
                  select: { name: field.name, label: field.label },
                },
                name,
              }),
            )
          },
        },
      ]
    },
  },

  // The module set on the page the block goes on: only a record page has one,
  // and it cannot be set after the page is made.
  pageModule: {
    check: (r, t) =>
      row(r, 'pageModule', {
        ok: !!r.pageModule,
        blocks: true,
        value: r.pageModule
          ? t(`${D}.pageModule.set`, { module: r.pageModule.name, page: r.page.title })
          : t(`${D}.pageModule.none`, { page: r.page.title }),
        where: t(`${D}.pageModule.where`),
        gate: t(`${D}.pageModule.gate`),
      }),
  },

  // A record page of the picked module, for rows to open. A module has at most
  // one, wherever it sits; a missing one is made under the page the block
  // goes on, hidden from the menu.
  detailPage: {
    check: (r, t) => {
      const T = titles(t, '')
      if (!r.module)
        return row(r, 'detailPage', { ok: false, value: t(`${D}.detailPage.noModule`) })
      const pair = r.pages.find(p => p.moduleID === r.module.moduleID)
      const title = T.record(r.module)
      return row(r, 'detailPage', {
        ok: !!pair,
        canCreate: !pair,
        staged: !pair && staged(r, 'detailPage'),
        value: pair
          ? t(`${D}.detailPage.pairs`, { title: pair.title })
          : t(`${D}.detailPage.missing`, { module: r.module.name }),
        made: t(`${D}.detailPage.made`, { title }),
        where: t(`${D}.detailPage.where`),
      })
    },
    steps: (r, { t, composeAPI, namespaceID, draft }) => {
      const dep = r.deps.find(d => d.key === 'detailPage')
      if (!dep || dep.ok || !dep.staged) return []
      const module = r.module
      const title = titles(t, '').record(module)
      return [
        {
          type: 'page',
          key: 'detailPage',
          label: t(`${D}.detailPage.apply`, { title }),
          run: async () => {
            const { set = [] } =
              (await listAll(composeAPI, 'pageList', { namespaceID, limit: 1000 })) || {}
            const there = (set || []).find(p => pageFacts(p).moduleID === module.moduleID)
            if (there) return there
            return composeAPI.pageCreate(
              recordPagePayload({
                namespaceID,
                module,
                selfID: draft.pageID,
                title,
                blockTitle: module.name,
              }),
            )
          },
        },
      ]
    },
  },

  // Files to show, picked on the dependency step and uploaded to the page
  // when the block is put on it; a file uploaded by an earlier apply is not
  // uploaded again.
  files: {
    check: (r, t) => {
      const K = kindDep(r, 'files')
      const n = pickedFiles(r).length
      return row(r, 'files', {
        ok: n > 0,
        blocks: true,
        value: n ? t(`${K}.some`, { count: n }, n) : t(`${K}.none`),
        gate: t(`${K}.gate`),
      })
    },
    steps: (r, { t, composeAPI, namespaceID, draft }) => {
      const K = kindDep(r, 'files')
      return pickedFiles(r)
        .filter(f => !f.attachmentID)
        .map(f => ({
          type: 'attachment',
          key: `file:${f.key}`,
          fileKey: f.key,
          label: t(`${K}.apply`, { name: f.name, page: r.page.title }),
          run: async () => {
            const att = await uploadPageFile(composeAPI, {
              namespaceID,
              pageID: draft.pageID,
              file: f.file,
            })
            if (!isID(att?.attachmentID)) throw new Error(t(`${K}.noAttachment`, { name: f.name }))
            return att
          },
        }))
    },
  },

  // Blocks of the page a Tabs block can hold: at least two, so there is
  // something to switch between.
  tabbable: {
    check: (r, t) => {
      const K = kindDep(r, 'tabbable')
      const n = tabbable(r).length
      return row(r, 'tabbable', {
        ok: n >= 2,
        blocks: true,
        value: t(`${K}.count`, { count: n }, n),
        where: t(`${K}.where`),
        gate: t(`${K}.gate`, { page: r.page.title }),
      })
    },
  },

  // Record revisions switched on for the page's module; the companion can
  // switch them on with the block.
  revisions: {
    check: (r, t) => {
      const m = r.pageModule
      if (!m) return row(r, 'revisions', { ok: false, value: t(`${D}.revisions.noModule`) })
      return row(r, 'revisions', {
        ok: m.revisions,
        canCreate: !m.revisions,
        staged: !m.revisions && staged(r, 'revisions'),
        value: m.revisions
          ? t(`${D}.revisions.on`, { module: m.name })
          : t(`${D}.revisions.off`, { module: m.name }),
        made: t(`${D}.revisions.made`, { module: m.name }),
        where: t(`${D}.revisions.where`),
      })
    },
    steps: (r, { t, composeAPI, namespaceID }) => {
      const dep = r.deps.find(d => d.key === 'revisions')
      if (!dep || dep.ok || !dep.staged) return []
      const { moduleID, name } = r.pageModule
      return [
        {
          type: 'module',
          key: 'revisions',
          label: t(`${D}.revisions.apply`, { module: name }),
          run: async () => {
            const fresh = await composeAPI.moduleRead({ namespaceID, moduleID })
            return fresh?.config?.recordRevisions?.enabled
              ? fresh
              : composeAPI.moduleUpdate(revisionsOnPayload(fresh))
          },
        },
      ]
    },
  },
}

// The update that switches record revisions on for `module`, everything else
// sent back as read.
export const revisionsOnPayload = module => ({
  ...module,
  config: {
    ...(module.config || {}),
    recordRevisions: { ...(module.config?.recordRevisions || {}), enabled: true },
  },
})

// The chart choice that sets a new chart up with the block.
export const NEW_CHART = 'new'

// The Select field a new chart counts by: the one picked while it is a field
// of the module picked, else the module's first.
export const chartSelect = r => {
  const selects = (r.module?.fields || []).filter(f => f.kind === 'Select')
  return selects.find(f => f.name === r.a.selectField) || selects[0] || null
}

// A new chart's name: the module, counted by its Select field.
export const newChartName = r =>
  r.t('project.console.companion.blocks.kinds.Chart.newName', {
    module: r.module?.name || '',
    field: chartSelect(r)?.label || '',
  })

// The files a File block was given, each { key, name, size, type, file,
// attachmentID }; one with an `attachmentID` is on the page already.
export const pickedFiles = r => (Array.isArray(r.a.files) ? r.a.files : [])

// Uploads `file` to page `pageID`, as the File block's own configurator does;
// resolves to the attachment made.
export const uploadPageFile = (composeAPI, { namespaceID, pageID, file }) =>
  useFileUpload().uploadFileRaw(file, {
    url: composeAPI.baseURL + composeAPI.pageUploadEndpoint({ namespaceID, pageID }),
    token: composeAPI.accessTokenFn ? composeAPI.accessTokenFn() : '',
  })

// The blocks a Tabs block can hold: placed on the page's layout, not a Tabs
// block, and in no other Tabs block's tabs.
export const tabbable = r =>
  (r.draft.placed || []).filter(
    b => b.kind !== 'Tabs' && !(r.draft.tabbed || []).includes(String(b.blockID)),
  )
