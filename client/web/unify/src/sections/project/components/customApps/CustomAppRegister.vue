<template>
  <CustomAppEditor
    v-if="openId"
    :key="openId"
    :project="project"
    :applicationID="openId"
    :editable="editable"
    @close="close"
    @saved="load"
    @deleted="onDeleted"
  />

  <div v-else class="flex flex-col gap-3 lg:gap-4" data-test-id="ca-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="ca-counts"
      >
        {{ $t(`${BASE}.count`, { count: apps.length }, apps.length) }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly && !failed" data-test-id="ca-read-only">
      {{ $t('project.console.customApps.readOnly') }}
    </ReadOnlyNotice>

    <RegisterToolbar
      v-if="!failed && (loading || apps.length || editable)"
      :searchable="loading || !!apps.length"
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${BASE}.search`)"
      test-id="ca"
    >
      <template v-if="editable" #actions>
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          :loading="creating"
          data-test-id="ca-new"
          @click="createApp"
        />
      </template>
    </RegisterToolbar>

    <CCardGrid :min-width="CARD_MIN_WIDTH" :max-columns="CARD_COLUMNS" v-if="loading" loading />

    <CEmptyState v-else-if="failed" data-test-id="ca-failed">
      {{ $t(`${BASE}.loadFailed`) }}
    </CEmptyState>

    <CEmptyState v-else-if="!apps.length" data-test-id="ca-empty">
      <div class="flex flex-col items-center gap-3 max-w-xl mx-auto">
        <span class="font-semibold text-color">{{ $t(`${BASE}.empty.title`) }}</span>
        <span class="whitespace-normal break-words">{{ $t(`${BASE}.empty.body`) }}</span>
        <span v-if="editable" class="whitespace-normal break-words">
          {{ $t(`${BASE}.empty.create`) }}
        </span>
      </div>
    </CEmptyState>

    <CEmptyState v-else-if="!rows.length" data-test-id="ca-none">
      {{ $t('project.console.register.none') }}
    </CEmptyState>

    <CPanel v-else-if="view === 'list'" flush>
      <DataTable
        :pt="LIST_PT"
        :value="paged"
        data-key="applicationID"
        row-hover
        :row-class="() => 'cursor-pointer'"
        data-test-id="ca-table"
        @row-click="open($event.data.applicationID)"
      >
        <Column :header="$t(`${BASE}.columns.app`)">
          <template #body="{ data: c }">
            <CEntityLabel
              lift
              size="sm"
              :icon="c.tile.icon"
              :hue="c.tile.hue"
              :subtitle="updatedOf(c.facts)"
              :data-test-id="`ca-row-${c.applicationID}`"
            >
              <template #title>
                <span class="inline-flex flex-wrap items-center gap-1.5">
                  <span data-test-id="ca-row-name">{{ c.facts.name }}</span>
                  <CLabelList :labels="c.facts.labels" :projectID="project.projectID" small />
                </span>
              </template>
            </CEntityLabel>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.status`)">
          <template #body="{ data: c }">
            <CPill :tone="c.facts.enabled ? 'positive' : 'neutral'" data-test-id="ca-row-status">
              {{ $t(`${BASE}.status.${c.facts.enabled ? 'enabled' : 'disabled'}`) }}
            </CPill>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.modules`)">
          <template #body="{ data: c }">
            <div v-if="c.facts.modules.length" class="flex flex-wrap gap-1.5">
              <CPill
                v-for="m in c.facts.modules"
                :key="m.handle"
                variant="outline"
                :tone="m.writes ? 'attention' : 'plain'"
              >
                {{ m.writes ? $t(`${BASE}.writes`, { name: m.name }) : m.name }}
              </CPill>
            </div>
            <span v-else class="text-sm text-muted-color">{{ $t(`${BASE}.noModules`) }}</span>
          </template>
        </Column>
        <Column class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: c }">
            <span class="flex justify-end">
              <CItemMenu
                :items="menuOf(c)"
                :label="menuLabel(c)"
                :test-id="`ca-row-menu-${c.applicationID}`"
              />
            </span>
          </template>
        </Column>
      </DataTable>
    </CPanel>

    <CCardGrid
      :min-width="CARD_MIN_WIDTH"
      :max-columns="CARD_COLUMNS"
      v-else
      data-test-id="ca-grid"
    >
      <CCard
        v-for="c in paged"
        :key="c.applicationID"
        :items="menuOf(c)"
        :menu-label="menuLabel(c)"
        :menu-test-id="`ca-menu-${c.applicationID}`"
        :icon="c.tile.icon"
        :hue="c.tile.hue"
        clickable
        :data-test-id="`ca-card-${c.applicationID}`"
        @click="open(c.applicationID)"
      >
        <template #title>
          <span class="inline-flex flex-wrap items-center gap-1.5">
            <span data-test-id="ca-card-name">{{ c.facts.name }}</span>
            <CLabelList :labels="c.facts.labels" :projectID="project.projectID" small />
          </span>
        </template>
        <template #subtitle>
          <span>{{ $t(`${BASE}.kind`) }}</span>
        </template>
        <template #aside>
          <CPill :tone="c.facts.enabled ? 'positive' : 'neutral'" data-test-id="ca-card-status">
            {{ $t(`${BASE}.status.${c.facts.enabled ? 'enabled' : 'disabled'}`) }}
          </CPill>
        </template>
        <span data-test-id="ca-card-reads">
          {{ c.facts.modules.length ? $t(`${BASE}.reads`) : $t(`${BASE}.noModules`) }}
        </span>
        <template v-if="c.facts.modules.length" #chips>
          <CPill
            v-for="m in c.facts.modules"
            :key="m.handle"
            variant="outline"
            :tone="m.writes ? 'attention' : 'plain'"
            :data-test-id="`ca-card-module-${m.handle}`"
          >
            {{ m.writes ? $t(`${BASE}.writes`, { name: m.name }) : m.name }}
          </CPill>
        </template>
        <template #meta>
          <span data-test-id="ca-card-updated">{{ updatedOf(c.facts) }}</span>
        </template>
      </CCard>
    </CCardGrid>

    <RegisterPager :pages="pages" test-id="ca" />
  </div>
</template>

<script setup>
import { CARD_COLUMNS, CARD_MIN_WIDTH, LIST_PT } from '../../config/projects'
import { components, useClientPages, useConfirmDelete } from '@planetcrust/human-vue'
import { cardTile } from '@/utils/itemNav'
import { computed, inject, onMounted, ref } from 'vue'
import { useEditOrUpdate, useReadOnlyLine } from '../../composables/useAreaCapability'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  appRoute,
  customAppFacts,
  customAppUpdatePayload,
  newCustomAppPayload,
  nextCustomAppNumber,
  sortCustomApps,
} from '../../config/customApps'
import { useItemMenu } from '../../composables/useItemMenu'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { statusFilter, textMatches } from '../../config/registerFilters'
import { relativeTime } from '../../utils/time'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import CustomAppEditor from './CustomAppEditor.vue'
import { listAll } from '@/utils/listAll'

// Build › Custom apps: the custom applications of the shown version as cards or rows,
// each with its labels, the modules its source reads (and changes), whether it
// is enabled and when its source last changed. A card opens the app's editor
// in place (`?panel=`); its open action serves the app in a new tab. On the
// draft, New app creates one in the version and Disable / Enable takes one out
// of its members' app menu or puts it back.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

// Build › Custom apps by the matrix, or update on the project.
const mayEdit = useEditOrUpdate(() => props.project, ['build.customApp'])
const editable = computed(() => props.editable && mayEdit.value)
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  mayEdit,
)

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.customApps'

const { CCard, CCardGrid, CEmptyState, CEntityLabel, CItemMenu, CLabelList, CPanel, CPill } =
  components
const { t, locale } = useI18n()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()

const apps = ref([])
const modules = ref([])
const loading = ref(true)
const failed = ref(false)
const busy = ref('')
const creating = ref(false)

const { openId, open, close } = useOpenPanel()

const projectID = computed(() => String(props.project.projectID))
const namespaceID = computed(() => String(props.project?.config?.namespaceID || ''))

const all = computed(() =>
  sortCustomApps(apps.value).map(a => ({
    applicationID: String(a.applicationID),
    facts: customAppFacts(a, modules.value),
    canGrant: !!a.canGrant,
    canDelete: !!a.canDeleteApplication,
    tile: cardTile({
      icon: a.meta?.icon,
      color: a.meta?.color,
      kind: 'system:application',
      active: !!a.enabled,
    }),
  })),
)

const query = ref('')
const filter = ref({ status: '' })

const statusKey = facts => (facts.enabled ? 'enabled' : 'disabled')

const filters = computed(() => [
  statusFilter({
    quick: true,
    label: t(`${BASE}.statusLabel`),
    all: t('project.console.register.allStatuses'),
    items: all.value,
    statusOf: r => statusKey(r.facts),
    labelOf: key => t(`${BASE}.status.${key}`),
    order: ['enabled', 'disabled'],
  }),
])

const rows = computed(() =>
  all.value.filter(
    r =>
      (!filter.value.status || statusKey(r.facts) === filter.value.status) &&
      textMatches(query.value, r.facts.name, ...r.facts.modules.map(m => m.name)),
  ),
)

const pages = useClientPages(rows, { resetOn: () => [query.value, filter.value] })
const paged = pages.rows

const updatedOf = facts =>
  facts.updatedAt
    ? t(`${BASE}.updated`, { when: relativeTime(facts.updatedAt, locale.value) })
    : t(`${BASE}.noSource`)

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const [list, mods] = await Promise.all([
      listAll($SystemAPI, 'applicationList', { projectID: projectID.value, limit: 1000 }),
      namespaceID.value
        ? listAll($ComposeAPI, 'moduleList', { namespaceID: namespaceID.value, limit: 1000 }).catch(
            () => ({ set: [] }),
          )
        : { set: [] },
    ])
    apps.value = list?.set || []
    modules.value = mods?.set || []
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    loading.value = false
  }
}

onMounted(load)

const openApp = c => {
  const { href } = router.resolve(appRoute(c))
  window.open(href, '_blank')
}

// Disabling takes the app out of every member's app menu and closes it to
// them; enabling gives it back. The app stays in the version either way.
const toggle = async c => {
  if (busy.value) return
  const app = apps.value.find(a => String(a.applicationID) === c.applicationID)
  if (!app) return
  busy.value = c.applicationID
  try {
    const saved = await $SystemAPI.applicationUpdate(
      customAppUpdatePayload({ ...app, enabled: !app.enabled }),
    )
    apps.value = apps.value.map(a => (a === app ? saved : a))
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.toggleFailed`))(err)
  } finally {
    busy.value = ''
  }
}

