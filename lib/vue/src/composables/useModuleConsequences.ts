import { inject, reactive } from 'vue'
import type {
  ConsequencesChoice,
  ModuleConsequence,
} from '../components/editor/CConsequencesDialog.vue'

export interface ConsequencesDecision extends ConsequencesChoice {
  /** Whether the save or delete goes ahead. */
  go: boolean
  /** Whether it goes ahead over costs the person confirmed. */
  confirmed: boolean
}

export interface ConsequencesQuestion {
  namespaceID: string
  moduleID: string
  /** The fields as they would be saved; left out when deleting. */
  fields?: unknown[]
  deleting?: boolean
  title: string
  keepable?: boolean
  action?: 'delete' | 'save' | 'apply'
}

const nothingKept = (): ConsequencesChoice => ({ kept: [], keptOptions: {}, moves: {} })

// Asks the server what a module save or delete costs and, when it costs
// something, holds the decision in CConsequencesDialog: bind `dialog` to it
// and hand its confirm and discard to onConfirm and onDiscard.
export function useModuleConsequences() {
  const $ComposeAPI = inject<any>('$ComposeAPI')

  const dialog = reactive({
    visible: false,
    title: '',
    changes: [] as ModuleConsequence[],
    keepable: false,
    action: 'delete' as 'delete' | 'save' | 'apply',
  })

  let settle: ((d: ConsequencesDecision) => void) | null = null

  const close = (d: ConsequencesDecision) => {
    dialog.visible = false
    settle?.(d)
    settle = null
  }

  async function ask(q: ConsequencesQuestion): Promise<ConsequencesDecision> {
    const { namespaceID, moduleID, fields, deleting = false } = q
    const { changes = [] } =
      (await $ComposeAPI.moduleConsequences({ namespaceID, moduleID, fields, deleting })) || {}
    if (!changes.length) return { go: true, confirmed: false, ...nothingKept() }

    Object.assign(dialog, {
      visible: true,
      title: q.title,
      changes,
      keepable: !!q.keepable,
      action: q.action || 'delete',
    })
    return new Promise(resolve => (settle = resolve))
  }

  return {
    dialog,
    ask,
    onConfirm: (choice: ConsequencesChoice) => close({ go: true, confirmed: true, ...choice }),
    onDiscard: () => close({ go: false, confirmed: false, ...nothingKept() }),
  }
}
