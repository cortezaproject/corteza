<template>
  <Dialog
    :visible="visible"
    modal
    :header="roleName(role.role)"
    class="w-full max-w-4xl"
    data-test-id="role-dialog"
    @update:visible="$emit('update:visible', $event)"
  >
    <div class="flex flex-col gap-6">
      <p class="text-sm text-muted-color">{{ $t(roleBlurbKey(role.role)) }}</p>

      <section class="flex flex-col gap-3">
        <PartHeading
          :n="1"
          :title="$t('project.console.roles.dialog.holders')"
          :text="$t('project.console.roles.dialog.holdersLead')"
          :count="role.userIDs.length"
        />
        <div v-if="role.userIDs.length" class="flex flex-wrap gap-1.5">
          <HolderPill
            v-for="id in role.userIDs"
            :key="id"
            :name="userName(id)"
            removable
            :busy="busyUser === id"
            :remove-label="
              $t('project.console.roles.dialog.remove', {
                name: userName(id),
                role: roleName(role.role),
              })
            "
            :test-id="`role-holder-remove-${id}`"
            @remove="remove(id)"
          />
        </div>
        <p v-else class="text-xs text-muted-color">{{ $t('project.console.roles.nobody') }}</p>

        <div class="flex flex-col gap-1">
          <IconField>
            <InputIcon :class="searching ? 'pi pi-spin pi-spinner' : 'pi pi-search'" />
            <InputText
              v-model="query"
              class="w-full"
              size="small"
              :placeholder="
                $t('project.console.roles.dialog.search', { role: roleName(role.role) })
              "
              :aria-label="$t('project.console.roles.dialog.search', { role: roleName(role.role) })"
              data-test-id="role-people-search"
            />
          </IconField>
          <ul
            v-if="query.trim() && !searching && results.length"
            class="flex flex-col border border-surface rounded-lg overflow-hidden"
          >
            <li
              v-for="u in results"
              :key="u.id"
              class="flex items-center gap-3 px-3 py-2 border-b border-surface last:border-b-0"
              data-test-id="role-people-result"
            >
              <div class="flex-1 min-w-0">
                <div class="text-sm font-medium text-color truncate">{{ u.name }}</div>
                <div class="text-xs text-muted-color truncate">{{ u.email }}</div>
              </div>
              <Button
                :label="$t('project.console.roles.dialog.add')"
                icon="pi pi-plus"
                size="small"
                severity="secondary"
                variant="outlined"
                :loading="busyUser === u.id"
                :data-test-id="`role-people-add-${u.id}`"
                @click="add(u)"
              />
            </li>
          </ul>
          <p
            v-else-if="query.trim() && !searching && searched"
            class="text-xs text-muted-color px-1 py-1"
            data-test-id="role-people-none"
          >
            {{ $t('project.console.roles.dialog.noMatch') }}
          </p>
        </div>
      </section>

      <section class="flex flex-col gap-3">
        <PartHeading
          :n="2"
          :title="$t('project.console.roles.dialog.capabilities')"
          :text="$t('project.console.roles.dialog.capabilitiesLead')"
        />

        <div class="border border-surface rounded-xl overflow-hidden" data-test-id="role-matrix">
          <div
            class="flex items-center gap-2 px-3 py-2 bg-emphasis border-b border-surface text-xs font-semibold text-muted-color"
          >
            <span class="flex-1 uppercase tracking-wide">
              {{ $t('project.console.roles.dialog.area') }}
            </span>
            <span v-for="cap in CAPS" :key="cap" class="w-20 text-center leading-tight">
              {{ capName(cap) }}
            </span>
          </div>

          <template v-for="stage in STAGE_KEYS" :key="stage">
            <div class="flex items-center gap-2 px-3 py-2 border-b border-surface">
              <Button
                v-tooltip.bottom="
                  $t(`project.console.roles.dialog.${open[stage] ? 'collapse' : 'expand'}`, {
                    stage: stageName(stage),
                  })
                "
                :aria-label="
                  $t(`project.console.roles.dialog.${open[stage] ? 'collapse' : 'expand'}`, {
                    stage: stageName(stage),
                  })
                "
                :aria-expanded="!!open[stage]"
                :icon="open[stage] ? 'pi pi-chevron-down' : 'pi pi-chevron-right'"
                size="small"
                severity="secondary"
                variant="outlined"
                :data-test-id="`role-expand-${stage}`"
                @click="open[stage] = !open[stage]"
              />
              <div class="flex-1 min-w-0">
                <div class="text-sm font-semibold text-color">{{ stageName(stage) }}</div>
                <div class="text-xs text-muted-color">{{ stageNote(stage) }}</div>
              </div>
              <CapCell
                v-for="cap in CAPS"
                :key="cap"
                :cap="cap"
                :on="areaCaps(draft, stage).caps.includes(cap)"
                own
                :label="
                  $t('project.console.roles.dialog.toggle', {
                    cap: capName(cap),
                    area: stageName(stage),
                  })
                "
                :test-id="`role-cell-${stage}-${cap}`"
                @toggle="toggle(stage, cap)"
              />
            </div>

            <template v-if="open[stage]">
              <div
                v-for="section in sectionsOf(stage)"
                :key="section"
                class="flex items-center gap-2 py-1.5 pl-12 pr-3 border-b border-surface bg-emphasis"
                :data-test-id="`role-section-${stage}.${section}`"
              >
                <div class="flex-1 min-w-0 flex items-center gap-2 flex-wrap">
                  <span class="text-sm text-color">{{ sectionName(section) }}</span>
                  <StatusPill :tone="sectionCaps(draft, stage, section).own ? 'draft' : 'neutral'">
                    {{
                      sectionCaps(draft, stage, section).own
                        ? $t('project.console.roles.dialog.ownRule')
                        : $t('project.console.roles.dialog.inherits')
                    }}
                  </StatusPill>
                  <Button
                    v-if="sectionCaps(draft, stage, section).own"
                    v-tooltip.bottom="
                      $t('project.console.roles.dialog.resetSectionHint', {
                        stage: stageName(stage),
                      })
                    "
                    :label="$t('project.console.roles.dialog.resetSection')"
                    icon="pi pi-undo"
                    size="small"
                    severity="secondary"
                    variant="text"
                    :data-test-id="`role-section-reset-${stage}.${section}`"
                    @click="draft = resetSection(draft, sectionArea(stage, section))"
                  />
                </div>
                <CapCell
                  v-for="cap in CAPS"
                  :key="cap"
                  :cap="cap"
                  :on="sectionCaps(draft, stage, section).caps.includes(cap)"
                  :own="sectionCaps(draft, stage, section).own"
                  :label="
                    $t('project.console.roles.dialog.toggle', {
                      cap: capName(cap),
                      area: sectionName(section),
                    })
                  "
                  :test-id="`role-cell-${stage}.${section}-${cap}`"
                  @toggle="toggle(sectionArea(stage, section), cap)"
                />
              </div>
            </template>
          </template>
        </div>

        <p class="text-xs text-muted-color" data-test-id="role-sentence">
          {{ sentence(role.role, draft) }}
        </p>
      </section>
    </div>

    <template #footer>
      <Button
        v-if="role.customised"
        :label="$t('project.console.roles.dialog.resetDefaults')"
        icon="pi pi-undo"
        severity="secondary"
        variant="text"
        class="mr-auto"
        :loading="resetting"
        data-test-id="role-reset"
        @click="resetDefaults"
      />
      <Button
        :label="$t('project.console.roles.dialog.cancel')"
        severity="secondary"
        variant="text"
        data-test-id="role-cancel"
        @click="$emit('update:visible', false)"
      />
      <Button
        :label="$t('project.console.roles.dialog.save')"
        :disabled="unchanged"
        :loading="saving"
        data-test-id="role-save"
        @click="save"
      />
    </template>
  </Dialog>
