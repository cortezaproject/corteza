<template>
  <div v-if="!openId" class="flex flex-col gap-3 lg:gap-4" data-test-id="ef-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed && forms.length"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="ef-counts"
      >
        {{ $t(`${BASE}.meetAll`, { count: counts.all, total: forms.length }) }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly" data-test-id="ef-read-only">
      {{ $t(`${BASE}.readOnly`) }}
    </ReadOnlyNotice>

    <CNotice tone="attention" data-test-id="ef-warn">{{ $t(`${BASE}.warn`) }}</CNotice>

    <RegisterToolbar
      v-if="!failed && (loading || forms.length || editable)"
      :searchable="loading || !!forms.length"
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${BASE}.search`)"
      test-id="ef"
    >
      <template v-if="editable" #actions>
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="ef-new"
          @click="open('new')"
        />
      </template>
    </RegisterToolbar>

    <CEmptyState v-if="failed" data-test-id="ef-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CPanel v-if="!failed && !pending && forms.length" data-test-id="ef-rules">
      <span class="text-item-title">{{ $t(`${BASE}.rulesHead`) }}</span>
      <div class="grid gap-2 sm:grid-cols-2 xl:grid-cols-4">
        <div
          v-for="k in REQUIREMENTS"
          :key="k"
          class="flex items-start gap-2.5 min-w-0"
          :data-test-id="`ef-rule-${k}`"
        >
          <i :class="['pi mt-0.5', RULE_ICONS[k]]" aria-hidden="true" />
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2 flex-wrap">
              <span class="text-sm font-medium whitespace-normal break-words">
                {{ $t(`${BASE}.rules.${k}.rule`) }}
              </span>
              <CPill :tone="counts[k] === forms.length ? 'positive' : 'negative'">
                {{ counts[k] }}/{{ forms.length }}
              </CPill>
            </div>
            <div class="text-caption whitespace-normal break-words">
              {{ $t(`${BASE}.rules.${k}.note`) }}
            </div>
          </div>
        </div>
      </div>
    </CPanel>

    <template v-if="!failed">
      <CPanel flush v-if="view === 'list'">
        <DataTable
          :pt="LIST_PT"
          :value="pending ? [] : paged"
          data-key="id"
          row-hover
          :row-class="() => 'cursor-pointer'"
          data-test-id="ef-table"
          @row-click="open($event.data.id)"
        >
          <Column :header="$t(`${BASE}.columns.form`)">
            <template #body="{ data: f }">
              <div class="min-w-0" :data-test-id="`ef-row-${f.id}`">
                <div class="text-item-title whitespace-normal break-words">{{ f.name }}</div>
                <div class="text-caption whitespace-normal break-words">
                  {{ f.url || $t(`${BASE}.noURL`) }}
                </div>
              </div>
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.access`)">
            <template #body="{ data: f }">
              <CTypeChip :icon="ACCESS_ICONS[f.access]" :label="$t(`${BASE}.access.${f.access}`)" />
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.readiness`)">
            <template #body="{ data: f }">
              <CPill :tone="f.tone" :data-test-id="`ef-row-readiness-${f.readiness}`">
                {{ f.readinessLabel }}
              </CPill>
            </template>
          </Column>
          <Column :header="$t(`${BASE}.columns.client`)">
            <template #body="{ data: f }">
              <span class="text-sm whitespace-normal break-words">{{ f.gates[0].value }}</span>
            </template>
          </Column>
          <Column class="w-px">
            <template #header>
              <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
            </template>
            <template #body="{ data: f }">
              <span class="flex justify-end">
                <CItemMenu
                  :items="menuOf(f)"
                  :label="menuLabel(f)"
                  :test-id="`ef-row-menu-${f.id}`"
                />
              </span>
            </template>
          </Column>
          <template #empty>
            <CTableSkeleton v-if="pending" />
            <CEmptyState v-else bare data-test-id="ef-none">
              {{ $t('project.console.register.none') }}
            </CEmptyState>
          </template>
        </DataTable>
      </CPanel>

      <CCardGrid
        v-else-if="pending"
        :min-width="CARD_MIN_WIDTH"
        :max-columns="CARD_COLUMNS"
        loading
      />

      <CCardGrid
        v-else-if="rows.length"
        :min-width="CARD_MIN_WIDTH"
        :max-columns="CARD_COLUMNS"
        data-test-id="ef-grid"
      >
        <CCard
          v-for="f in paged"
          :key="f.id"
          :items="menuOf(f)"
          :menu-label="menuLabel(f)"
          :menu-test-id="`ef-menu-${f.id}`"
          :icon="KIND.icon"
          :hue="KIND.hue"
          clickable
          :data-test-id="`ef-card-${f.id}`"
          @click="open(f.id)"
        >
          <template #title>
            <span class="font-bold whitespace-normal break-words" data-test-id="ef-card-name">
              {{ f.name }}
            </span>
          </template>
          <template #subtitle>
            <span class="whitespace-normal break-words">{{ f.subtitle }}</span>
          </template>
          <template #aside>
            <CPill :tone="f.tone" :data-test-id="`ef-card-readiness-${f.readiness}`">
              {{ f.readinessLabel }}
            </CPill>
          </template>
          <ul class="flex flex-col gap-1.5">
            <li
              v-for="g in f.gates"
              :key="g.key"
              class="flex items-start gap-2 text-sm"
              :data-test-id="`ef-card-gate-${g.key}-${g.met ? 'met' : 'open'}`"
            >
              <i
                class="pi mt-0.5 text-xs"
                :class="g.met ? `pi-check-circle ${MET}` : `pi-times-circle ${OPEN}`"
                aria-hidden="true"
              />
              <span class="text-muted-color shrink-0">{{ g.label }}</span>
              <span class="flex-1 min-w-0 text-end whitespace-normal break-words">
                {{ g.value }}
              </span>
            </li>
          </ul>
          <template #chips>
            <CTypeChip :icon="ACCESS_ICONS[f.access]" :label="$t(`${BASE}.access.${f.access}`)" />
          </template>
          <template #footer>
            <span
              class="flex-1 min-w-0 whitespace-normal break-words"
              data-test-id="ef-card-source"
            >
              {{ f.sourceLabel }}
            </span>
          </template>
        </CCard>
      </CCardGrid>

      <CEmptyState v-else-if="forms.length" data-test-id="ef-none">
        {{ $t('project.console.register.none') }}
      </CEmptyState>

      <CEmptyState v-if="!pending && !forms.length" data-test-id="ef-empty">
        {{ $t(`${BASE}.${editable ? 'empty' : 'emptyReadOnly'}`) }}
      </CEmptyState>

      <RegisterPager :pages="pages" test-id="ef" />
    </template>
  </div>

  <ExternalFormPanel
    v-else-if="openId === 'new' || openForm"
    :external-form="openForm"
    :editable="openForm ? editable && openForm.canUpdate : editable"
    :deletable="editable && !!openForm?.canDelete"
    :clients="clients"
    :members="members"
    :write="writeForm"
    :reload="() => store.load(project)"
    @back="close"
    @created="f => replace(f.id)"
    @delete="remove"
  />

  <PanelMissing
    v-else-if="!loading"
    :back-label="$t(`${BASE}.back`)"
    back-test-id="ef-back"
    @back="close"
  />
</template>

<script setup>
import {
  components,
  hue,
  resourceKind,
  useConfirmDelete,
  useHeldLoading,
  useClientPages,
} from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  externalFormPayload,
  openRequirements,
  readinessOf,
  REQUIREMENTS,
  requiredControls,
  requirementCounts,
} from '../../config/externalForms'
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { listedName } from '../../config/people'
import { textMatches } from '../../config/registerFilters'
import { useAreaCapability, useReadOnlyLine } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { useAuthClientsStore } from '../../stores/authClients'
import { useConsoleStore } from '../../stores/console'
import { useExternalFormsStore } from '../../stores/externalForms'
import { stampOf } from '../../composables/usePaneForm'
import { useItemMenu } from '../../composables/useItemMenu'
import PanelMissing from '../shared/PanelMissing.vue'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import SectionLead from '../shared/SectionLead.vue'
import ExternalFormPanel from './ExternalFormPanel.vue'

// Build › External Forms: the forms this version's end-users fill in that are
// built outside @Human, as cards or a list, each with the four requirements it
// has to meet before it goes live: an auth client it may reach @Human through,
// the security controls its access needs, its source kept here and a named
// maintainer. Only a draft's forms change; a form opens in the pane.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
  editable: { type: Boolean, default: false },
})

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.externalForms'
const KIND = resourceKind('system:project-external-form')
const ACCESS_ICONS = { public: 'pi pi-globe', signin: 'pi pi-lock' }
const RULE_ICONS = {
  auth: 'pi-key',
  sec: 'pi-shield',
  code: 'pi-box',
  maint: 'pi-wrench',
}
const MET = hue('green').text
const OPEN = hue('red').text

const {
  CCard,
  CCardGrid,
  CItemMenu,
  CEmptyState,
  CNotice,
  CPanel,
  CPill,
  CTableSkeleton,
  CTypeChip,
} = components
const { t } = useI18n()
const $toast = inject('$toast', null)
const store = useExternalFormsStore()
const clientsStore = useAuthClientsStore()
const consoleStore = useConsoleStore()
const { confirmDelete } = useConfirmDelete()

const loading = ref(true)
const pending = useHeldLoading(loading)
const failed = ref(false)

const mayEdit = useAreaCapability(() => props.project, 'build.externalForms', 'edit')
const editable = computed(() => props.editable && mayEdit.value)
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  mayEdit,
)

const forms = computed(() => store.formsFor(props.project))
const clients = computed(() => clientsStore.clientsFor(props.project))
const members = computed(() => consoleStore.membersFor(props.project))

const counts = computed(() => requirementCounts(forms.value))

const query = ref('')
const filter = ref({ readiness: '', access: '' })

const filters = computed(() => [
  {
    key: 'readiness',
    quick: true,
    label: t(`${BASE}.columns.readiness`),
    all: t(`${BASE}.anyReadiness`),
    options: ['ready', 'open'].map(value => ({
      value,
      label: t(`${BASE}.readiness.${value}`),
      count: forms.value.filter(f => readinessOf(f) === value).length,
    })),
  },
  {
    key: 'access',
    label: t(`${BASE}.columns.access`),
    all: t(`${BASE}.anyAccess`),
    options: ['public', 'signin'].map(value => ({
      value,
      label: t(`${BASE}.access.${value}`),
      icon: ACCESS_ICONS[value],
      count: forms.value.filter(f => f.access === value).length,
    })),
  },
])

const nameOfClient = id => clients.value.find(c => c.id === id)?.name || id
const nameOfMember = id =>
  listedName(
    id,
    uid => members.value.find(m => m.id === uid) || consoleStore.userById(uid),
    t('project.console.people.hidden'),
  )

// Each requirement of a saved form as a card's row: what it is and its value.
const gateRows = f =>
  f.requirements.map(r => {
    const G = `project.console.${['code', 'maint'].includes(r.key) ? 'external' : 'externalForms'}.cardGate.${r.key}`
    let value = ''
    if (r.key === 'auth') {
      value =
        r.reason === 'missing'
          ? t(`${G}.missing`)
          : t(`${G}.${r.met ? 'met' : 'machine'}`, { name: nameOfClient(f.clientID) })
    } else if (r.key === 'sec') {
      const total = requiredControls(f.access).length
      value = r.met ? t(`${G}.met`, { total }) : t(`${G}.open`, { count: r.missing.length, total })
    } else if (r.key === 'code') {
      value = r.met ? f.source.version : t(`${G}.open`)
    } else {
      const mt = f.maintainer
      value = r.met ? (mt.type === 'person' ? nameOfMember(mt.userID) : mt.name) : t(`${G}.open`)
    }
    return { key: r.key, met: r.met, label: t(`${BASE}.rules.${r.key}.label`), value }
  })

const rows = computed(() =>
  forms.value
    .filter(f => !filter.value.readiness || readinessOf(f) === filter.value.readiness)
    .filter(f => !filter.value.access || f.access === filter.value.access)
    .filter(f => textMatches(query.value, f.name, f.url, f.description))
    .map(f => {
      const n = openRequirements(f.requirements)
      const readiness = readinessOf(f)
      return {
        ...f,
        subtitle: `${t(`${BASE}.access.${f.access}`)} · ${f.url || t(`${BASE}.noURL`)}`,
        readiness,
        readinessLabel: n
          ? t('project.console.external.open', { count: n }, n)
          : t(`${BASE}.readiness.ready`),
        tone: n ? 'negative' : 'positive',
        gates: gateRows(f),
        sourceLabel: f.source.version
          ? t(`${BASE}.sourceVersion`, { version: f.source.version })
          : t(`${BASE}.noSource`),
      }
    }),
)

const pages = useClientPages(rows, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    await Promise.all([store.load(props.project), clientsStore.load(props.project).catch(() => {})])
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(
  () => props.project?.projectID,
  (id, was) => id !== was && load(),
)

// --- the pane --------------------------------------------------------------

const { openId, open, replace, close } = useOpenPanel()

const openForm = computed(() =>
  openId.value && openId.value !== 'new'
    ? forms.value.find(f => f.id === openId.value) || null
    : null,
)

// Stores the pane's form: a new external form, or the open one stamped with
// the version it was opened at.
const writeForm = (form, opts) => {
  const projectID = props.project.projectID
  const externalForm = openForm.value
  return externalForm
    ? store.update(props.project, {
        ...externalFormPayload(form, { projectID, externalForm }),
        updatedAt: stampOf(externalForm, opts),
      })
    : store.create(props.project, externalFormPayload(form, { projectID }))
}

const remove = f =>
  confirmDelete({
    header: t(`${BASE}.deleteHeader`),
    message: t(`${BASE}.deleteConfirm`, { name: f.name }),
    acceptProps: { label: t(`${BASE}.delete`), 'data-test-id': 'ef-delete-confirm' },
    onConfirm: async () => {
      try {
        await store.remove(props.project, f.id)
        if (openId.value === f.id) close()
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.deleteFailed`))(err)
      }
    },
  })

// An external form's ⋮: Permissions, then Delete on an editable version.
const itemMenu = useItemMenu()
const menuLabel = f => itemMenu.label(f.name)
const menuOf = itemMenu.registerMenu({
  type: 'corteza::system:project-external-form',
  idOf: f => f.id,
  nameOf: f => f.name,
  editable,
  canDelete: f => !!f.canDelete,
  onDelete: remove,
})
</script>
