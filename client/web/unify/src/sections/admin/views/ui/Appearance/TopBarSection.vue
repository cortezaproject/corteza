<template>
  <CEditorSection
    id="top-bar"
    icon="pi pi-window-maximize"
    :title="$t('ui.settings.editor.topbar.title')"
    :description="$t('ui.settings.editor.topbar.description')"
  >
    <CLoadingState v-if="!loaded" />
    <div v-else class="flex flex-col gap-4">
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
          v-model="enableSearch"
          :label="$t('ui.settings.editor.topbar.search.enable')"
        >
          <template #description>
            <CKeysText :text="$t('ui.settings.editor.topbar.search.enableDescription')" />
          </template>
        </CInputToggleCard>

        <CInputToggleCard
          v-model="topbar.hideProfile"
          :label="$t('ui.settings.editor.topbar.profile.hide')"
        />

        <CInputToggleCard
          v-model="showMessaging"
          :label="$t('ui.settings.editor.topbar.messaging.show')"
          :description="$t('ui.settings.editor.topbar.messaging.showDescription')"
          data-testid="topbar-show-messaging"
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

          <CFormGroup :label="$t('ui.settings.editor.topbar.links.title')" class="lg:col-span-2">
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
</template>

<script setup>
import { computed, inject, onMounted, reactive, ref } from 'vue'
import { useSectionBaseline } from './sectionBaseline'
import { useI18n } from 'vue-i18n'
import { components } from '@planetcrust/human-vue'

const { CEditorSection, CKeysText, CLoadingState } = components
const { t } = useI18n()

const $toast = inject('$toast')
const $SystemAPI = inject('$SystemAPI')
const $Settings = inject('$Settings')

const loaded = ref(false)

const topbar = reactive({
  hideAppSelector: false,
  hideNotifications: false,
  hideMessagingSidebar: false,
  showSearch: false,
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

const enableSearch = computed({
  get: () => topbar.showSearch === true,
  set: val => {
    topbar.showSearch = val
  },
})

// Stored as the shell's own hideMessagingSidebar, shown the other way round.
const showMessaging = computed({
  get: () => topbar.hideMessagingSidebar !== true,
  set: val => {
    topbar.hideMessagingSidebar = !val
  },
})

function addPageButton() {
  topbar.pageButtons.push({ label: '', url: '', urlMatch: '', newTab: true, description: '' })
}

// The settings this section writes, as the Appearance page saves them.
const values = () => [{ name: 'ui.topbar', value: JSON.parse(JSON.stringify(topbar)) }]

const { dirty, saved, settle } = useSectionBaseline(values)

async function loadSettings() {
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
    settle()
    loaded.value = true
  }
}

onMounted(() => loadSettings())

defineExpose({ values, saved, dirty, loaded })
</script>