</template>

<script setup>
import { computed, inject, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoleText } from '../../composables/useRoleText'
import {
  areaCaps,
  CAPS,
  resetSection,
  roleBlurbKey,
  sameCapabilities,
  sectionArea,
  sectionCaps,
  sectionsOf,
  STAGE_KEYS,
  stageSummary,
  toggleCap,
} from '../../config/projectRoles'
import { useConsoleStore } from '../../stores/console'
import PartHeading from '../shared/PartHeading.vue'
import StatusPill from '../StatusPill.vue'
import CapCell from './CapCell.vue'
import HolderPill from './HolderPill.vue'

// One project role opened for change: who holds it, changed at once, and what
// it may do per stage and section, saved together.
const props = defineProps({
  visible: { type: Boolean, default: false },
  project: { type: Object, required: true },
  role: { type: Object, required: true },
})

const emit = defineEmits(['update:visible'])

const { t } = useI18n()
const $toast = inject('$toast', null)
const $SystemAPI = inject('$SystemAPI')
const store = useConsoleStore()
const { roleName, stageName, sectionName, capName, sentence } = useRoleText()

const clone = v => JSON.parse(JSON.stringify(v || {}))

// --- holders -------------------------------------------------------------------

const RESULTS = 5

const userName = id => store.userById(id)?.name || id

