<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="project-summary">
    <ReadOnlyNotice v-if="editable && !canEdit" data-test-id="summary-read-only">
      {{ $t(`${S}.readOnly`) }}
    </ReadOnlyNotice>

    <Teleport :to="paneToolbar" :disabled="!paneToolbar" defer>
      <PanelTabs v-model="tab" :tabs="tabs" test-id="summary" />
    </Teleport>
    <Teleport v-if="canEdit" :to="paneActions" :disabled="!paneActions" defer>
      <SaveStatus
        :status="status"
        :saved-at="savedAt"
        :dirty="dirty"
        :error="saveError"
        @retry="save"
      />
      <Button
        :label="$t('project.console.panel.save')"
        icon="pi pi-check"
        size="small"
        :disabled="!dirty || problems.length > 0"
        :loading="status === 'saving'"
        data-test-id="summary-save"
        @click="save"
      />
    </Teleport>

    <PanelBody class="flex flex-col gap-3 lg:gap-4">
      <CPanel v-if="tab === 'details'" role="tabpanel" data-test-id="summary-details">
        <div class="flex flex-col gap-4">
          <CFormGroup
            input-id="summary-name"
            :label="`${$t(`${S}.project.name`)} *`"
            :description="problems.includes('name') ? $t(`${S}.project.nameRequired`) : ''"
          >
            <InputText
              id="summary-name"
              ref="nameInput"
              v-model="form.name"
              :disabled="!canEdit"
              :invalid="problems.includes('name')"
              :placeholder="canEdit ? $t(`${S}.project.namePlaceholder`) : ''"
              fluid
              data-test-id="summary-name"
            />
          </CFormGroup>
          <CFormGroup
            input-id="summary-description"
            :label="$t(`${S}.project.description`)"
            :description="$t(`${S}.project.descriptionHelp`)"
          >
            <MarkdownTextarea
              id="summary-description"
              v-model="form.description"
              :html="false"
              :rows="4"
              :disabled="!canEdit"
              :placeholder="canEdit ? $t(`${S}.project.descriptionPlaceholder`) : ''"
              data-test-id="summary-description"
            />
          </CFormGroup>
          <CFormGroup input-id="summary-domain" :label="$t(`${S}.project.domain`)">
            <InputText
              id="summary-domain"
              v-model="form.domain"
              :disabled="!canEdit"
              :placeholder="canEdit ? $t(`${S}.project.domainPlaceholder`) : ''"
              fluid
              data-test-id="summary-domain"
            />
          </CFormGroup>
          <ItemTileInput
            v-model:icon="form.icon"
            v-model:color="form.color"
            :disabled="!canEdit"
            test-id="summary"
          />
          <CFormGroup
            :label="$t('general.resourceLabels.field.label')"
            :description="$t('general.resourceLabels.field.help')"
          >
            <CInputLabel v-model="form.labels" :disabled="!canEdit" data-test-id="summary-labels" />
          </CFormGroup>
        </div>
      </CPanel>

      <CPanel v-else-if="tab === 'privacy'" role="tabpanel" data-test-id="summary-privacy">
        <div class="flex flex-col gap-4">
          <p class="m-0 text-description">{{ $t(`${S}.privacy.lead`) }}</p>
          <CFormGroup
            input-id="summary-gdpr-role"
            :label="$t(`${S}.privacy.gdprRole`)"
            :description="gdprNote"
          >
            <CInputSelect
              v-model="form.gdprRole"
              input-id="summary-gdpr-role"
              :options="gdprOptions"
              option-label="label"
              option-value="value"
              :disabled="!canEdit"
              :placeholder="$t(`${S}.privacy.gdprRolePlaceholder`)"
              data-test-id="summary-gdpr-role"
            />
          </CFormGroup>

          <div class="border-t border-surface" />

          <PartHeading :title="$t(`${S}.privacy.dpo`)" :text="$t(`${S}.privacy.dpoHelp`)" />
          <CNotice v-if="!candidates.length" tone="attention" data-test-id="summary-dpo-none">
            {{ $t(`${S}.privacy.dpoNone`) }}
            <RouterLink :to="membersRoute" class="font-semibold" data-test-id="summary-dpo-roles">
              {{ $t(`${S}.privacy.dpoRolesLink`) }}
            </RouterLink>
          </CNotice>
          <template v-else>
            <CInputSelect
              v-model="form.dpoUserID"
              input-id="summary-dpo"
              :options="candidates"
              option-label="name"
              option-value="id"
              :disabled="!canEdit"
              :placeholder="$t(`${S}.privacy.dpoPlaceholder`)"
              data-test-id="summary-dpo"
            >
              <template #option="{ option }">
                <span
                  class="w-full min-w-0 whitespace-normal break-words"
                  :data-test-id="`summary-dpo-${option.id}`"
                >
                  {{ option.name }}
                  <span v-if="option.email" class="text-caption">· {{ option.email }}</span>
                </span>
              </template>
            </CInputSelect>
          </template>
          <CNotice v-if="dpoGone" tone="attention" data-test-id="summary-dpo-gone">
            {{
              dpoGone.name
                ? $t(`${S}.privacy.dpoGone`, dpoGone)
                : $t(`${S}.privacy.dpoGoneNameless`)
            }}
          </CNotice>
          <div
            v-if="dpo"
            class="flex items-center gap-3 rounded-lg border border-surface p-3"
            data-test-id="summary-dpo-card"
          >
            <CUserAvatar
              :userID="dpo.id"
              :name="dpo.name"
              :hidden="dpo.hidden"
              size="lg"
              tooltip=""
            />
            <div class="min-w-0">
              <div class="text-item-title whitespace-normal break-words">
                {{ dpo.name }}
              </div>
              <div class="text-caption">
                {{
                  candidates.length > 1
                    ? $t(`${S}.privacy.dpoHolders`, { count: candidates.length })
                    : $t(`${S}.privacy.dpoRole`)
                }}
              </div>
            </div>
          </div>
          <div v-if="form.dpoUserID" class="grid gap-3 sm:grid-cols-2">
            <CFormGroup input-id="summary-dpo-email" :label="$t(`${S}.privacy.email`)">
              <InputText
                id="summary-dpo-email"
                v-model="form.dpoEmail"
                :disabled="!canEdit"
                :placeholder="dpo?.email || $t(`${S}.privacy.emailPlaceholder`)"
                fluid
                data-test-id="summary-dpo-email"
              />
            </CFormGroup>
            <CFormGroup input-id="summary-dpo-phone" :label="$t(`${S}.privacy.phone`)">
              <InputText
                id="summary-dpo-phone"
                v-model="form.dpoPhone"
                :disabled="!canEdit"
                :placeholder="canEdit ? $t(`${S}.privacy.phonePlaceholder`) : ''"
                fluid
                data-test-id="summary-dpo-phone"
              />
            </CFormGroup>
            <CFormGroup
              class="sm:col-span-2"
              input-id="summary-dpo-address"
              :label="$t(`${S}.privacy.address`)"
            >
              <InputText
                id="summary-dpo-address"
                v-model="form.dpoAddress"
                :disabled="!canEdit"
                :placeholder="canEdit ? $t(`${S}.privacy.addressPlaceholder`) : ''"
                fluid
                data-test-id="summary-dpo-address"
              />
            </CFormGroup>
          </div>
        </div>
      </CPanel>

      <CPanel v-else role="tabpanel" data-test-id="summary-qms">
        <div class="flex flex-col gap-4">
          <div class="flex flex-wrap items-start gap-3">
            <PartHeading
              class="flex-1 min-w-64"
              :title="$t(`${S}.qms.title`)"
              :text="$t(`${S}.qms.lead`)"
            />
            <CPill data-test-id="summary-qms-saved">{{ qmsSaved }}</CPill>
          </div>
          <MarkdownTextarea
            v-model="form.qms"
            :html="false"
            :rows="24"
            :disabled="!canEdit"
            :aria-label="$t(`${S}.qms.title`)"
            data-test-id="summary-qms-text"
          />
        </div>
      </CPanel>
    </PanelBody>
  </div>
