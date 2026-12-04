<template>
  <div class="flex flex-col gap-3 lg:gap-4" data-test-id="lbl-register">
    <SectionLead :text="lead">
      <span
        v-if="!loading"
        class="text-xs text-muted-color whitespace-nowrap"
        data-test-id="lbl-counts"
      >
        {{ $t(`${BASE}.count`, { own: own.length, global: global.length }) }}
      </span>
    </SectionLead>

    <ReadOnlyNotice v-if="readOnly" data-test-id="lbl-read-only">
      {{ $t('project.console.labels.readOnly') }}
    </ReadOnlyNotice>

    <RegisterToolbar v-if="editable" :searchable="false" test-id="lbl">
      <template #actions>
        <Button
          :label="$t(`${BASE}.new`)"
          icon="pi pi-plus"
          size="small"
          data-test-id="lbl-new"
          @click="openForm()"
        />
      </template>
    </RegisterToolbar>

    <CPanel flush>
      <DataTable
        :pt="LIST_PT"
        :value="paged"
        :loading="loading"
        data-key="labelDefinitionID"
        :row-hover="editable"
        :row-class="d => (editable && isOwn(d) ? 'cursor-pointer' : '')"
        data-test-id="lbl-table"
        @row-click="editable && isOwn($event.data) && openForm($event.data)"
      >
        <Column :header="$t(`${BASE}.columns.label`)">
          <template #body="{ data: d }">
            <div class="flex flex-col items-start gap-1" :data-test-id="`lbl-row-${d.key}`">
              <CLabel :name="d.name" :color="d.color" :icon="d.icon" />
              <span
                v-if="d.description"
                class="text-xs text-muted-color whitespace-normal [overflow-wrap:anywhere]"
              >
                {{ d.description }}
              </span>
            </div>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.key`)">
          <template #body="{ data: d }">
            <code class="text-xs text-muted-color">{{ d.key }}</code>
          </template>
        </Column>
        <Column :header="$t(`${BASE}.columns.scope`)">
          <template #body="{ data: d }">
            <span :class="{ 'text-muted-color': !isOwn(d) }">
              {{
                isOwn(d)
                  ? $t('general.resourceLabels.scope.project')
                  : $t('general.resourceLabels.scope.global')
              }}
            </span>
          </template>
        </Column>
        <Column v-if="hasMenus" class="w-px">
          <template #header>
            <span class="sr-only">{{ $t('project.console.register.actionsColumn') }}</span>
          </template>
          <template #body="{ data: d }">
            <span class="flex justify-end">
              <CItemMenu
                v-if="isOwn(d)"
                :items="menuOf(d)"
                :label="itemMenu.label(d.name)"
                :test-id="`lbl-menu-${d.key}`"
              />
            </span>
          </template>
        </Column>
        <template #empty>
          <CEmptyState bare data-test-id="lbl-empty">{{ $t(`${BASE}.empty`) }}</CEmptyState>
        </template>
      </DataTable>
    </CPanel>

    <RegisterPager :pages="pages" test-id="lbl" />
    <p class="text-xs text-muted-color">{{ $t(`${BASE}.globalNote`) }}</p>

    <CDialog
      v-model:visible="formVisible"
      :title="editing ? $t(`${BASE}.editTitle`) : $t(`${BASE}.new`)"
      size="md"
    >
      <CLabelForm v-model="draft" :error="formError" @submit="save" />
      <template #footer>
        <div class="flex justify-end gap-2">
          <Button
            :label="$t('general.label.cancel')"
            severity="secondary"
            text
            size="small"
            @click="formVisible = false"
          />
          <Button
            :label="$t('general.label.save')"
            size="small"
            :loading="saving"
            data-test-id="lbl-save"
            @click="save"
          />
        </div>
      </template>
    </CDialog>
  </div>
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { useAreaCapability, useReadOnlyLine } from '../../composables/useAreaCapability'
import ReadOnlyNotice from '../shared/ReadOnlyNotice.vue'
import { useI18n } from 'vue-i18n'
import {
  components,
  invalidateLabelCatalogue,
  resourceKind,
  useClientPages,
  useConfirmDelete,
  useLabelCatalogue,
} from '@planetcrust/human-vue'
import { LIST_PT } from '../../config/projects'
import { useItemMenu } from '../../composables/useItemMenu'
import RegisterPager from '../shared/RegisterPager.vue'
import RegisterToolbar from '../shared/RegisterToolbar.vue'
import SectionLead from '../shared/SectionLead.vue'

// Setup › Labels: the labels this project defines, which only its resources
// can carry, listed with the global ones every resource can carry. A draft's
// own labels are made, changed and deleted here; global ones are managed in
// Admin › Labels.
const props = defineProps({
  project: { type: Object, required: true },
  lead: { type: String, default: '' },
  editable: { type: Boolean, default: false },
})

const mayEdit = useAreaCapability(() => props.project, 'setup.labels', 'edit')
const editable = computed(() => props.editable && mayEdit.value)
const readOnly = useReadOnlyLine(
  () => props.project,
  () => props.editable,
  mayEdit,
)

defineOptions({ inheritAttrs: false })

const BASE = 'project.console.labels'
const { CEmptyState, CItemMenu, CLabel, CLabelForm, CPanel } = components
const { t } = useI18n()
const $SystemAPI = inject('$SystemAPI')
const $toast = inject('$toast', null)
const { confirmDelete } = useConfirmDelete()

const projectID = computed(() => props.project?.projectID)
const { definitions, loading, create, load } = useLabelCatalogue(projectID)

const isOwn = d => !!d.projectID && d.projectID !== '0'
const own = computed(() => definitions.value.filter(isOwn))
const global = computed(() => definitions.value.filter(d => !isOwn(d)))
const rows = computed(() => [...own.value, ...global.value])
const pages = useClientPages(rows)
const paged = pages.rows

const formVisible = ref(false)
const editing = ref(null)
const LABEL = resourceKind('system:label-definition')
const draft = ref({ name: '', color: LABEL.hue, icon: LABEL.icon })
const formError = ref('')
const saving = ref(false)

function openForm(d = null) {
  editing.value = d
  draft.value = d
    ? { name: d.name, color: d.color, icon: d.icon }
    : { name: '', color: LABEL.hue, icon: LABEL.icon }
  formError.value = ''
  formVisible.value = true
}

async function save() {
  const name = draft.value.name.trim()
  if (!name) {
    formError.value = t('general.resourceLabels.form.nameRequired')
    return
  }
  saving.value = true
  formError.value = ''
  try {
    if (editing.value) {
      await $SystemAPI.labelDefinitionUpdate({
        ...draft.value,
        name,
        labelDefinitionID: editing.value.labelDefinitionID,
        description: editing.value.description,
        updatedAt: editing.value.updatedAt,
      })
      invalidateLabelCatalogue()
    } else {
      await create({ ...draft.value, name, projectID: projectID.value })
    }
    formVisible.value = false
    await load(true)
  } catch (e) {
    formError.value = e?.message || t('general.resourceLabels.form.failed')
  } finally {
    saving.value = false
  }
}

function remove(d) {
  confirmDelete({
    message: t(`${BASE}.deleteConfirm`),
    header: d.name,
    onConfirm: async () => {
      try {
        await $SystemAPI.labelDefinitionDelete({ labelDefinitionID: d.labelDefinitionID })
        invalidateLabelCatalogue()
        await load(true)
      } catch (e) {
        $toast?.toastErrorHandler(t(`${BASE}.deleteFailed`))(e)
      }
    },
  })
}

// An own label's ⋮: Permissions on the label for whoever may grant, then
// Delete on an editable draft. Global labels are managed in Admin › Labels.
const itemMenu = useItemMenu()
const menuOf = itemMenu.registerMenu({
  type: 'corteza::system:label-definition',
  idOf: d => d.labelDefinitionID,
  nameOf: d => d.name,
  editable,
  canGrant: d => !!d.canGrant,
  canDelete: isOwn,
  onDelete: remove,
})
const hasMenus = computed(() => own.value.some(d => menuOf(d).length))
</script>