const query = ref('')
const results = ref([])
const searching = ref(false)
const searched = ref(false)
const busyUser = ref('')

let timer = null
let seq = 0

const search = async q => {
  const mine = ++seq
  searching.value = true
  try {
    const { set = [] } = await $SystemAPI.userList({ query: q, limit: RESULTS * 3, sort: 'name' })
    if (mine !== seq) return
    const held = new Set(props.role.userIDs)
    results.value = (set || [])
      .filter(u => !u.suspendedAt && !held.has(String(u.userID)))
      .slice(0, RESULTS)
      .map(u => ({
        id: String(u.userID),
        name: u.name || u.username || u.email || String(u.userID),
        email: u.email || '',
      }))
    searched.value = true
  } catch (err) {
    if (mine === seq) $toast?.toastErrorHandler(t('project.console.roles.dialog.searchFailed'))(err)
  } finally {
    if (mine === seq) searching.value = false
  }
}

watch(query, q => {
  clearTimeout(timer)
  searched.value = false
  results.value = []
  if (!q.trim()) {
    seq++
    searching.value = false
    return
  }
  timer = setTimeout(() => search(q.trim()), 250)
})

const add = async user => {
  busyUser.value = user.id
  try {
    await store.addMember(props.project, user.id, props.role.role)
    results.value = results.value.filter(u => u.id !== user.id)
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.roles.dialog.addFailed'))(err)
  } finally {
    busyUser.value = ''
  }
}

const remove = async id => {
  busyUser.value = id
  try {
    await store.removeMember(props.project, id, props.role.role)
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.roles.dialog.removeFailed'))(err)
  } finally {
    busyUser.value = ''
  }
}

// --- capabilities ----------------------------------------------------------------

const draft = ref(clone(props.role.capabilities))
const open = reactive({})
const saving = ref(false)
const resetting = ref(false)

watch(
  () => props.role.role,
  () => {
    draft.value = clone(props.role.capabilities)
    query.value = ''
  },
)

const unchanged = computed(() => sameCapabilities(draft.value, props.role.capabilities))

const toggle = (area, cap) => {
  draft.value = toggleCap(draft.value, area, cap)
}

const stageNote = stage => {
  const { total, own } = stageSummary(draft.value, stage)
  return own
    ? t('project.console.roles.dialog.someOwn', { total, own }, own)
    : t('project.console.roles.dialog.allInherit', { count: total })
}

const save = async () => {
  saving.value = true
  try {
    await store.updateRole(props.project, props.role.role, draft.value)
    emit('update:visible', false)
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.roles.dialog.saveFailed'))(err)
  } finally {
    saving.value = false
  }
}

const resetDefaults = async () => {
  resetting.value = true
  try {
    await store.resetRole(props.project, props.role.role)
    const fresh = store.rolesFor(props.project).find(r => r.role === props.role.role)
    draft.value = clone(fresh?.capabilities)
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.roles.dialog.resetFailed'))(err)
  } finally {
    resetting.value = false
  }
}
</script>
