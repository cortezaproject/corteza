<template>
  <CDialog
    v-model:visible="shown"
    :title="t('permissions.ui.explain.title', { operation: operationLabel || operation, who })"
    size="xl"
    data-permission-explain
  >
    <CLoadingState v-if="loading" :label="t('permissions.ui.explain.loading')" />

    <CNotice v-else-if="failed" tone="negative">
      {{ t('permissions.ui.explain.failed') }}
    </CNotice>

    <div v-else class="flex flex-col gap-4">
      <div class="overflow-x-auto">
        <div
          ref="board"
          class="relative grid gap-x-10 gap-y-4 p-1 min-w-[44rem] grid-cols-[minmax(8rem,0.8fr)_minmax(27rem,2.4fr)_minmax(10rem,0.9fr)]"
        >
          <!-- Who -->
          <div class="relative z-[1] flex flex-col gap-2 min-w-0">
            <span class="lane-title">{{ t('permissions.ui.explain.lanes.who') }}</span>
            <div :ref="el => place('who', el)" class="node">
              <div v-if="userID" class="flex items-center gap-2 min-w-0">
                <CUserAvatar :user-i-d="userID" :name="who" size="sm" tooltip="" />
                <span class="font-semibold whitespace-normal break-words min-w-0">{{ who }}</span>
              </div>
              <template v-else>
                <span class="font-semibold whitespace-normal break-words">{{ who }}</span>
                <span class="text-caption">
                  {{ t('permissions.ui.explain.roles-only') }}
                </span>
              </template>
            </div>
          </div>

          <!-- Roles weighed, each on a row with the rules it matched -->
          <div
            class="relative z-[1] grid content-start gap-x-10 gap-y-2 min-w-0 grid-cols-[minmax(11rem,1fr)_minmax(14rem,1.3fr)]"
          >
            <span class="lane-title">{{ t('permissions.ui.explain.lanes.roles') }}</span>
            <span class="lane-title">{{ t('permissions.ui.explain.lanes.rules') }}</span>
            <template v-for="group in graph.groups" :key="group.kind">
              <span v-if="graph.groups.length > 1" class="kind-title col-span-2">
                {{ t(`permissions.ui.explain.kinds.${group.kind}`) }}
              </span>
              <template v-for="role in group.roles" :key="role.id">
                <div
                  :ref="el => place(role.id, el)"
                  class="node self-start"
                  :class="nodeClass(role.status, allowed ? 'allow' : 'deny')"
                  :data-explain-role="role.roleID || 'none'"
                  :data-status="role.status"
                >
                  <span v-if="role.notInGroup" class="font-semibold">
                    {{ t('permissions.ui.explain.role.not-in-group') }}
                  </span>
                  <div v-else class="flex items-center gap-2 min-w-0">
                    <CIconTile
                      v-if="roleTile(role.roleID)"
                      :icon="roleTile(role.roleID).icon"
                      :hue="roleTile(role.roleID).hue"
                      :tile="roleTile(role.roleID).hue ? 'soft' : 'bare'"
                      size="xs"
                      class="shrink-0"
                      data-explain-role-icon
                    />
                    <div class="flex flex-col gap-0.5 min-w-0">
                      <span class="font-semibold whitespace-normal break-words">
                        {{ roleName(role.roleID) }}
                      </span>
                      <span v-if="role.groupID" class="text-caption whitespace-normal break-words">
                        {{
                          t('permissions.ui.explain.role.group', {
                            group: groupName(role.groupID),
                          })
                        }}
                      </span>
                    </div>
                  </div>
                </div>

                <div class="flex flex-col gap-2 min-w-0">
                  <div
                    v-for="r in rulesFor(role.id)"
                    :key="r.id"
                    :ref="el => place(r.id, el)"
                    class="node"
                    :class="nodeClass(r.status, r.rule.access)"
                    :data-explain-rule="r.rule.resource"
                    :data-status="r.status"
                  >
                    <div class="flex flex-wrap items-start gap-x-2 gap-y-1">
                      <span class="font-semibold whitespace-normal break-words min-w-0">
                        {{ scopeLabel(r.rule.resource) }}
                      </span>
                      <CPill
                        class="ms-auto"
                        :tone="r.rule.access === 'allow' ? 'positive' : 'negative'"
                      >
                        {{ t(`permissions.ui.access.${r.rule.access}`) }}
                      </CPill>
                    </div>
                    <span class="text-caption whitespace-normal break-words">
                      {{ t(`permissions.ui.explain.status.${r.status}`) }}
                    </span>
                  </div>
                  <div
                    v-if="role.note"
                    :ref="el => place(noteID(role.id), el)"
                    class="node node-ghost text-caption whitespace-normal break-words"
                    :data-explain-note="role.status"
                  >
                    {{ roleNote(role) }}
                  </div>
                </div>
              </template>
            </template>
          </div>

          <!-- Verdict -->
          <div class="relative z-[1] flex flex-col gap-2 min-w-0">
            <span class="lane-title">{{ t('permissions.ui.explain.lanes.verdict') }}</span>
            <div
              :ref="el => place('verdict', el)"
              class="node"
              :class="allowed ? 'node-allow' : 'node-deny'"
              data-explain-verdict
              :data-access="graph.verdict.access"
            >
              <span class="font-semibold" :class="allowed ? 'text-green-600' : 'text-red-600'">
                {{ verdictLabel }}
              </span>
              <span class="text-caption whitespace-normal break-words">{{ reason }}</span>
            </div>
          </div>

          <svg
            class="absolute inset-0 w-full h-full pointer-events-none overflow-visible"
            aria-hidden="true"
          >
            <path v-for="w in wires" :key="w.key" :d="w.d" fill="none" :class="wireClass(w.kind)" />
          </svg>
        </div>
      </div>

      <CNotice tone="neutral" class="w-full px-4 py-3" data-explain-notes>
        <div class="flex flex-col gap-1.5">
          <span class="font-semibold">{{ t('permissions.ui.explain.notes.title') }}</span>
          <ul class="m-0 p-0 flex flex-col gap-1 list-none text-muted-color">
            <li v-for="note in notes" :key="note" class="flex items-start gap-2">
              <span class="mt-2 size-1 shrink-0 rounded-full bg-current" aria-hidden="true" />
              <span class="min-w-0">{{ note }}</span>
            </li>
          </ul>
        </div>
      </CNotice>
    </div>
  </CDialog>
