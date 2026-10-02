import { pageFacts, recordPagePayload, titles } from '../pages'

// What a page block can depend on, by key: how the dependency step reads it
// (`check`) and, for one the co-pilot can set up with the block, the apply
// steps that do it (`steps`). A spec names its dependencies in `deps`; the
// label and the reason of each are the kind's own copy.

const D = 'project.console.copilot.blocks.deps'

const staged = (r, key) => r.a.stage?.[key] !== false

// Common to every check row: the kind's label and reason for the dependency.
const row = (r, key, rest) => {
  const K = `project.console.copilot.blocks.kinds.${r.spec.kind}.deps.${key}`
  return { key, label: r.t(`${K}.label`), why: r.t(`${K}.why`), blocks: false, ...rest }
}

export const DEPS = {
  // A module of the namespace to read from, picked on the details step.
  // Blocks are never given a module that does not exist yet.
  modules: {
    check: (r, t) =>
      row(r, 'modules', {
        ok: !!r.module,
        blocks: true,
        value: r.module
          ? t(`${D}.modules.picked`, { module: r.module.name })
          : t(`${D}.modules.none`),
        where: t(`${D}.modules.where`),
        gate: t(`${D}.modules.gate`),
      }),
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
            const { set = [] } = (await composeAPI.pageList({ namespaceID, limit: 1000 })) || {}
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

  // Record revisions switched on for the page's module; the co-pilot can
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
