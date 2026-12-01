<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('ui.settings.editor.appearance.title') }}</span>
  </Teleport>

  <div class="flex flex-col h-full">
    <CViewContainer scroll width="sections" gap="5">
      <CPageHeader
        resource="console:theming"
        :title="$t('ui.settings.editor.appearance.title')"
        :description="$t('ui.settings.editor.appearance.description')"
        data-test-id="appearance-header"
      />

      <CEditorSections>
        <ThemeSection ref="theme" />
        <SignInSection ref="signIn" />
        <TopBarSection ref="topBar" />
        <MapSearchSection ref="mapSearch" />
      </CEditorSections>
    </CViewContainer>

    <CEditorActions>
      <Button
        :label="$t('general.label.save')"
        icon="pi pi-save"
        :loading="saving"
        :disabled="!loaded"
        data-test-id="appearance-save"
        @click="handleSave"
      />
    </CEditorActions>
  </div>
</template>

<script setup>
import { components, useUnsavedGuard } from '@planetcrust/human-vue'
import { computed, inject, nextTick, ref, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import MapSearchSection from './MapSearchSection.vue'
import SignInSection from './SignInSection.vue'
import ThemeSection from './ThemeSection.vue'
import TopBarSection from './TopBarSection.vue'

const { CEditorSections, CPageHeader, CViewContainer } = components
const { t } = useI18n()
const route = useRoute()
const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')

// The shell's look on one page: the theme, the sign-in screen, the top bar and
// map search, each a section that loads its own settings; one Save writes them
// all in one call.
const sections = [
  useTemplateRef('theme'),
  useTemplateRef('signIn'),
  useTemplateRef('topBar'),
  useTemplateRef('mapSearch'),
]

const saving = ref(false)
const loaded = computed(() => sections.every(s => s.value?.loaded))
const isDirty = computed(() => sections.some(s => s.value?.dirty))

useUnsavedGuard({ isDirty })

async function handleSave() {
  saving.value = true
  try {
    await $SystemAPI.settingsUpdate({ values: sections.flatMap(s => s.value.values()) })
    sections.forEach(s => s.value.saved())
    $toast.toastSuccess(t('notification.settings.appearance.update.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.appearance.update.error'))(e)
  } finally {
    saving.value = false
  }
}

// A link to one of the former screens opens at its section.
watch(
  loaded,
  async done => {
    if (!done || !route.hash) return
    await nextTick()
    // CEditorSection renders its id as section-<id>.
    document.getElementById(`section-${route.hash.slice(1)}`)?.scrollIntoView({ block: 'start' })
  },
  { immediate: true },
)
</script>