</template>

<script setup>
import { computed, inject, nextTick, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CDialog from '../dialog/CDialog.vue'
import CLoadingState from '../CLoadingState.vue'
import CNotice from '../CNotice.vue'
import CPill from '../chip/CPill.vue'
import CIconTile from '../card/CIconTile.vue'
import CUserAvatar from '../avatar/CUserAvatar.vue'
import { isHue } from '../../utils/hues'
import { explainGraph, noteID, ruleScope, ruleType } from './explainGraph'

// What decided one evaluated permission: the trace of one operation on one
// resource for a user or a set of roles, drawn as who → roles → rules →
// verdict. A `trace` given is drawn as it is; otherwise it is read from `api`.

const props = defineProps({
  visible: { type: Boolean, default: false },
  api: { type: Object, default: null },
  resource: { type: String, default: '' },
  operation: { type: String, default: '' },
  operationLabel: { type: String, default: '' },
  roleID: { type: Array, default: () => [] },
  userID: { type: String, default: '' },
  who: { type: String, default: '' },
  trace: { type: Object, default: null },
})

const emit = defineEmits(['update:visible'])

const { t, te } = useI18n()
const $SystemAPI = inject('$SystemAPI', null)

const shown = computed({
  get: () => props.visible,
  set: v => emit('update:visible', v),
})

const loading = ref(false)
const failed = ref(false)
const loaded = ref(null)
const roleNames = ref({})
const roleTiles = ref({})
const groupNames = ref({})

const current = computed(() => props.trace || loaded.value)
const graph = computed(() => explainGraph(current.value))
const allowed = computed(() => graph.value.verdict.access === 'allow')

const verdictLabel = computed(() => {
  const outcome = allowed.value ? 'allow' : 'deny'
  if (!graph.value.verdict.scope) return t(`permissions.ui.explain.verdict.${outcome}`)
  return t(`permissions.ui.explain.verdict.${outcome}-scope`, { type: typeLabel(props.resource) })
})

const reason = computed(() => {
  if (graph.value.verdict.scope) {
    return t('permissions.ui.explain.verdict.reason.scope', { type: typeLabel(props.resource) })
  }
  const { resolution, access } = graph.value.verdict
  const key = `permissions.ui.explain.verdict.reason.${resolution}`
  if (resolution && te(key)) return t(key)
  return t(
    `permissions.ui.explain.verdict.reason.${access === 'allow' ? 'allow' : access === 'deny' ? 'deny' : 'no-match'}`,
  )
})

const notes = computed(() => {
  const out = []
  if (!props.userID) out.push(t('permissions.ui.explain.notes.roles-only'))
  out.push(
    t('permissions.ui.explain.notes.session'),
    t('permissions.ui.explain.notes.sign-in'),
    t('permissions.ui.explain.notes.project'),
  )
  return out
})

watch(
  () => [props.visible, props.resource, props.operation, props.userID, props.roleID.join()],
  () => {
    if (props.visible) load()
  },
  { immediate: true },
)

async function load() {
  failed.value = false
  if (props.trace) {
    await names(props.trace)
    return
  }

  if (!props.api) return
  loading.value = true
  try {
    const traces = await props.api.permissionsTrace({
      resource: [props.resource],
      roleID: props.userID ? undefined : props.roleID,
      userID: props.userID || undefined,
      explain: true,
    })
    loaded.value = (traces || []).find(tr => tr.operation === props.operation) || null
    failed.value = !loaded.value
    if (loaded.value) await names(loaded.value)
  } catch {
    failed.value = true
  } finally {
    loading.value = false
  }
}

// Reads the names of the roles and user groups a trace mentions
async function names(trace) {
  if (!$SystemAPI) return
  const roles = new Set()
  const groups = new Set()
  for (const s of trace.steps || []) {
    for (const r of s.roles || []) {
      roles.add(r.roleID)
      if (r.groupID) groups.add(r.groupID)
    }
  }

  const [rr, gg] = await Promise.all([
    Promise.all(
      [...roles]
        .filter(id => !roleNames.value[id])
        .map(roleID =>
          $SystemAPI
            .roleRead({ roleID })
            .then(r => [roleID, r?.name || r?.handle, r?.meta])
            .catch(() => [roleID, null]),
        ),
    ),
    Promise.all(
      [...groups]
        .filter(id => !groupNames.value[id])
        .map(userGroupID =>
          $SystemAPI
            .userGroupRead({ userGroupID })
            .then(g => [userGroupID, g?.name || g?.handle])
            .catch(() => [userGroupID, null]),
        ),
    ),
  ])

  roleNames.value = {
    ...roleNames.value,
    ...Object.fromEntries(rr.filter(([, n]) => n).map(([id, n]) => [id, n])),
  }
  roleTiles.value = {
    ...roleTiles.value,
    ...Object.fromEntries(
      rr
        .filter(([, , meta]) => meta?.icon)
        .map(([id, , meta]) => [id, { icon: meta.icon, hue: isHue(meta.color) ? meta.color : '' }]),
    ),
  }
  groupNames.value = { ...groupNames.value, ...Object.fromEntries(gg.filter(([, n]) => n)) }
}

function roleName(id) {
  return roleNames.value[id] || id
}

// A role's own icon and colour; a role that picked no icon draws none
function roleTile(id) {
  return roleTiles.value[id] || null
}

function groupName(id) {
  return groupNames.value[id] || id
}

// The rules a role matched: the one that counted, then its broader ones
function rulesFor(id) {
  return graph.value.rules.filter(r => r.id === `rule:${id}` || r.id.startsWith(`rule:${id}:`))
}

// What stands in the rules column for a role that matched none
function roleNote(role) {
  return t(`permissions.ui.explain.status.${role.status}`)
}

function typeLabel(resource) {
  const type = ruleType(resource)
  return type.replace(/-/g, ' ') || t('permissions.ui.explain.scope.component')
}

function scopeLabel(resource) {
  const scope = ruleScope(resource, current.value?.resource || props.resource)
  return t(`permissions.ui.explain.scope.${scope}`, { type: typeLabel(resource) })
}

function nodeClass(status, access) {
  if (status === 'decided') return access === 'allow' ? 'node-allow' : 'node-deny'
  if (['not-reached', 'not-counted', 'outranked', 'ignored', 'broader'].includes(status))
    return 'node-dim'
  return ''
}

// Wires between the nodes, drawn once the nodes are laid out
function wireClass(kind) {
  if (kind === 'decide') {
    return `${allowed.value ? 'stroke-green-500' : 'stroke-red-500'} [stroke-width:2.4]`
  }
  return kind === 'dim'
    ? 'stroke-surface-300 [stroke-width:1.5] [stroke-dasharray:4_4]'
    : 'stroke-surface-400 [stroke-width:1.5]'
}

const board = ref(null)
const nodes = new Map()
const wires = ref([])

function place(id, el) {
  if (el) nodes.set(id, el)
  else nodes.delete(id)
}

// A node's box in the board's own layout, unmoved by the dialog's opening
// transform
function boxIn(root, el) {
  let x = 0
  let y = 0
  for (let n = el; n && n !== root; n = n.offsetParent) {
    x += n.offsetLeft
    y += n.offsetTop
  }
  return { left: x, top: y, right: x + el.offsetWidth, height: el.offsetHeight }
}

function draw() {
  const root = board.value
  if (!root) {
    wires.value = []
    return
  }

  wires.value = graph.value.edges.flatMap(({ from, to, kind }, i) => {
    const fromEl = nodes.get(from)
    const toEl = nodes.get(to)
    if (!fromEl || !toEl) return []

    const a = boxIn(root, fromEl)
    const b = boxIn(root, toEl)
    const x1 = a.right
    const y1 = a.top + a.height / 2
    const x2 = b.left
    const y2 = b.top + b.height / 2
    const m = (x1 + x2) / 2
    return [
      { key: `${from}>${to}:${i}`, kind, d: `M${x1},${y1} C${m},${y1} ${m},${y2} ${x2},${y2}` },
    ]
  })
}

let observer = null
watch(
  [graph, board, roleNames, roleTiles, groupNames],
  async () => {
    await nextTick()
    draw()
    if (board.value && !observer && typeof ResizeObserver !== 'undefined') {
      observer = new ResizeObserver(() => draw())
      observer.observe(board.value)
    }
  },
  { flush: 'post' },
)

onBeforeUnmount(() => observer?.disconnect())
</script>

<style scoped>
.lane-title {
  font-size: 0.6875rem;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--p-text-muted-color);
}

.kind-title {
  font-size: 0.625rem;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: var(--p-text-muted-color);
  margin-top: 0.25rem;
}

.node {
  display: flex;
  flex-direction: column;
  gap: 0.125rem;
  min-width: 0;
  padding: 0.5rem 0.625rem;
  font-size: 0.8125rem;
  border-radius: 0.5rem;
  border: 1px solid var(--p-content-border-color);
  background: var(--p-content-background);
}

.node-ghost {
  border-style: dashed;
  background: transparent;
}

.node-dim {
  opacity: 0.6;
  border-style: dashed;
}

.node-deny {
  border-color: var(--p-red-500);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--p-red-500) 18%, transparent);
}

.node-allow {
  border-color: var(--p-green-500);
  box-shadow: 0 0 0 3px color-mix(in srgb, var(--p-green-500) 18%, transparent);
}
</style>
