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

  <div v-else class="p-5 flex flex-col gap-4" data-test-id="ca-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading && !failed"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="ca-counts"
      >
        {{ $t(`${BASE}.count`, { count: apps.length }, apps.length) }}
      </span>
    </SectionLead>

    <RegisterToolbar
      v-if="!loading && !failed && apps.length"
      v-model:filter="filter"
      v-model:query="query"
      :filters="filters"
      :search-placeholder="$t(`${BASE}.search`)"
      :shown="$t('project.console.register.shown', { shown: rows.length, total: apps.length })"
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
        <Button
          :label="$t(`${BASE}.link`)"
          icon="pi pi-link"
          size="small"
          severity="secondary"
          data-test-id="ca-link"
          @click="openLink"
        />
      </template>
    </RegisterToolbar>

    <div v-else-if="editable && !loading && !failed" class="flex gap-2" data-test-id="ca-toolbar">
      <Button
        :label="$t(`${BASE}.new`)"
        icon="pi pi-plus"
        size="small"
        :loading="creating"
        data-test-id="ca-new"
        @click="createApp"
      />
      <Button
        :label="$t(`${BASE}.link`)"
        icon="pi pi-link"
        size="small"
        severity="secondary"
        data-test-id="ca-link"
        @click="openLink"
      />
    </div>

    <CCardGrid :card-width="CARD_WIDTH" v-if="loading" loading />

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

    <CCardGrid :card-width="CARD_WIDTH" v-else data-test-id="ca-grid">
      <CCard
        v-for="c in rows"
        :key="c.applicationID"
        :icon="ICON"
        :hue="c.facts.enabled ? 'teal' : 'gray'"
        clickable
        :data-test-id="`ca-card-${c.applicationID}`"
        @click="open(c.applicationID)"
      >
        <template #title>
          <span data-test-id="ca-card-name">{{ c.facts.name }}</span>
        </template>
        <template #subtitle>
          <span>{{ $t(`${BASE}.kind`) }}</span>
        </template>
        <template #aside>
          <CPill :tone="c.facts.enabled ? 'green' : 'neutral'" data-test-id="ca-card-status">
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
            :tone="m.writes ? 'amber' : 'plain'"
            :data-test-id="`ca-card-module-${m.handle}`"
          >
            {{ m.writes ? $t(`${BASE}.writes`, { name: m.name }) : m.name }}
          </CPill>
        </template>
        <template #meta>
          <span data-test-id="ca-card-updated">{{ updatedOf(c.facts) }}</span>
        </template>
        <template #actions>
          <Button
            v-if="editable"
            v-tooltip.bottom="$t(`${BASE}.unlinkHint`)"
            :label="$t(`${BASE}.unlink`)"
            icon="pi pi-times"
            severity="secondary"
            text
            size="small"
            :loading="busy === c.applicationID"
            data-test-id="ca-card-unlink"
            @click.stop="unlink(c)"
          />
          <Button
            v-tooltip.bottom="$t(`${BASE}.openHint`)"
            icon="pi pi-external-link"
            severity="secondary"
            text
            size="small"
            :aria-label="$t(`${BASE}.openHint`)"
            data-test-id="ca-card-open"
            @click.stop="openApp(c)"
          />
        </template>
      </CCard>
    </CCardGrid>

    <Dialog
      v-model:visible="linking"
      modal
      :header="$t(`${BASE}.dialog.title`)"
      :style="{ width: '34rem' }"
      data-test-id="ca-dialog"
    >
      <div class="flex flex-col gap-4">
        <p class="text-sm text-muted-color whitespace-normal break-words">
          {{ $t(`${BASE}.dialog.lead`) }}
        </p>

        <div v-if="candidatesLoading" class="flex justify-center py-6">
          <ProgressSpinner />
        </div>

        <p
          v-else-if="!candidates.length"
          class="text-sm text-color whitespace-normal break-words"
          data-test-id="ca-dialog-none"
        >
          {{ $t(`${BASE}.dialog.none`) }}
        </p>

        <div v-else class="flex flex-col gap-2" data-test-id="ca-dialog-options">
          <label
            v-for="a in candidates"
            :key="a.applicationID"
            class="flex items-start gap-3 rounded-lg border px-3 py-2 cursor-pointer"
            :class="picked === String(a.applicationID) ? 'border-primary' : 'border-surface'"
            :data-test-id="`ca-dialog-option-${a.applicationID}`"
          >
            <RadioButton
              v-model="picked"
              :value="String(a.applicationID)"
              :input-id="`ca-option-${a.applicationID}`"
            />
            <span class="flex flex-col min-w-0">
              <span class="text-sm font-semibold text-color whitespace-normal break-words">
                {{ customAppName(a) }}
              </span>
              <span class="text-xs text-muted-color whitespace-normal break-words">
                {{ candidateDesc(a) }}
              </span>
            </span>
          </label>
        </div>
      </div>

      <template #footer>
        <Button
          :label="$t(`${BASE}.dialog.cancel`)"
          severity="secondary"
          text
          data-test-id="ca-dialog-cancel"
          @click="linking = false"
        />
        <Button
          :label="$t(`${BASE}.dialog.confirm`)"
          icon="pi pi-link"
          :disabled="!picked"
          :loading="!!busy && busy === picked"
          data-test-id="ca-dialog-confirm"
          @click="link"
        />
      </template>
    </Dialog>
  </div>