</template>

<script setup>
import ItemTileInput from '@/components/ItemTileInput.vue'
import MarkdownTextarea from '@/components/MarkdownTextarea.vue'
import { components } from '@planetcrust/human-vue'
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useUnsavedGuard } from '../../composables/useUnsavedGuard'
import {
  dpoCandidates,
  GDPR_ROLES,
  SUMMARY_TABS,
  summaryChanges,
  summaryProblems,
  summaryUpdate,
  toSummaryForm,
} from '../../config/projectSummary'
import { personName, withNames } from '../../config/people'
import { useConsoleStore } from '../../stores/console'
import { relativeTime } from '../../utils/time'
import PanelBody from '../shared/PanelBody.vue'
import PanelTabs from '../shared/PanelTabs.vue'
import PartHeading from '../shared/PartHeading.vue'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import SaveStatus from '../shared/SaveStatus.vue'

// Setup › Project Summary: the version's name, description, domain, tile and
// labels; its role under the GDPR and its Data Protection Officer, picked
// from the members holding that role; and its quality management system.
// Edited on the draft by whoever may update the project; any other version
// reads only.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
})

const S = 'project.console.summary'

const { CInputLabel, CInputSelect, CNotice, CPanel, CPill, CUserAvatar } = components

const { t, locale } = useI18n()
const store = useConsoleStore()
const paneToolbar = inject('projectPaneToolbar', null)
const paneActions = inject('projectPaneActions', null)

