<template>
  <div class="flex items-center gap-0.5 flex-wrap px-4 pt-3" data-test-id="stage-bar">
    <div v-for="(stage, i) in stages" :key="stage.key" class="flex items-center min-w-0 flex-1">
      <span v-if="i > 0" class="w-5 h-0.5 rounded shrink-0 mx-0.5" :class="railClass(i)" />
      <button
        type="button"
        class="flex items-center gap-3 flex-1 min-w-0 h-14 px-3 rounded-xl border transition-colors"
        :class="
          current === stage.key
            ? 'bg-surface border-surface shadow-sm'
            : 'border-transparent hover:bg-surface hover:shadow-sm'
        "
        :title="$t(stage.labelKey)"
        :data-test-id="`stage-${stage.key}`"
        :data-state="stateOf(i)"
        @click="$emit('select', stage.key)"
      >
        <span
          class="w-9 h-9 rounded-full grid place-items-center shrink-0 text-base"
          :class="circleClass(i)"
        >
          <i :class="isDone(i) ? 'pi pi-check' : stage.icon" />
        </span>
        <span class="flex flex-col items-start min-w-0 leading-tight">
          <span class="text-xs font-bold tracking-wider text-muted-color">
            {{ $t('project.console.step', { n: i + 1 }) }}
          </span>
          <span
            class="text-base font-semibold truncate"
            :class="current === stage.key ? 'text-color' : 'text-muted-color'"
          >
            {{ $t(stage.labelKey) }}
          </span>
        </span>
      </button>
    </div>

    <span class="w-2 shrink-0" />

    <Button
      v-if="canPublish"
      :label="$t('project.console.publish')"
      icon="pi pi-send"
      size="small"
      :severity="current === 'publish' ? undefined : 'secondary'"
      :variant="current === 'publish' ? undefined : 'outlined'"
      data-test-id="stage-publish"
      @click="$emit('select', 'publish')"
    />
    <Button
      v-else
      :label="$t('project.console.changelog')"
      icon="pi pi-history"
      size="small"
      :severity="current === 'changelog' ? undefined : 'secondary'"
      :variant="current === 'changelog' ? undefined : 'outlined'"
      data-test-id="stage-changelog"
      @click="$emit('select', 'changelog')"
    />
  </div>
</template>

<script setup>
// The six-step stage bar. Steps before the current one read as done, except
// Setup, which is never "finished" — it stays editable throughout. The
// trailing button is Publish while the open version is a draft, Change log
// otherwise.
const props = defineProps({
  stages: { type: Array, required: true },
  current: { type: String, default: '' },
  canPublish: { type: Boolean, default: false },
})

defineEmits(['select'])

const currentIndex = () => props.stages.findIndex(s => s.key === props.current)

const isDone = i => i > 0 && i < currentIndex()

const stateOf = i =>
  props.current === props.stages[i].key ? 'active' : isDone(i) ? 'done' : 'ahead'

const circleClass = i => {
  if (props.current === props.stages[i].key) return 'bg-primary text-primary-contrast'
  if (isDone(i)) return 'bg-teal-600 text-white'
  return 'bg-emphasis text-muted-color'
}

const railClass = i =>
  isDone(i) || props.current === props.stages[i].key ? 'bg-teal-600' : 'bg-emphasis'
</script>