</template>

<script setup>
import { CARD_WIDTH } from '../../config/projects'
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import {
  appRoute,
  chainNamespaceIDs,
  customAppFacts,
  customAppName,
  customAppUpdatePayload,
  linkableApps,
  newCustomAppPayload,
  nextCustomAppNumber,
  sortCustomApps,
} from '../../config/customApps'
import { useOpenRecord } from '../../composables/useOpenRecord'
import { statusFilter, textMatches } from '../../config/registerFilters'
import { useConsoleStore } from '../../stores/console'
import { relativeTime } from '../../utils/time'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'
import CustomAppEditor from './CustomAppEditor.vue'

// Build › Custom web app: the custom applications of the shown version as
// cards, each with the modules its source reads (and changes), whether it is
// enabled and when its source last changed. A card opens the app's editor in
// place (`?record=`); its open action serves the app in a new tab. On the
// draft, New app creates one in the version, Link an app adds one of the
// instance's custom applications and Unlink gives one back to no project.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  lead: { type: String, default: '' },
})

defineOptions({ inheritAttrs: false })

const ICON = 'pi pi-window-maximize'
const BASE = 'project.console.customApps'

const { CCard, CCardGrid, CEmptyState, CPill } = components
const { t, locale } = useI18n()
const router = useRouter()
const $SystemAPI = inject('$SystemAPI')
const $ComposeAPI = inject('$ComposeAPI')
const $toast = inject('$toast', null)
const store = useConsoleStore()

const apps = ref([])
const modules = ref([])
const loading = ref(true)
const failed = ref(false)
const busy = ref('')
const creating = ref(false)

const { openId, open, close } = useOpenRecord()

const linking = ref(false)
const candidates = ref([])
const candidatesLoading = ref(false)
const picked = ref('')

const projectID = computed(() => String(props.project.projectID))
const namespaceID = computed(() => String(props.project?.config?.namespaceID || ''))

const all = computed(() =>
  sortCustomApps(apps.value).map(a => ({
    applicationID: String(a.applicationID),
    facts: customAppFacts(a, modules.value),
  })),
)

const query = ref('')
const filter = ref({ status: '' })

const statusKey = facts => (facts.enabled ? 'enabled' : 'disabled')

const filters = computed(() => [
  statusFilter({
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

const updatedOf = facts =>
  facts.updatedAt
    ? t(`${BASE}.updated`, { when: relativeTime(facts.updatedAt, locale.value) })
    : t(`${BASE}.noSource`)

const candidateDesc = a => {
  const ns = a.sourceMeta?.namespace
  const n = (a.sourceMeta?.modules || []).length
  return ns
    ? t(`${BASE}.dialog.declares`, {
        namespace: ns,
        modules: t(`${BASE}.moduleCount`, { count: n }, n),
      })
    : t(`${BASE}.dialog.noNamespace`)
}

const load = async () => {
  loading.value = true
  failed.value = false
  try {
    const [list, mods] = await Promise.all([
      $SystemAPI.applicationList({ projectID: projectID.value, limit: 1000 }),
      namespaceID.value
        ? $ComposeAPI
            .moduleList({ namespaceID: namespaceID.value, limit: 1000 })
            .catch(() => ({ set: [] }))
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

const openLink = async () => {
  linking.value = true
  picked.value = ''
  candidatesLoading.value = true
  try {
    const [all, versions] = await Promise.all([
      $SystemAPI.applicationList({ limit: 1000 }),
      store.listRevisions(projectID.value).catch(() => [props.project]),
    ])
    candidates.value = linkableApps(all?.set || [], [
      namespaceID.value,
      ...chainNamespaceIDs(versions),
    ])
  } catch (err) {
    candidates.value = []
    $toast?.toastErrorHandler(t(`${BASE}.loadFailed`))(err)
  } finally {
    candidatesLoading.value = false
  }
}

const link = async () => {
  if (!picked.value || busy.value) return
  busy.value = picked.value
  try {
    await $SystemAPI.applicationLink({ applicationID: picked.value, projectID: projectID.value })
    linking.value = false
    await load()
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.linkFailed`))(err)
  } finally {
    busy.value = ''
  }
}

const unlink = async c => {
  if (busy.value) return
  busy.value = c.applicationID
  try {
    await $SystemAPI.applicationUnlink({ applicationID: c.applicationID })
    apps.value = apps.value.filter(a => String(a.applicationID) !== c.applicationID)
  } catch (err) {
    $toast?.toastErrorHandler(t(`${BASE}.unlinkFailed`))(err)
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

const onDeleted = () => {
  apps.value = apps.value.filter(a => String(a.applicationID) !== openId.value)
  close()
}
</script>
