<template>
  <div class="flex flex-col gap-3" data-test-id="knowledge-sources">
    <div class="flex flex-wrap items-center gap-2">
      <Button
        :label="t('agent.editor.knowledgeBases.sources.upload')"
        icon="pi pi-upload"
        severity="secondary"
        size="small"
        :loading="uploading"
        :disabled="disabled"
        data-test-id="knowledge-sources-upload"
        @click="fileInput?.click()"
      />
      <Button
        :label="t('agent.editor.knowledgeBases.sources.addPage')"
        icon="pi pi-globe"
        severity="secondary"
        size="small"
        :disabled="disabled || adding"
        data-test-id="knowledge-sources-add-page"
        @click="pageFormOpen = !pageFormOpen"
      />
      <input
        ref="fileInput"
        type="file"
        class="hidden"
        multiple
        :accept="ACCEPT"
        data-test-id="knowledge-sources-file"
        @change="onFiles"
      />
    </div>

    <div v-if="pageFormOpen" class="flex gap-2">
      <InputText
        v-model="pageAddress"
        class="flex-1"
        type="url"
        :placeholder="t('agent.editor.knowledgeBases.sources.pagePlaceholder')"
        data-test-id="knowledge-sources-page-address"
        @keydown.enter.prevent="addPage"
      />
      <Button
        :label="t('general.label.add')"
        size="small"
        :loading="adding"
        :disabled="!pageAddress.trim()"
        data-test-id="knowledge-sources-page-add"
        @click="addPage"
      />
    </div>

    <CNotice v-if="actionError" tone="negative">{{ actionError }}</CNotice>

    <CLoadingState v-if="loading && !sources.length" />
    <CEmptyState
      v-else-if="!sources.length"
      size="sm"
      :title="t('agent.editor.knowledgeBases.sources.empty')"
    />
    <ul v-else class="flex flex-col gap-2">
      <li
        v-for="s in sources"
        :key="s.knowledgeSourceID"
        class="flex items-start gap-3 p-3 border border-surface rounded-lg"
        data-test-id="knowledge-source"
      >
        <CTypeChip
          :icon="s.kind === 'url' ? 'pi pi-globe' : 'pi pi-file'"
          :label="
            t(`agent.editor.knowledgeBases.sources.kind.${s.kind === 'url' ? 'url' : 'file'}`)
          "
        />
        <div class="flex flex-col gap-0.5 flex-1 min-w-0">
          <span class="text-item-title whitespace-normal break-words">
            {{ s.title || s.url }}
          </span>
          <span
            v-if="s.kind === 'url' && s.title && s.url"
            class="text-caption whitespace-normal break-all"
          >
            {{ s.url }}
          </span>
          <CFieldMessage v-if="s.status === 'failed' && s.error">{{ s.error }}</CFieldMessage>
        </div>
        <CPill :tone="statusTone(s.status)" data-test-id="knowledge-source-status">
          {{ statusLabel(s) }}
        </CPill>
        <div class="flex items-center gap-1 shrink-0">
          <Button
            v-tooltip.top="t('agent.editor.knowledgeBases.sources.refresh')"
            icon="pi pi-refresh"
            severity="secondary"
            text
            size="small"
            :aria-label="t('agent.editor.knowledgeBases.sources.refresh')"
            :loading="busy[s.knowledgeSourceID] === 'refresh'"
            :disabled="disabled || !!busy[s.knowledgeSourceID]"
            @click="refresh(s)"
          />
          <Button
            v-tooltip.top="t('agent.editor.knowledgeBases.sources.remove')"
            icon="pi pi-trash"
            severity="danger"
            text
            size="small"
            :aria-label="t('agent.editor.knowledgeBases.sources.remove')"
            :loading="busy[s.knowledgeSourceID] === 'remove'"
            :disabled="disabled || !!busy[s.knowledgeSourceID]"
            data-test-id="knowledge-source-remove"
            @click="remove(s)"
          />
        </div>
      </li>
    </ul>

    <CFormGroup :label="t('agent.editor.knowledgeBases.search.label')" input-id="knowledge-search">
      <div class="flex gap-2">
        <InputText
          id="knowledge-search"
          v-model="query"
          class="flex-1"
          :placeholder="t('agent.editor.knowledgeBases.search.placeholder')"
          data-test-id="knowledge-search-query"
          @keydown.enter.prevent="search"
        />
        <Button
          :label="t('agent.editor.knowledgeBases.search.run')"
          icon="pi pi-search"
          severity="secondary"
          size="small"
          :loading="searching"
          :disabled="!query.trim()"
          data-test-id="knowledge-search-run"
          @click="search"
        />
      </div>
      <small class="text-description">{{ t('agent.editor.knowledgeBases.search.help') }}</small>
    </CFormGroup>

    <template v-if="hits">
      <CEmptyState
        v-if="!hits.length"
        size="sm"
        :title="t('agent.editor.knowledgeBases.search.none')"
      />
      <ol v-else class="flex flex-col gap-2" data-test-id="knowledge-search-hits">
        <li
          v-for="(h, i) in hits"
          :key="i"
          class="flex flex-col gap-1 ps-3 border-s-2 border-primary"
          data-test-id="knowledge-search-hit"
        >
          <span class="text-body whitespace-normal break-words">{{ h.text }}</span>
          <span class="text-caption whitespace-normal break-words">
            {{ hitPlace(h) }}
          </span>
        </li>
      </ol>
    </template>
  </div>
