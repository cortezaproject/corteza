<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('ui.settings.editor.location.title') }}</span>
  </Teleport>

  <div v-if="loading" class="flex items-center justify-center h-full">
    <ProgressSpinner />
  </div>

  <div v-else class="flex flex-col h-full">
    <CViewContainer scroll width="sections" gap="5">
      <CEditorSections resource="console:location">
        <CEditorSection
          id="geosearch"
          icon="pi pi-map-marker"
          :title="$t('ui.settings.editor.location.geosearch.title')"
          :description="$t('ui.settings.editor.location.geosearch.description')"
        >
          <div class="flex flex-col gap-4">
            <CFormGroup
              :label="$t('ui.settings.editor.location.geosearch.provider.label')"
              :description="$t('ui.settings.editor.location.geosearch.provider.description')"
            >
              <Select
                v-model="location.geoSearchProvider"
                :options="providerOptions"
                option-label="text"
                option-value="value"
                class="w-full md:w-1/2"
                @change="location.geoSearchApiKey = ''"
              />
            </CFormGroup>

            <CFormGroup
              :label="$t('ui.settings.editor.location.geosearch.apiKey.label')"
              v-if="requiresApiKey"
            >
              <InputText
                v-model="location.geoSearchApiKey"
                :placeholder="$t('ui.settings.editor.location.geosearch.apiKey.placeholder')"
                class="w-full md:w-1/2"
              />
            </CFormGroup>
          </div>
        </CEditorSection>
      </CEditorSections>
    </CViewContainer>

    <CEditorActions>
      <Button
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        @click="handleSave"
      />
    </CEditorActions>
  </div>
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CEditorSection, CEditorSections, CViewContainer } = components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loading = ref(false)
const saving = ref(false)

const location = reactive({
  geoSearchProvider: 'openstreetmap',
  geoSearchApiKey: '',
})

const providerOptions = [
  { value: 'openstreetmap', text: 'OpenStreetMap', requiresApiKey: false },
  { value: 'opencage', text: 'OpenCage', requiresApiKey: true },
  { value: 'esri', text: 'Esri', requiresApiKey: false },
  { value: 'geoapify', text: 'Geoapify', requiresApiKey: true },
  { value: 'geocodeearth', text: 'Geocode Earth', requiresApiKey: true },
  { value: 'google', text: 'Google Maps', requiresApiKey: true },
  { value: 'locationiq', text: 'LocationIQ', requiresApiKey: true },
  { value: 'mapbox', text: 'Mapbox', requiresApiKey: true },
  { value: 'pelias', text: 'Pelias', requiresApiKey: true },
]

const requiresApiKey = computed(() => {
  const p = providerOptions.find(o => o.value === location.geoSearchProvider)
  return p?.requiresApiKey || false
})

async function loadSettings() {
  loading.value = true
  try {
    const result = await $SystemAPI.settingsList({ prefix: 'ui.location' })
    for (const s of result || []) {
      if (s.name === 'ui.location' && s.value) {
        Object.assign(location, s.value)
      }
    }
    if (!location.geoSearchProvider) location.geoSearchProvider = 'openstreetmap'
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.location.fetch.error'))(e)
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    await $SystemAPI.settingsUpdate({
      values: [{ name: 'ui.location', value: { ...location } }],
    })
    $toast.toastSuccess(t('notification.settings.location.update.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.location.update.error'))(e)
  } finally {
    saving.value = false
  }
}

onMounted(() => loadSettings())
</script>
