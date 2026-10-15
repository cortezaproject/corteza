<template>
  <PersonalDataRegister
    v-if="showing !== 'kb-'"
    :class="showing ? '' : 'px-5 pt-5'"
    :project="project"
    :editable="editable"
    :view="view"
    :answers="pdAnswers"
    :answering="answering"
    @answer="answer"
  />
  <KnowledgeRegister
    v-if="showing !== 'pd-'"
    :class="showing ? '' : 'p-5'"
    :project="project"
    :editable="editable"
    :members="members"
    :view="view"
    :answer="kbAnswer"
    :answering="answering"
    @answer="answer"
  />
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { useOpenPanel } from '../../composables/useOpenPanel'
import { openSubPanelPrefix } from '../../composables/useOpenSubPanel'
import { knowledgeBasesAnswer } from '../../config/knowledgeRegister'
import { personalDataAnswers } from '../../config/personalData'
import { useConsoleStore } from '../../stores/console'
import KnowledgeRegister from './KnowledgeRegister.vue'
import PersonalDataRegister from './PersonalDataRegister.vue'

// Govern › Data Governance: what the version records about its data — the
// personal data it collects and the knowledge bases it retrieves from, each
// behind its question. The answers are the version's own, saved as soon as
// each is given; an open panel shows alone.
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
