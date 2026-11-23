import { reactive, ref, computed, inject } from 'vue'
import { useI18n } from 'vue-i18n'
import { readableError } from '../companion/shell'
import { changeTypeOf } from '../config/approvals'
import { canRaise, canSign, stageOfGate } from '../config/gates'
import { useConsoleStore } from '../stores/console'
import { formatDate } from '../utils/time'
import { useRoleText } from './useRoleText'

const BASE = 'project.console.gates'

// A version's approval gates as the console shows and acts on them: their
// names, who signs, what each footer says, what the viewer may do now, and
// the note dialog those actions go through. `project` and `editable` are
// getters, read when used.
export function useGates(project, editable) {
  const { t, te, locale } = useI18n()
  const $toast = inject('$toast', null)
  const store = useConsoleStore()
  const { roleName, gateName } = useRoleText()

  const view = computed(() => store.gatesFor(project()))
  const roles = computed(() => store.rolesFor(project()))
  const me = computed(() => store.currentUserID)
  const busy = ref(false)

  const userName = id => store.userById(id)?.name || t('project.console.approvals.anotherMember')
  const when = iso => formatDate(iso, locale.value)

  const gateTitle = key => gateName(key)

  // What a gate covers (`blurb`) or its basis (`basis`); a section without its
  // own text says so by its stage's.
  const gateText = (key, part) =>
    te(`${BASE}.catalogue.${key}.${part}`)
      ? t(`${BASE}.catalogue.${key}.${part}`)
      : t(`${BASE}.catalogue.${stageOfGate(key)}.${part}`)

  const stateLabel = state => t(`${BASE}.states.${state}`)

  // How far a gate's signatures have come against the quorum: progress while
  // a request stands, otherwise how many it needs.
  const signedLine = g => {
    const of = g.signatories.length
    if (['awaiting', 'signed'].includes(g.state)) {
      const n = Math.min((g.request?.signatures || []).length, g.needed)
      return t(`${BASE}.progress`, { n, of: g.needed })
    }
    return t(`${BASE}.needs`, { n: g.needed, of }, g.needed)
  }

  const holders = role => roles.value.find(r => r.role === role)?.userIDs || []

  const signedBy = (g, role) =>
    g.state !== 'lapsed' && (g.request?.signatures || []).find(s => s.role === role)

  const signatoryLabel = (g, role) => {
    const s = signedBy(g, role)
    if (s) return t(`${BASE}.signatory.signed`, { role: roleName(role), name: userName(s.by) })
    const ids = holders(role)
    return ids.length
      ? t(`${BASE}.signatory.held`, { role: roleName(role), names: ids.map(userName).join(', ') })
      : t(`${BASE}.signatory.nobody`, { role: roleName(role) })
  }

  // Where a named role stands on a gate: signed, waiting on an open request,
  // held by nobody, or nothing asked of it yet. Only the first three carry an
  // icon.
  const signatoryState = (g, role) => {
    if (signedBy(g, role)) return 'signed'
    if (!holders(role).length) return 'nobody'
    return g.state === 'awaiting' ? 'waiting' : 'idle'
  }

  const SIGNATORY_ICON = {
    signed: 'pi pi-check',
    waiting: 'pi pi-clock',
    nobody: 'pi pi-exclamation-triangle',
    idle: '',
  }

  const signatoryTip = (g, role) => {
    const state = signatoryState(g, role)
    const s = signedBy(g, role)
    return t(`${BASE}.signatory.tip.${state}`, {
      role: roleName(role),
      name: s ? userName(s.by) : '',
      when: s ? when(s.at) : '',
      names: holders(role).map(userName).join(', '),
      gate: gateTitle(g.key),
    })
  }

  // The line saying who brought a gate to its state, and when; nothing for a
  // gate never requested, which its state pill already says. `beside` leaves
  // out what signatory chips next to it already show: who signed, and whose
  // signature is still waited on.
  const metaOf = (g, { beside = false } = {}) => {
    const r = g.request
    const signers = () => [...new Set((r.signatures || []).map(s => userName(s.by)))].join(', ')
    if (g.state === 'signed')
      return beside
        ? t(`${BASE}.meta.signedAt`, { when: when(r.signedAt) })
        : t(`${BASE}.meta.signed`, { names: signers(), when: when(r.signedAt) })
    if (g.state === 'awaiting') {
      if (beside)
        return t(`${BASE}.meta.requested`, {
          name: userName(r.requestedBy),
          when: when(r.requestedAt),
        })
      const signed = (r.signatures || []).map(s => s.role)
      const waiting = g.signatories.filter(role => !signed.includes(role))
      return t(`${BASE}.meta.awaiting`, {
        name: userName(r.requestedBy),
        roles: waiting.map(roleName).join(', '),
      })
    }
    if (g.state === 'sent-back')
      return t(`${BASE}.meta.sentBack`, { name: userName(r.sentBackBy), when: when(r.sentBackAt) })
    if (g.state === 'lapsed')
      return r.status === 'signed'
        ? t(`${BASE}.meta.lapsedSigned`, { names: signers() })
        : t(`${BASE}.meta.lapsedOpen`, { name: userName(r.requestedBy) })
    return ''
  }

  // What the viewer may do on a gate now: raise a request on a draft when it
  // is not waiting or signed, edit the note of their own open request, and
  // sign or send back one they can answer.
  const actionsFor = g => {
    if (!editable() || !view.value) return []
    const out = []
    const raises = canRaise({ settings: view.value.settings, roles: roles.value, userID: me.value })
    if (g.state === 'awaiting' && raises && String(g.request?.requestedBy) === String(me.value)) {
      out.push({
        key: 'edit',
        label: t(`${BASE}.actions.edit`),
        icon: 'pi pi-pencil',
        secondary: true,
      })
    }
    if (
      g.state === 'awaiting' &&
      canSign({ gate: g, request: g.request, roles: roles.value, userID: me.value })
    ) {
      out.push({ key: 'sign', label: t(`${BASE}.actions.sign`), icon: 'pi pi-check' })
      out.push({
        key: 'back',
        label: t(`${BASE}.actions.back`),
        icon: 'pi pi-reply',
        secondary: true,
      })
    }
    if (!['awaiting', 'signed'].includes(g.state) && raises) {
      out.push({ key: 'raise', label: t(`${BASE}.actions.raise`), icon: 'pi pi-send' })
    }
    return out
  }

  const dialog = reactive({ open: false, action: '', gate: null })

  const DIALOGS = {
    raise: { icon: 'pi pi-send', required: false },
    edit: { icon: 'pi pi-pencil', required: false },
    sign: { icon: 'pi pi-check' },
    back: { icon: 'pi pi-reply', required: true, danger: true },
  }

  const startAction = (action, g) => {
    const d = DIALOGS[action]
    const evidence = view.value?.settings?.evidence || 'required'
    if (action === 'sign' && evidence === 'none') {
      dialog.gate = g
      dialog.action = action
      confirmAction('')
      return
    }
    Object.assign(dialog, {
      open: true,
      action,
      gate: g,
      title: t(`${BASE}.dialog.${action}.title`, { gate: gateTitle(g.key) }),
      lead: t(`${BASE}.dialog.${action}.lead`),
      noteLabel: t(`${BASE}.dialog.${action}.note`),
      confirmLabel: t(`${BASE}.actions.${action === 'edit' ? 'save' : action}`),
      initial: action === 'edit' ? g.request?.note || '' : '',
      changeType: action === 'edit' ? changeTypeOf(g.request) : action === 'raise' ? 'normal' : '',
      icon: d.icon,
      required: action === 'sign' ? evidence === 'required' : !!d.required,
      danger: !!d.danger,
    })
  }

  const confirmAction = async (note, changeType) => {
    const g = dialog.gate
    busy.value = true
    try {
      if (['raise', 'edit'].includes(dialog.action))
        await store.raiseGate(project(), g.key, note, changeType)
      if (dialog.action === 'sign') await store.signGate(project(), g.request.id, note)
      if (dialog.action === 'back') await store.sendBackGate(project(), g.request.id, note)
      dialog.open = false
    } catch (err) {
      $toast?.toastErrorHandler(readableError(err) || t(`${BASE}.actionFailed`))(err)
    } finally {
      busy.value = false
    }
  }

  return {
    view,
    roles,
    busy,
    dialog,
    userName,
    when,
    gateTitle,
    gateText,
    stateLabel,
    signedLine,
    holders,
    signedBy,
    signatoryLabel,
    signatoryState,
    signatoryTip,
    SIGNATORY_ICON,
    metaOf,
    actionsFor,
    startAction,
    confirmAction,
  }
}