</template>

<script setup>
import { inject, onMounted, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import CNotice from '../CNotice.vue'
import CEmptyState from '../CEmptyState.vue'
import CLoadingState from '../CLoadingState.vue'
import CTypeChip from '../chip/CTypeChip.vue'
import CPill from '../chip/CPill.vue'
import CFormGroup from '../input/CFormGroup.vue'
import CFieldMessage from '../input/CFieldMessage.vue'
import { useFileUpload } from '../../composables/useFileUpload'

// The files and web pages a knowledge base searches, managed in place, and a
// search that shows what an agent using it would be given.
defineOptions({ name: 'CKnowledgeSources' })

const ACCEPT = '.txt,.md,.markdown,.csv,.html,.htm,.pdf,.docx'

const props = defineProps({
  knowledgeBaseID: { type: String, required: true },
  disabled: { type: Boolean, default: false },
})

const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const { uploading, uploadFiles } = useFileUpload()

const sources = ref([])
const loading = ref(false)
const actionError = ref('')
const busy = reactive({})
const fileInput = ref(null)

const pageFormOpen = ref(false)
const pageAddress = ref('')
const adding = ref(false)

const query = ref('')
const searching = ref(false)
const hits = ref(null)

function errorText(e) {
  return e?.message || String(e || '')
}

async function load() {
  loading.value = true
  try {
    const { set = [] } = await $SystemAPI.knowledgeBaseSources({
      knowledgeBaseID: props.knowledgeBaseID,
    })
    sources.value = set || []
  } catch (e) {
    actionError.value = errorText(e)
  } finally {
    loading.value = false
  }
}

// A source comes back failed rather than as an error when its text cannot be
// read, so it is listed either way with its reason.
function put(source) {
  if (!source?.knowledgeSourceID) return
  const i = sources.value.findIndex(s => s.knowledgeSourceID === source.knowledgeSourceID)
  if (i >= 0) sources.value.splice(i, 1, source)
  else sources.value.push(source)
}

async function onFiles(event) {
  const files = Array.from(event.target.files || [])
  event.target.value = ''
  if (!files.length) return
  actionError.value = ''
  for (const file of files) {
    try {
      const [source] = await uploadFiles([file], {
        api: $SystemAPI,
        endpoint: $SystemAPI.knowledgeBaseSourceUploadEndpoint({
          knowledgeBaseID: props.knowledgeBaseID,
        }),
      })
      put(source)
    } catch (e) {
      actionError.value = `${file.name}: ${errorText(e)}`
    }
  }
}

async function addPage() {
  const url = pageAddress.value.trim()
  if (!url) return
  adding.value = true
  actionError.value = ''
  try {
    put(await $SystemAPI.knowledgeBaseSourceAddUrl({ knowledgeBaseID: props.knowledgeBaseID, url }))
    pageAddress.value = ''
    pageFormOpen.value = false
  } catch (e) {
    actionError.value = errorText(e)
  } finally {
    adding.value = false
  }
}

async function refresh(s) {
  busy[s.knowledgeSourceID] = 'refresh'
  actionError.value = ''
  try {
    put(
      await $SystemAPI.knowledgeBaseSourceRefresh({
        knowledgeBaseID: props.knowledgeBaseID,
        knowledgeSourceID: s.knowledgeSourceID,
      }),
    )
  } catch (e) {
    actionError.value = errorText(e)
  } finally {
    delete busy[s.knowledgeSourceID]
  }
}

async function remove(s) {
  busy[s.knowledgeSourceID] = 'remove'
  actionError.value = ''
  try {
    await $SystemAPI.knowledgeBaseSourceDelete({
      knowledgeBaseID: props.knowledgeBaseID,
      knowledgeSourceID: s.knowledgeSourceID,
    })
    sources.value = sources.value.filter(x => x.knowledgeSourceID !== s.knowledgeSourceID)
  } catch (e) {
    actionError.value = errorText(e)
  } finally {
    delete busy[s.knowledgeSourceID]
  }
}

async function search() {
  if (!query.value.trim()) return
  searching.value = true
  actionError.value = ''
  try {
    const { set = [] } = await $SystemAPI.knowledgeBaseSearch({
      knowledgeBaseID: props.knowledgeBaseID,
      query: query.value,
    })
    hits.value = set || []
  } catch (e) {
    actionError.value = errorText(e)
  } finally {
    searching.value = false
  }
}

function statusTone(status) {
  return { ready: 'positive', failed: 'negative' }[status] || 'info'
}

function statusLabel(s) {
  if (s.status === 'ready') {
    return t('agent.editor.knowledgeBases.sources.status.ready', { count: s.passages || 0 })
  }
  return t(
    `agent.editor.knowledgeBases.sources.status.${s.status === 'failed' ? 'failed' : 'pending'}`,
  )
}

// Where a hit sits: its source, then the page, heading or module.
function hitPlace(h) {
  return [...new Set([h.title, h.ref, h.heading].filter(Boolean))].join(' · ')
}

watch(
  () => props.knowledgeBaseID,
  () => {
    hits.value = null
    load()
  },
)

onMounted(load)
</script>