const canEdit = computed(() => props.editable && !!props.project.canUpdateProject)

const tab = ref('details')
const tabs = computed(() => SUMMARY_TABS.map(key => ({ key, label: t(`${S}.tabs.${key}`) })))

const template = computed(() => t(`${S}.qms.template`))
const saved = computed(() => toSummaryForm(props.project, template.value))

const copy = f => ({ ...f, labels: { ...f.labels } })
const form = ref(copy(saved.value))

// What another tab or session saved shows, unless this one has edits.
watch(saved, (now, was) => {
  if (!summaryChanges(form.value, was).length) form.value = copy(now)
})

// The top bar shows the name and look as they are typed, until this closes.
const preview = inject('projectSummaryPreview', null)
if (preview) {
  watch(
    () => (canEdit.value ? [form.value.name, form.value.icon, form.value.color] : null),
    look => (preview.value = look && { name: look[0], icon: look[1], color: look[2] }),
    { immediate: true },
  )
  onBeforeUnmount(() => (preview.value = null))
}

const dirty = computed(() => canEdit.value && summaryChanges(form.value, saved.value).length > 0)
useUnsavedGuard(dirty)

const problems = computed(() => summaryProblems(form.value))

// A project not yet named opens with its name field focused.
const nameInput = ref(null)
onMounted(() => {
  if (canEdit.value && !saved.value.name) nameInput.value?.$el?.focus()
})

const gdprOptions = computed(() =>
  GDPR_ROLES.map(value => ({ value, label: t(`${S}.privacy.gdprRoles.${value}`) })),
)
const gdprNote = computed(() =>
  form.value.gdprRole ? t(`${S}.privacy.gdprNotes.${form.value.gdprRole}`) : '',
)

const candidates = computed(() =>
  withNames(dpoCandidates(props.members), t('project.console.people.hidden')),
)
const dpo = computed(() => candidates.value.find(m => m.id === form.value.dpoUserID) || null)
// A DPO picked earlier who no longer holds the role.
const dpoGone = computed(() => {
  const id = form.value.dpoUserID
  if (!id || dpo.value) return null
  const memberOf = uid => props.members.find(m => m.id === uid) || store.userById(uid)
  return { name: personName(id, memberOf) }
})

const membersRoute = computed(() => ({
  name: 'project.stage',
  params: { projectId: String(props.project.projectID), stage: 'setup', section: 'members' },
}))

const qmsSaved = computed(() => {
  const { qmsUpdatedAt: at, qmsUpdatedBy: by } = props.project.meta || {}
  if (!at) return t(`${S}.qms.unsaved`)
  const when = relativeTime(at, locale.value)
  const name = by && by !== '0' ? store.userById(by)?.name : ''
  return name ? t(`${S}.qms.savedBy`, { when, name }) : t(`${S}.qms.saved`, { when })
})

const status = ref('idle')
const savedAt = ref(null)
const saveError = ref(null)

async function save() {
  if (status.value === 'saving' || problems.value.length) return
  status.value = 'saving'
  saveError.value = null
  try {
    await store.saveSummary(props.project, summaryUpdate(props.project, form.value, template.value))
    form.value = copy(saved.value)
    savedAt.value = new Date()
    status.value = 'saved'
  } catch (err) {
    saveError.value = err
    status.value = 'error'
  }
}
</script>
