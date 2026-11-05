<template>
  <div class="flex flex-col gap-3 lg:gap-4">
    <section :class="CARD" data-test-id="comply-advance">
      <Button
        :label="w(`details.next.${submission.status}`)"
        icon="pi pi-send"
        :disabled="!submission.canAdvance"
        :loading="busy === 'advance'"
        data-test-id="comply-advance-button"
        @click="$emit('advance')"
      />
      <p class="text-description" data-test-id="comply-advance-note">
        {{
          w(`details.notes.${advanceNote(submission.status)}`, {
            due: day(submission.dueAt),
          })
        }}
      </p>
    </section>

    <section :class="CARD" data-test-id="comply-trail">
      <span :class="LABEL">{{ w(`details.trail`) }}</span>
      <ol class="flex flex-col gap-3">
        <li
          v-for="e in trail"
          :key="e.key"
          class="flex items-start gap-2.5"
          :data-test-id="`comply-trail-${e.key}`"
        >
          <span class="mt-1.5 h-2 w-2 shrink-0 rounded-full bg-surface-400" />
          <span class="flex-1 min-w-0 flex flex-col">
            <span class="text-item-title">
              {{ w(`details.events.${e.key}`) }}
            </span>
            <span class="text-caption">
              {{ [formatDate(e.at, locale), userName(e.by)].filter(Boolean).join(' · ') }}
            </span>
          </span>
        </li>
      </ol>
    </section>

    <section :class="CARD" data-test-id="comply-about">
      <span :class="LABEL">{{ w(`details.about`) }}</span>
      <p class="text-description">{{ obligation.blurb }}</p>
    </section>
  </div>
</template>

<script setup>
import { useComplyWords } from '../../composables/useComplyWords'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { advanceNote, trailOf } from '../../config/comply'
import { formatDate, formatDay } from '../../utils/time'

// Where a submission stands: the step that moves it on, what has happened to
// it so far, and what the obligation is.
const props = defineProps({
  submission: { type: Object, required: true },
  obligation: { type: Object, required: true },
  userName: { type: Function, required: true },
  busy: { type: String, default: '' },
})

defineEmits(['advance'])

const { w } = useComplyWords()
const CARD = 'bg-surface border border-surface rounded-xl p-4 flex flex-col gap-3 shadow-sm'
const LABEL = 'text-xs font-bold uppercase tracking-wide text-muted-color'

const { locale } = useI18n()

const day = at => formatDay(at, locale.value)

const trail = computed(() => trailOf(props.submission))
</script>
