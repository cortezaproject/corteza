<template>
  <section
    class="home-band relative flex flex-col gap-4 p-5 pr-12 md:flex-row md:gap-8"
    data-test-id="home-setup-checklist"
  >
    <Button
      icon="pi pi-times"
      variant="text"
      severity="secondary"
      size="small"
      rounded
      class="!absolute right-2 top-2"
      :aria-label="$t('home.setup.hide')"
      data-test-id="home-setup-hide"
      @click="confirmHide"
    />
    <div class="flex flex-col gap-2 md:w-2/5">
      <h2 class="m-0 text-xl font-semibold text-color">
        {{ firstTime ? $t('home.setup.welcomeTitle') : $t('home.setup.title') }}
      </h2>
      <p class="m-0 text-description">
        {{ firstTime ? $t('home.setup.welcomeLead') : $t('home.setup.lead') }}
      </p>
      <div class="flex items-center gap-3">
        <div class="h-1.5 flex-1 overflow-hidden rounded-full bg-emphasis">
          <div class="h-full rounded-full bg-primary" :style="{ width: progress + '%' }" />
        </div>
        <span class="text-caption" data-test-id="home-setup-progress">
          {{ $t('home.setup.progress', { done: doneCount, total: steps.length }) }}
        </span>
      </div>
      <div v-if="guide">
        <Button
          :label="$t('home.setup.openGuide')"
          variant="link"
          size="small"
          class="!p-0"
          data-test-id="home-setup-open-guide"
          @click="$emit('open-guide')"
        />
      </div>
    </div>

    <ol class="m-0 flex flex-1 list-none flex-col p-0">
      <li
        v-for="(step, i) in steps"
        :key="step.key"
        class="flex items-center gap-3 py-2.5"
        :class="{ 'border-t border-surface': i > 0 }"
        :data-test-id="`home-setup-step-${step.key}`"
      >
        <span
          class="grid h-6 w-6 shrink-0 place-items-center rounded-full border"
          :class="
            step.done
              ? 'border-transparent bg-green-100 text-green-700 dark:bg-green-900/50 dark:text-green-300'
              : 'border-surface'
          "
          :aria-label="step.done ? $t('home.setup.done') : $t('home.setup.open')"
          role="img"
        >
          <i v-if="step.done" class="pi pi-check text-xs" />
        </span>
        <div class="min-w-0 flex-1">
          <div class="text-item-title" :class="{ 'text-muted-color line-through': step.done }">
            {{ $t(`home.setup.steps.${step.key}.title`) }}
          </div>
          <div v-if="!step.done" class="text-description">
            {{ $t(`home.setup.steps.${step.key}.why`) }}
          </div>
        </div>
        <Button
          v-if="!step.done"
          :label="$t(`home.setup.steps.${step.key}.action`)"
          size="small"
          :variant="step.key === nextKey ? undefined : 'outlined'"
          @click="$emit('go', step.key)"
        />
      </li>
    </ol>
  </section>
</template>

<script setup>
import { useConfirmDelete } from '@planetcrust/human-vue'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

// The instance's setup steps the person may do, ticked from live state.
const props = defineProps({
  steps: { type: Array, required: true },
  // The person has not been through setup before: greet them.
  firstTime: { type: Boolean, default: false },
  // The setup guide (the welcome wizard) can be opened from here.
  guide: { type: Boolean, default: false },
})

const emit = defineEmits(['go', 'hide', 'open-guide'])

const { t } = useI18n()
const { confirmDelete } = useConfirmDelete()

// Hiding is for good, so it is confirmed first.
function confirmHide() {
  confirmDelete({
    header: t('home.setup.hideConfirm.title'),
    message: t('home.setup.hideConfirm.message'),
    acceptProps: { label: t('home.setup.hideConfirm.accept') },
    onConfirm: () => emit('hide'),
  })
}

const doneCount = computed(() => props.steps.filter(s => s.done).length)
const progress = computed(() =>
  props.steps.length ? Math.round((doneCount.value / props.steps.length) * 100) : 0,
)
const nextKey = computed(() => props.steps.find(s => !s.done)?.key)
</script>
