<template>
  <CEditorSection
    id="map-search"
    icon="pi pi-map-marker"
    :title="$t('ui.settings.editor.location.geosearch.title')"
    :description="$t('ui.settings.editor.location.geosearch.description')"
  >
    <CLoadingState v-if="!loaded" />
    <div v-else class="flex flex-col gap-4">
      <CFormGroup
        :label="$t('ui.settings.editor.location.geosearch.provider.label')"
        :description="$t('ui.settings.editor.location.geosearch.provider.description')"
      >
        <CInputSelect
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
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useSectionBaseline } from './sectionBaseline'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CEditorSection, CInputSelect, CLoadingState } = components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

const loaded = ref(false)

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

// The settings this section writes, as the Appearance page saves them.
const values = () => [{ name: 'ui.location', value: { ...location } }]

const { dirty, saved, settle } = useSectionBaseline(values)

async function loadSettings() {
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
    settle()
    loaded.value = true
  }
}

onMounted(() => loadSettings())

defineExpose({ values, saved, dirty, loaded })
</script>
