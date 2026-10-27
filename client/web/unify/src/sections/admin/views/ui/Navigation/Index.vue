<template>
  <Teleport to="#topbar-title" defer>
    <span>{{ $t('ui.settings.editor.navigation.title') }}</span>
  </Teleport>

  <CLoadingState v-if="loading" fill />

  <div v-else class="flex flex-col h-full">
    <CViewContainer scroll width="sections" gap="5">
      <CEditorSections>
        <CEditorSection
          id="topbar"
          icon="pi pi-window-maximize"
          :title="$t('ui.settings.editor.topbar.title')"
          :description="$t('ui.settings.editor.topbar.description')"
        >
          <div class="flex flex-col gap-4">
            <CFormSection :columns="2">
              <CInputToggleCard
                v-model="topbar.hideAppSelector"
                :label="$t('ui.settings.editor.topbar.app-selector.hide')"
              />
              <CInputToggleCard
                v-model="hideDrafts"
                :label="$t('ui.settings.editor.topbar.drafts.hide')"
              />
              <CInputToggleCard
                v-model="topbar.hideNotifications"
                :label="$t('ui.settings.editor.topbar.notifications.hide')"
              />

              <CInputToggleCard
                v-if="$Settings.get('discovery.enabled', false)"
                v-model="hideSearch"
                :label="$t('ui.settings.editor.topbar.search.hide')"
              />

              <CInputToggleCard
                v-model="topbar.hideProfile"
                :label="$t('ui.settings.editor.topbar.profile.hide')"
              />
            </CFormSection>

            <CFormSection :title="$t('ui.settings.editor.topbar.profile.title')">
              <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
                <div class="flex flex-col gap-3">
                  <CInputToggleCard
                    v-model="topbar.hideProfileLink"
                    :label="$t('ui.settings.editor.topbar.profile.hide-profile-link')"
                  />
                  <CInputToggleCard
                    v-model="topbar.hideChangePasswordLink"
                    :label="$t('ui.settings.editor.topbar.profile.hide-change-password-link')"
                  />
                  <CInputToggleCard
                    v-model="topbar.hideThemeSelector"
                    :label="$t('ui.settings.editor.topbar.profile.hide-theme-selector')"
                  />
                </div>

                <CFormGroup
                  :label="$t('ui.settings.editor.topbar.links.title')"
                  class="lg:col-span-2"
                >
                  <template #actions>
                    <Button
                      :label="$t('general.label.add')"
                      icon="pi pi-plus"
                      severity="secondary"
                      size="small"
                      @click="topbar.profileLinks.push({ handle: '', url: '', newTab: true })"
                    />
                  </template>
                  <CFormList
                    v-model="topbar.profileLinks"
                    :empty-message="$t('ui.settings.editor.topbar.links.empty')"
                    :columns="[
                      { label: $t('ui.settings.editor.topbar.links.handle'), width: '1fr' },
                      { label: $t('ui.settings.editor.topbar.links.url'), width: '1.5fr' },
                      {
                        label: $t('ui.settings.editor.topbar.links.new-tab'),
                        width: '5rem',
                        headerClass: 'text-center',
                      },
                    ]"
                  >
                    <template #row="{ item }">
                      <InputText v-model="item.handle" size="small" class="w-full" />
                      <InputText v-model="item.url" size="small" class="w-full" />
                      <div class="flex items-center justify-center">
                        <CCheckbox
                          v-model="item.newTab"
                          :aria-label="$t('ui.settings.editor.topbar.links.new-tab')"
                        />
                      </div>
                    </template>
                  </CFormList>
                </CFormGroup>
              </div>
            </CFormSection>

            <!-- Page buttons sub-section -->
            <CFormSection>
              <CFormGroup
                :label="$t('ui.settings.editor.topbar.page-buttons.title')"
                :description="$t('ui.settings.editor.topbar.page-buttons.description')"
              >
                <template #actions>
                  <Button
                    :label="$t('general.label.add')"
                    icon="pi pi-plus"
                    severity="secondary"
                    size="small"
                    @click="addPageButton"
                  />
                </template>
                <CFormList
                  v-model="topbar.pageButtons"
                  :empty-message="$t('ui.settings.editor.topbar.page-buttons.empty')"
                  :columns="[
                    { label: $t('ui.settings.editor.topbar.page-buttons.label'), width: '1fr' },
                    { label: $t('ui.settings.editor.topbar.page-buttons.url'), width: '1fr' },
                    {
                      label: $t('ui.settings.editor.topbar.page-buttons.url-match'),
                      tooltip: $t('ui.settings.editor.topbar.page-buttons.url-match-description'),
                      width: '1fr',
                    },
                    {
                      label: $t('ui.settings.editor.topbar.page-buttons.new-tab'),
                      width: '5rem',
                      headerClass: 'text-center',
                    },
                  ]"
                >
                  <template #row="{ item }">
                    <InputText v-model="item.label" size="small" class="w-full" />
                    <InputText v-model="item.url" size="small" class="w-full" />
                    <InputText
                      v-model="item.urlMatch"
                      size="small"
                      class="w-full"
                      placeholder="/builder"
                    />
                    <div class="flex items-center justify-center">
                      <CCheckbox
                        v-model="item.newTab"
                        :aria-label="$t('ui.settings.editor.topbar.page-buttons.new-tab')"
                      />
                    </div>
                  </template>
                  <template #extra="{ item }">
                    <InputText
                      v-model="item.description"
                      size="small"
                      class="w-full"
                      :placeholder="
                        $t('ui.settings.editor.topbar.page-buttons.button-description-placeholder')
                      "
                    />
                  </template>
                </CFormList>
              </CFormGroup>
            </CFormSection>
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

const { CEditorSection, CEditorSections, CLoadingState, CViewContainer } = components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $Settings = inject('$Settings')

const loading = ref(false)
const saving = ref(false)

const topbar = reactive({
  hideAppSelector: false,
  hideNotifications: false,
  showSearch: true,
  hideProfileLink: false,
  hideChangePasswordLink: false,
  hideThemeSelector: false,
  profileLinks: [],
  pageButtons: [],
})

const hideDrafts = computed({
  get: () => topbar.showDrafts !== true,
  set: val => {
    topbar.showDrafts = !val
  },
})

const hideSearch = computed({
  get: () => topbar.showSearch !== true,
  set: val => {
    topbar.showSearch = !val
  },
})

function addPageButton() {
  topbar.pageButtons.push({ label: '', url: '', urlMatch: '', newTab: true, description: '' })
}

async function loadSettings() {
  loading.value = true
  try {
    const result = await $SystemAPI.settingsList({ prefix: 'ui.topbar' })
    for (const s of result || []) {
      if (s.name === 'ui.topbar' && s.value) {
        Object.assign(topbar, {
          ...s.value,
          profileLinks: s.value.profileLinks || [],
          pageButtons: s.value.pageButtons || [],
        })
      }
    }
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.navigation.fetch.error'))(e)
  } finally {
    loading.value = false
  }
}

async function handleSave() {
  saving.value = true
  try {
    await $SystemAPI.settingsUpdate({
      values: [{ name: 'ui.topbar', value: { ...topbar } }],
    })
    $toast.toastSuccess(t('notification.settings.navigation.update.success'))
  } catch (e) {
    $toast.toastErrorHandler(t('notification.settings.navigation.update.error'))(e)
  } finally {
    saving.value = false
  }
}

onMounted(() => loadSettings())
</script>
