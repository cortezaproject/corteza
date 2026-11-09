<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="desk-settings">
    <CNotice v-if="!canEdit" tone="neutral" data-test-id="desk-settings-read-only">
      {{ $t(`${S}.readOnly`) }}
    </CNotice>
    <div class="flex flex-wrap items-center gap-3">
      <CSegmented v-model="tab" :options="tabs" option-value="key" test-id="desk-settings-tab" />
    </div>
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
    <DeskAdvisor
      v-else-if="tab === 'intake'"
      :advisor="draft.advisor"
      :editable="canEdit"
      @update="draft.advisor = $event"
    />
    <DeskChangeLog v-else />

    <CPanel
      v-if="canEdit && changes.length"
      class="sticky bottom-0"
      data-test-id="desk-settings-save-bar"
    >
      <div class="flex flex-col gap-3">
        <span class="text-item-title">
          {{ $t(`${S}.unsaved`, { count: changes.length }, changes.length) }}
        </span>
        <ul class="m-0 pl-5 flex flex-col gap-0.5 text-sm" data-test-id="desk-settings-changes">
          <li v-for="c in changes" :key="c.field" class="whitespace-normal break-words">
            {{ changeText(c) }}
          </li>
        </ul>
        <CFormGroup input-id="desk-settings-reason" :label="$t(`${S}.reason`)">
          <InputText
            id="desk-settings-reason"
            v-model="reason"
            :placeholder="$t(`${S}.reasonPlaceholder`)"
            fluid
            data-test-id="desk-settings-reason"
          />
        </CFormGroup>
        <div class="flex flex-wrap justify-end gap-2">
          <Button
            :label="$t(`${S}.discard`)"
            severity="secondary"
            outlined
            size="small"
            :disabled="saving"
            data-test-id="desk-settings-discard"
            @click="reset"
          />
          <Button
            :label="$t(`${S}.save`)"
            size="small"
            :loading="saving"
            :disabled="!reason.trim()"
            data-test-id="desk-settings-save"
            @click="save"
          />
        </div>
      </div>
    </CPanel>
  </div>
</template>

<script setup>
import { components, useRBACStore } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { advisorSettings, approvalTargets, deskChanges, slaSettings } from '../../config/sla'
import { useConsoleStore } from '../../stores/console'
import SectionLead from '../shared/SectionLead.vue'
import DeskAdvisor from './DeskAdvisor.vue'
import DeskApprovalTargets from './DeskApprovalTargets.vue'
import DeskChangeLog from './DeskChangeLog.vue'
import DeskQueues from './DeskQueues.vue'
import DeskSlaPolicies from './DeskSlaPolicies.vue'
import { useDeskChanges } from './useDeskChanges'

// Desk settings: the service levels requests are raised with, the decision
// targets of gate requests, who owns each queue, the triage advisor, and the
// log of every change. Each tab edits one draft; the Save bar
// lists what it changes and saves it with why, and the server logs it.
// Whoever may manage the organisation's settings changes them; the rest of
// the desk reads them.
const { CNotice, CPanel, CSegmented } = components

const S = 'project.console.desk.settings'
const { t } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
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
    },
    draft.value,
  ),
)
// What another tab or session saved shows, unless this one has edits.
watch(
  () => [store.deskSla, store.deskQueues, store.deskAdvisor, store.deskApprovalTargets],
  () => !changes.value.length && reset(),
)

const saving = ref(false)
async function save() {
  saving.value = true
  try {
    await store.saveDeskSettings({ ...draft.value, reason: reason.value.trim() })
    reset()
    tab.value = 'log'
  } catch (err) {
    $toast?.toastErrorHandler(t(`${S}.saveFailed`))(err)
  } finally {
    saving.value = false
  }
}

onMounted(() => {
  store.loadDeskSettings().catch(() => {})
})
</script>
