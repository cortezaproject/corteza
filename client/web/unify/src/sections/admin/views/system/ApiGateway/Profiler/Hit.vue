<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('system.apigw.profiler.hit.title') }}</span>
  </Teleport>

  <div class="flex flex-col h-full">
    <CViewContainer width="sections" class="flex-1 min-h-0">
      <CEditorSections fill>
        <template #toolbar>
          <CEditorToolbar
            :title="
              hit
                ? [hit.method, hit.path || hit.url].filter(Boolean).join(' ')
                : $t('system.apigw.profiler.hit.title')
            "
            :description="hit ? formatTime(hit.ts) : ''"
            resource="console:profiler"
          >
            <template v-if="hit?.status" #status>
              <CPill :tone="statusTone(hit.status)" variant="outline">{{ hit.status }}</CPill>
            </template>
            <Button
              icon="pi pi-arrow-left"
              :label="$t('general.label.back')"
              severity="secondary"
              size="small"
              @click="$router.go(-1)"
            />
            <Button
              v-if="hit"
              icon="pi pi-copy"
              :label="$t('system.apigw.profiler.hit.copyCurl')"
              severity="secondary"
              size="small"
              outlined
              data-testid="profiler-hit-curl"
              @click="copyCurl"
            />
            <Button
              v-if="hit?.routeID"
              icon="pi pi-external-link"
              :label="$t('system.apigw.profiler.hit.openRoute')"
              severity="secondary"
              size="small"
              outlined
              data-testid="profiler-hit-route"
              as="router-link"
              :to="{ name: 'system.apiGateway.edit', params: { routeID: hit.routeID } }"
              target="_blank"
              rel="noopener"
            />
          </CEditorToolbar>
        </template>

        <CLoadingState v-if="loading" />

        <template v-else-if="hit">
          <CEditorSection
            id="request"
            icon="pi pi-arrow-right-arrow-left"
            :title="$t('system.apigw.profiler.hit.request.title')"
            :description="$t('system.apigw.profiler.hit.request.description')"
            data-testid="profiler-hit-request"
          >
            <CFormSection :columns="2">
              <CFormGroup
                :label="$t('system.apigw.profiler.hit.request.line')"
                class="md:col-span-2"
              >
                <span class="flex flex-wrap items-center gap-2">
                  <CTypeChip :label="hit.method || '—'" />
                  <span class="font-mono text-sm whitespace-normal break-all">{{ hit.url }}</span>
                </span>
              </CFormGroup>
              <CFormGroup :label="$t('system.apigw.profiler.hit.columns.status')">
                <span>
                  <CPill :tone="statusTone(hit.status)" variant="outline">
                    {{ hit.status || '—' }}
                  </CPill>
                </span>
              </CFormGroup>
              <CFormGroup :label="$t('system.apigw.profiler.hit.request.route')">
                <span class="font-mono text-sm">{{ hit.path || '—' }}</span>
              </CFormGroup>
              <CFormGroup :label="$t('system.apigw.profiler.hit.request.started')">
                <span>{{ formatTime(hit.ts) }}</span>
              </CFormGroup>
              <CFormGroup :label="$t('system.apigw.profiler.hit.request.duration')">
                <span>
                  {{ $t('system.apigw.profiler.hit.request.ms', { ms: hit.durationMs }) }}
                </span>
              </CFormGroup>
              <CFormGroup :label="$t('system.apigw.profiler.hit.request.remoteAddress')">
                <span class="font-mono text-sm">{{ hit.remoteAddress || '—' }}</span>
              </CFormGroup>
              <CFormGroup :label="$t('system.apigw.profiler.hit.columns.hitID')">
                <span class="font-mono text-sm whitespace-normal break-all">{{ hit.hitID }}</span>
              </CFormGroup>
            </CFormSection>
          </CEditorSection>

          <CEditorSection
            id="headers"
            icon="pi pi-list"
            :title="$t('system.apigw.profiler.hit.headers.title')"
            :description="
              $t('system.apigw.profiler.hit.headers.description', { count: hit.headers.length })
            "
            data-testid="profiler-hit-headers"
          >
            <dl
              v-if="hit.headers.length"
              class="grid grid-cols-[max-content_1fr] gap-x-6 gap-y-1.5 m-0 text-sm"
            >
              <template v-for="h in hit.headers" :key="h.name">
                <dt class="text-muted-color">{{ h.name }}</dt>
                <dd class="m-0 font-mono whitespace-normal break-all">{{ h.value }}</dd>
              </template>
            </dl>
            <p v-else class="text-sm text-muted-color m-0">
              {{ $t('system.apigw.profiler.hit.headers.none') }}
            </p>
          </CEditorSection>

          <CEditorSection
            id="body"
            icon="pi pi-code"
            :title="$t('system.apigw.profiler.hit.body.title')"
            :description="
              hit.bodySize
                ? $t(
                    `system.apigw.profiler.hit.body.${hit.bodyIsJSON ? 'descriptionJSON' : 'description'}`,
                    { size: hit.bodySize },
                    hit.bodySize,
                  )
                : $t('system.apigw.profiler.hit.body.none')
            "
            data-testid="profiler-hit-body"
          >
            <CCodeEditor
              v-if="hit.bodySize"
              :model-value="hit.bodyText"
              :language="hit.bodyIsJSON ? 'json' : 'text'"
              read-only
              min-height="12rem"
            />
          </CEditorSection>
        </template>

        <div v-else class="text-center p-8 text-muted-color">
          {{ $t('general.notFound') }}
        </div>
      </CEditorSections>
    </CViewContainer>
  </div>
</template>

<script setup>
import { inject, ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'
import { curlCommand, normalizeHit, statusTone } from './hit'

const {
  CCodeEditor,
  CEditorSection,
  CEditorSections,
  CEditorToolbar,
  CLoadingState,
  CPill,
  CTypeChip,
  CViewContainer,
} = components
const route = useRoute()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast')
const { t } = useI18n()

const hit = ref(null)
const loading = ref(false)

const formatTime = ts => (ts ? new Date(ts).toLocaleString() : '—')

async function loadHit() {
  loading.value = true
  try {
    hit.value = normalizeHit(await $SystemAPI.apigwProfilerHit({ hitID: route.params.hitID }))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.gateway.profiler.fetch.error'))(e)
  } finally {
    loading.value = false
  }
}

async function copyCurl() {
  const origin = new URL($SystemAPI.baseURL, window.location.href).origin
  await navigator.clipboard.writeText(curlCommand(hit.value, origin)).catch(() => {})
  $toast.toastSuccess(t('system.apigw.profiler.hit.curlCopied'))
}

onMounted(() => loadHit())
</script>
