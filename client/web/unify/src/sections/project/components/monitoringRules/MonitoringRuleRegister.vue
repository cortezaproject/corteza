<template>
  <RuleList v-if="!openId" :lead="lead" :view="view" />
  <RuleEditor v-else />
</template>

<script setup>
import RuleEditor from './RuleEditor.vue'
import RuleList from './RuleList.vue'
import { useRuleRegister } from './useRuleRegister'

// Govern › Monitoring Rules: the version's rules as cards, each a pattern of
// logged events that tells the project one of its risk scenarios is
// happening. One opens in the editor beside the requests it files in Manage
// when it fires.
const props = defineProps({
  project: { type: Object, required: true },
  editable: { type: Boolean, default: false },
  members: { type: Array, default: () => [] },
  lead: { type: String, default: '' },
  view: { type: String, default: 'cards' },
})

const { openId } = useRuleRegister(props)
</script>
