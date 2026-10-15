<template>
  <PersonalDataRegister
    v-if="showing !== 'kb-'"
    :class="showing ? '' : 'px-5 pt-5'"
    :project="project"
    :editable="editable"
    :view="view"
    :answers="pdAnswers"
    :answering="answering"
    :records="fieldGroups"
    :modules="modules"
    :module-of="moduleOf"
    @answer="answer"
  />
  <div v-if="!showing" class="px-5 pt-5">
    <FieldClassificationCard
      :project="project"
      :editable="editable"
      :modules="modules"
      :personal-collected="pdAnswers.personalData === 'yes'"
      :field-groups="fieldGroups"
      :knowledge-entries="kbAnswer === 'yes' ? knowledgeRegister.items.value : []"
    />
  </div>
  <KnowledgeRegister
    v-if="showing !== 'pd-'"
    :class="showing ? '' : 'p-5'"
    :project="project"
    :editable="editable"
    :members="members"
    :view="view"
    :answer="kbAnswer"
    :answering="answering"
    :records="knowledgeRegister"
    :modules="modules"
    :module-of="moduleOf"
    @answer="answer"
  />
</template>

<script setup>
import { computed, inject, onMounted, ref, toRef } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { openSubPanelPrefix } from '../../composables/useOpenSubPanel'
import { useProjectModules } from '../../composables/useProjectModules'
import { useRecords } from '../../composables/useRecords'
import {
  knowledgeBasesAnswer,
  knowledgeRegisterFromApi,
  knowledgeRegisterPayload,
} from '../../config/knowledgeRegister'
import {
  personalDataAnswers,
  personalDataGroupFromApi,
  personalDataGroupPayload,
} from '../../config/personalData'
import { useConsoleStore } from '../../stores/console'
import FieldClassificationCard from './FieldClassificationCard.vue'
import KnowledgeRegister from './KnowledgeRegister.vue'
import PersonalDataRegister from './PersonalDataRegister.vue'

// Govern › Data Governance: what the version records about its data — the
// personal data it collects, the sensitivity of every field, and the
// knowledge bases it retrieves from. The section holds the field groups, the
// knowledge register and the modules once, for every card that reads them;
// the answers are the version's own, saved as soon as each is given; an open
// panel shows alone.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const { t } = useI18n()
const $toast = inject('$toast', null)
const store = useConsoleStore()
const { openId } = useOpenPanel()

const mayEdit = useAreaCapability(() => props.project, 'govern.dataGovernance', 'edit')
const editable = computed(() => props.editable && mayEdit.value)

const showing = computed(() => openSubPanelPrefix(openId.value, ['pd-', 'kb-']))

const project = toRef(props, 'project')
const fieldGroups = useRecords(project, {
  list: 'projectPersonalDataGroupList',
  create: 'projectPersonalDataGroupCreate',
  update: 'projectPersonalDataGroupUpdate',
  remove: 'projectPersonalDataGroupDelete',
  idKey: 'projectPersonalDataGroupID',
  fromApi: personalDataGroupFromApi,
  toPayload: personalDataGroupPayload,
})
const knowledgeRegister = useRecords(project, {
  list: 'projectKnowledgeRegisterList',
  create: 'projectKnowledgeRegisterCreate',
  update: 'projectKnowledgeRegisterUpdate',
  remove: 'projectKnowledgeRegisterDelete',
  idKey: 'projectKnowledgeRegisterID',
  fromApi: knowledgeRegisterFromApi,
  toPayload: knowledgeRegisterPayload,
})
const { modules, load: loadModules, moduleOf } = useProjectModules(project)

onMounted(() =>
  Promise.all([fieldGroups.load(), knowledgeRegister.load(), loadModules()]).catch(err =>
    $toast?.toastErrorHandler(t('project.console.panel.loadFailed'))(err),
  ),
)

const kbAnswer = computed(() => knowledgeBasesAnswer(props.project))
const pdAnswers = computed(() => personalDataAnswers(props.project))
const answering = ref(false)

const answer = async patch => {
  if (!editable.value || answering.value) return
  answering.value = true
  try {
    await store.setDataGovernance(props.project, patch)
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.dataGovernance.saveFailed'))(err)
  } finally {
    answering.value = false
  }
}
</script>
