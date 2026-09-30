<template>
  <div class="p-5 flex flex-col gap-4" data-test-id="role-register">
    <SectionLead :text="$t('project.console.leads.members', { project: project.name })" />

    <div v-if="loading" class="flex flex-col gap-3">
      <div v-for="n in 4" :key="n" class="h-24 rounded-xl bg-emphasis animate-pulse" />
    </div>

    <CEmptyState v-else-if="failed" data-test-id="roles-failed">
      {{ $t('project.console.roles.loadFailed') }}
    </CEmptyState>

    <CEmptyState v-else-if="!roles.length" data-test-id="roles-empty">
      {{ $t('project.console.roles.empty') }}
    </CEmptyState>

    <section
      v-else
      class="bg-surface border border-surface rounded-xl overflow-hidden"
      data-test-id="roles-card"
    >
      <header class="flex flex-col gap-2 px-4 py-3 border-b border-surface">
        <div class="flex items-center gap-3">
          <span class="w-8 h-8 rounded-lg grid place-items-center shrink-0" :class="purplePill">
            <i class="pi pi-users" />
          </span>
          <span class="flex-1 text-sm font-semibold text-color">
            {{ $t('project.console.roles.card') }}
          </span>
          <span class="text-xs text-muted-color whitespace-nowrap" data-test-id="roles-counts">
            {{ countsLabel }}
          </span>
        </div>
        <div class="flex items-center gap-4 flex-wrap text-xs text-muted-color">
          <span v-for="cap in CAPS" :key="cap" class="inline-flex items-center gap-1.5">
            <span class="rounded bg-emphasis px-1.5 py-0.5 font-bold text-color">
              {{ CAP_ABBR[cap] }}
            </span>
            {{ capName(cap) }}
          </span>
        </div>
        <p class="text-xs text-muted-color">{{ $t('project.console.roles.enforcement') }}</p>
      </header>

      <div
        v-for="r in roles"
        :key="r.role"
        class="flex flex-col gap-3 px-4 py-4 border-b border-surface last:border-b-0 md:flex-row md:gap-6"
        :data-test-id="`role-row-${r.role}`"
      >
        <div class="md:w-48 shrink-0 flex flex-col gap-1">
          <span class="text-sm font-semibold text-color">{{ roleName(r.role) }}</span>
          <span
            v-if="r.customised"
            v-tooltip.bottom="$t('project.console.roles.customisedHint')"
            class="self-start"
            :data-test-id="`role-customised-${r.role}`"
          >
            <StatusPill tone="governance" icon="pi pi-sliders-h">
              {{ $t('project.console.roles.customised') }}
            </StatusPill>
          </span>
        </div>

        <div class="flex-1 min-w-0 flex flex-col gap-2">
          <p class="text-sm text-muted-color">{{ $t(roleBlurbKey(r.role)) }}</p>
          <div class="flex flex-wrap gap-1.5">
            <RoleChip
              v-for="stage in STAGE_KEYS"
              :key="stage"
              :chip="chipFor(r.capabilities, stage)"
              :label="stageName(stage)"
              :text="chipText(chipFor(r.capabilities, stage))"
              :tooltip="chipTooltip(r.capabilities, stage)"
              :test-id="`role-chip-${r.role}-${stage}`"
            />
          </div>
          <div
            v-if="r.userIDs.length"
            class="flex flex-wrap gap-1.5"
            :data-test-id="`role-holders-${r.role}`"
          >
            <HolderPill v-for="id in r.userIDs" :key="id" :name="userName(id)" />
          </div>
          <p v-else class="text-xs text-muted-color">{{ $t('project.console.roles.nobody') }}</p>
          <p
            v-if="r.implicit"
            class="flex items-center gap-1.5 text-xs text-muted-color"
            :data-test-id="`role-implicit-${r.role}`"
          >
            <i class="pi pi-lock text-xs" />
            {{ $t('project.console.roles.implicit') }}
          </p>
        </div>

        <div class="flex items-start gap-2 shrink-0 md:flex-col md:items-end">
          <span
            class="rounded-full px-2 py-0.5 text-xs font-bold whitespace-nowrap"
            :class="r.userIDs.length ? purplePill : 'bg-emphasis text-muted-color'"
            :data-test-id="`role-count-${r.role}`"
          >
            {{
              $t('project.console.roles.memberCount', { count: r.userIDs.length }, r.userIDs.length)
            }}
          </span>
          <Button
            v-if="canManage && !r.implicit"
            :label="$t('project.console.roles.edit')"
            :aria-label="$t('project.console.roles.editRole', { role: roleName(r.role) })"
            icon="pi pi-pencil"
            size="small"
            severity="secondary"
            variant="outlined"
            :data-test-id="`role-edit-${r.role}`"
            @click="editing = r.role"
          />
        </div>
      </div>
    </section>

    <RoleDialog
      v-if="editingRole"
      :visible="!!editingRole"
      :project="project"
      :role="editingRole"
      @update:visible="editing = $event ? editing : ''"
    />
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, inject, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../../composables/useRoleText'
import { hue } from '../../config/palette'
import { CAP_ABBR, CAPS, holderCount, roleBlurbKey, STAGE_KEYS } from '../../config/projectRoles'
import { useConsoleStore } from '../../stores/console'
import SectionLead from '../shared/SectionLead.vue'
import StatusPill from '../StatusPill.vue'
import HolderPill from './HolderPill.vue'
import RoleChip from './RoleChip.vue'
import RoleDialog from './RoleDialog.vue'

// Setup › Project roles and members: the six roles a person can hold on the
// project chain, what each may do per stage and who holds it. People who may
// manage members open a role to change its holders and capabilities.
const props = defineProps({
  project: { type: Object, required: true },
})

// The shell's other section props (editable, members, lead, view) are not
// used: roles are chain-wide and editable whenever members may be managed.
defineOptions({ inheritAttrs: false })

const { CEmptyState } = components
const { t } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { roleName, stageName, capName, chipFor, chipText, chipTooltip } = useRoleText()

const loading = ref(true)
const failed = ref(false)
const editing = ref('')

const purplePill = [hue('purple').bg, hue('purple').text].join(' ')

const roles = computed(() => store.rolesFor(props.project))
const canManage = computed(() => !!props.project.canManageMembers)
const editingRole = computed(() => roles.value.find(r => r.role === editing.value) || null)

const countsLabel = computed(() => {
  const members = holderCount(roles.value)
  return [
    t('project.console.roles.roleCount', { count: roles.value.length }, roles.value.length),
    t('project.console.roles.memberCount', { count: members }, members),
  ].join(' · ')
})

const userName = id => store.userById(id)?.name || id

onMounted(async () => {
  try {
    await store.loadRoles(props.project)
  } catch (err) {
    failed.value = true
    $toast?.toastErrorHandler(t('project.console.roles.loadFailed'))(err)
  } finally {
    loading.value = false
  }
})
</script>
