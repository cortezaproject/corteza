<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="desk-settings">
    <CNotice v-if="!canEdit" tone="neutral" data-test-id="desk-settings-read-only">
      {{ $t(`${S}.readOnly`) }}
    </CNotice>
    <Teleport :to="paneToolbar" :disabled="!paneToolbar" defer>
      <PanelTabs v-model="tab" :tabs="tabs" test-id="desk-settings" />
    </Teleport>
    <Teleport v-if="canEdit" :to="paneActions" :disabled="!paneActions" defer>
      <SaveStatus :status="status" :saved-at="savedAt" :dirty="dirty" @retry="confirming = true" />
      <Button
        :label="$t(`${S}.save`)"
        icon="pi pi-check"
        size="small"
        :disabled="!dirty"
        :loading="status === 'saving'"
        data-test-id="desk-settings-save"
        @click="confirming = true"
      />
    </Teleport>
    <PanelBody class="flex flex-col gap-3 lg:gap-4">
      <SectionLead :text="$t(`${S}.${tab}.lead`)" />
      <DeskSlaPolicies
        v-if="tab === 'sla'"
        :sla="draft.sla"
        :editable="canEdit"
        @update="draft.sla = $event"
      >
        <template #after-standard>
          <DeskApprovalTargets
            :approvals="draft.approvals"
            :editable="canEdit"
            @update="draft.approvals = $event"
          />
        </template>
      </DeskSlaPolicies>
      <DeskQueues
        v-else-if="tab === 'queues'"
        :queues="draft.queues"
        :editable="canEdit"
        @update="draft.queues = $event"
      />
      <template v-else-if="tab === 'intake'">
        <DeskChannels :intake="draft.intake" :editable="canEdit" @update="draft.intake = $event" />
        <DeskAdvisor
          :advisor="draft.advisor"
          :editable="canEdit"
          @update="draft.advisor = $event"
        />
      </template>
      <DeskChangeLog v-else />
    </PanelBody>

    <CDialog
      v-model:visible="confirming"
      :title="$t(`${S}.confirmTitle`, { count: changes.length }, changes.length)"
      size="sm"
      data-test-id="desk-settings-confirm-dialog"
    >
      <div class="flex flex-col gap-4">
        <ul class="m-0 ps-5 flex flex-col gap-0.5 text-sm" data-test-id="desk-settings-changes">
          <li v-for="c in changes" :key="c.field" class="whitespace-normal break-words">
            {{ changeText(c) }}
          </li>
        </ul>
        <CFormGroup input-id="desk-settings-reason" :label="`${$t(`${S}.reason`)} *`">
          <InputText
            id="desk-settings-reason"
            v-model="reason"
            :placeholder="$t(`${S}.reasonPlaceholder`)"
            fluid
            autofocus
            data-test-id="desk-settings-reason"
          />
        </CFormGroup>
      </div>
      <template #footer>
        <Button
          :label="$t(`${S}.cancel`)"
          severity="secondary"
          variant="text"
          size="small"
          :disabled="status === 'saving'"
          data-test-id="desk-settings-cancel"
          @click="confirming = false"
        />
        <Button
          :label="$t(`${S}.save`)"
          size="small"
          :loading="status === 'saving'"
          :disabled="!reason.trim()"
          data-test-id="desk-settings-confirm"
          @click="save"
        />
      </template>
    </CDialog>
  </div>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  advisorSettings,
  approvalTargets,
  channelsWithIDs,
  deskChanges,
  intakeChannels,
  slaSettings,
} from '../../config/sla'
import { useConsoleStore } from '../../stores/console'
import { useDeskSettingsLoad } from '../../composables/useDeskSettingsLoad'
import { useUnsavedGuard } from '../../composables/useUnsavedGuard'
import PanelBody from '../shared/PanelBody.vue'
import PanelTabs from '../shared/PanelTabs.vue'
import SaveStatus from '../shared/SaveStatus.vue'
import SectionLead from '../shared/SectionLead.vue'
import DeskAdvisor from './DeskAdvisor.vue'
import DeskApprovalTargets from './DeskApprovalTargets.vue'
import DeskChangeLog from './DeskChangeLog.vue'
import DeskChannels from './DeskChannels.vue'
import DeskQueues from './DeskQueues.vue'
import DeskSlaPolicies from './DeskSlaPolicies.vue'
import { useDeskChanges } from './useDeskChanges'

// Desk settings: the service levels requests are raised with, the decision
// targets of gate requests, who owns each queue, the intake channels and the
// triage advisor, and the log of every change. Each tab edits one draft; Save, top right, opens a
// dialog that lists what it changes and asks why, and the server logs both.
// Whoever may manage the organisation's settings changes them; the rest of
// the desk reads them.
const { CDialog, CNotice } = components

const S = 'project.console.desk.settings'
const { t } = useI18n()
const paneToolbar = inject('projectPaneToolbar', null)
const paneActions = inject('projectPaneActions', null)
const $toast = inject('$toast', null)
const store = useConsoleStore()
const loadDesk = useDeskSettingsLoad()
const rbac = useRBACStore()
const { changeText } = useDeskChanges()

const canEdit = computed(() => rbac.can('system/', 'settings.manage'))

const tab = ref('sla')
const tabs = computed(() =>
  ['sla', 'queues', 'intake', 'log'].map(key => ({ key, label: t(`${S}.tabs.${key}`) })),
)

const stored = () => ({
  sla: slaSettings(store.deskSla),
  queues: JSON.parse(JSON.stringify(store.deskQueues || {})),
  advisor: advisorSettings(store.deskAdvisor),
  approvals: approvalTargets(store.deskApprovalTargets),
  intake: { channels: intakeChannels(store.deskIntake) },
})
const draft = ref(stored())
const reason = ref('')
const reset = () => {
  draft.value = stored()
  reason.value = ''
}
const changes = computed(() =>
  deskChanges(
    {
      sla: store.deskSla,
      queues: store.deskQueues,
      advisor: store.deskAdvisor,
      approvals: store.deskApprovalTargets,
      intake: store.deskIntake,
    },
    draft.value,
  ),
)
// What another tab or session saved shows, unless this one has edits.
watch(
  () => [
    store.deskSla,
    store.deskQueues,
    store.deskAdvisor,
    store.deskApprovalTargets,
    store.deskIntake,
  ],
  () => !changes.value.length && reset(),
)

const dirty = computed(() => canEdit.value && changes.value.length > 0)
useUnsavedGuard(dirty)

const confirming = ref(false)
const status = ref('idle')
const savedAt = ref(null)

async function save() {
  if (status.value === 'saving' || !reason.value.trim()) return
  status.value = 'saving'
  try {
    const intake = changes.value.some(c => c.field.startsWith('intake.'))
      ? { channels: channelsWithIDs(draft.value.intake.channels) }
      : undefined
    await store.saveDeskSettings({ ...draft.value, intake, reason: reason.value.trim() })
    reset()
    confirming.value = false
    savedAt.value = new Date()
    status.value = 'saved'
    tab.value = 'log'
  } catch (err) {
    status.value = 'error'
    $toast?.toastErrorHandler(t(`${S}.saveFailed`))(err)
  }
}

onMounted(() => {
  loadDesk({ fresh: true })
})
</script>
