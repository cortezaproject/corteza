<template>
  <KnowledgeRegister
    :project="project"
    :editable="editable"
    :members="members"
    :lead="lead"
    :view="view"
    :answer="answer"
    :answering="answering"
    @answer="answerKnowledgeBases"
  />
</template>

<script setup>
import { computed, inject, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAreaCapability } from '../../composables/useAreaCapability'
import { knowledgeBasesAnswer } from '../../config/knowledgeRegister'
import { useConsoleStore } from '../../stores/console'
import KnowledgeRegister from './KnowledgeRegister.vue'

// Govern › Data Governance: what the version records about its data —
// today the knowledge bases it retrieves from, behind the question whether
// it has any. The answer is the version's own, saved as soon as it is given.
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

const mayEdit = useAreaCapability(() => props.project, 'govern.dataGovernance', 'edit')
const editable = computed(() => props.editable && mayEdit.value)

const answer = computed(() => knowledgeBasesAnswer(props.project))
const answering = ref(false)

const answerKnowledgeBases = async value => {
  if (!editable.value || answering.value || value === answer.value) return
  answering.value = true
  try {
    await store.setDataGovernance(props.project, { knowledgeBases: value })
  } catch (err) {
    $toast?.toastErrorHandler(t('project.console.dataGovernance.saveFailed'))(err)
  } finally {
    answering.value = false
  }
}
</script>