// A new app takes the next free "App n" name; a second save gives it its URL,
// which the server sets only once the application has an ID.
const createApp = async () => {
  if (creating.value) return
  creating.value = true
  try {
    const nameOf = n => t(`${BASE}.newName`, { n })
    const name = nameOf(nextCustomAppNumber(apps.value, nameOf))
    const created = await $SystemAPI.applicationCreate(
      newCustomAppPayload({ projectID: projectID.value, name }),
    )
    const app = await $SystemAPI.applicationUpdate(customAppUpdatePayload(created))
    apps.value = [...apps.value, app]
    open(String(app.applicationID))
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.createFailed`))(err)
  } finally {
    creating.value = false
  }
}

// Deletes an app from its card or row once confirmed.
const removeOf = c =>
  confirmDelete({
    message: t(`${BASE}.editor.deleteConfirm`, {
      name: c.facts.name || t(`${BASE}.editor.untitled`),
    }),
    onConfirm: async () => {
      try {
        await $SystemAPI.applicationDelete({ applicationID: c.applicationID })
        apps.value = apps.value.filter(a => String(a.applicationID) !== c.applicationID)
      } catch (err) {
        $toast?.toastErrorHandler(t(`${BASE}.editor.deleteFailed`))(err)
      }
    },
  })

// An app's ⋮: Enable or Disable on an editable version and Open app, then
// Permissions and Delete.
const itemMenu = useItemMenu()
const menuLabel = c => itemMenu.label(c.facts.name || t(`${BASE}.editor.untitled`))
const menuOf = c => {
  const on = c.facts.enabled
  return [
    ...(editable.value
      ? [
          {
            key: 'toggle',
            label: t(`${BASE}.${on ? 'disable' : 'enable'}`),
            icon: on ? 'pi pi-eye-slash' : 'pi pi-eye',
            hint: t(`${BASE}.${on ? 'disableHint' : 'enableHint'}`),
            command: () => toggle(c),
          },
        ]
      : []),
    {
      key: 'open',
      label: t(`${BASE}.openApp`),
      icon: 'pi pi-external-link',
      hint: t(`${BASE}.openHint`),
      command: () => openApp(c),
    },
    ...itemMenu.tail({
      resource: `corteza::system:application/${c.applicationID}`,
      name: c.facts.name || t(`${BASE}.editor.untitled`),
      canGrant: c.canGrant,
      onDelete: editable.value && c.canDelete ? () => removeOf(c) : null,
    }),
  ]
}

const onDeleted = () => {
  apps.value = apps.value.filter(a => String(a.applicationID) !== openId.value)
  close()
}
</script>
