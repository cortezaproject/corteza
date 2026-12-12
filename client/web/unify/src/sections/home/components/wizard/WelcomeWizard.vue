<template>
  <CDialog
    :visible="visible"
    :title="$t('home.wizard.title')"
    size="xl"
    data-test-id="home-wizard"
    @update:visible="v => !v && $emit('close')"
  >
    <div class="grid gap-6 md:h-[min(30rem,62vh)] md:grid-cols-[13rem_minmax(0,1fr)]">
      <ol
        class="m-0 flex list-none flex-col gap-1 p-0 md:overflow-y-auto md:border-e md:border-surface md:pe-4"
        :aria-label="$t('home.wizard.stepsLabel')"
      >
        <li v-for="(page, i) in pages" :key="page.key">
          <button
            type="button"
            class="flex w-full items-start gap-2.5 rounded-lg border-0 bg-transparent px-2 py-1.5 text-start text-sm text-color cursor-pointer hover:bg-emphasis"
            :class="{ 'bg-emphasis font-semibold text-primary': shown(i) }"
            :aria-current="shown(i) ? 'step' : undefined"
            :data-test-id="`home-wizard-nav-${page.key}`"
            @click="go(i)"
          >
            <CStepNumber
              :n="i"
              :state="markerState(page, i)"
              :icon="page.key === 'welcome' ? 'pi pi-home' : ''"
            />
            <span class="whitespace-normal break-words pt-0.5">{{ pageTitle(page.key) }}</span>
          </button>
        </li>
      </ol>

      <section
        v-if="finished"
        class="flex min-h-0 flex-col gap-4 md:overflow-y-auto md:pe-1"
        data-test-id="home-wizard-done"
      >
        <i
          class="pi pi-check-circle text-3xl text-green-700 dark:text-green-400"
          aria-hidden="true"
        />
        <h3 class="m-0 text-lg font-semibold text-color">{{ $t('home.wizard.done.title') }}</h3>
        <p class="m-0 text-body">{{ $t('home.wizard.done.lead') }}</p>
        <StarterButtons :starters="starters" :describe="describe" @start="$emit('start', $event)" />
      </section>

      <section
        v-else
        class="flex min-h-0 flex-col gap-4 md:overflow-y-auto md:pe-1"
        :data-test-id="`home-wizard-step-${current.key}`"
      >
        <h3 class="m-0 text-lg font-semibold text-color">{{ pageTitle(current.key) }}</h3>

        <div v-if="current.key === 'welcome'" class="flex flex-col gap-3">
          <p class="m-0 text-body">{{ $t('home.wizard.welcome.lead') }}</p>
          <ul class="m-0 flex list-disc flex-col gap-1 ps-5">
            <li v-for="s in steps" :key="s.key" class="text-body">
              {{ $t(`home.setup.steps.${s.key}.title`) }}
            </li>
          </ul>
          <p class="m-0 text-description">{{ $t('home.wizard.welcome.later') }}</p>
        </div>

        <AiProviderStep
          v-else-if="current.key === 'aiProvider'"
          ref="stepRef"
          :done="current.done"
        />
        <EmailStep v-else-if="current.key === 'email'" ref="stepRef" :done="current.done" />
        <SignupStep
          v-else-if="current.key === 'signup'"
          ref="stepRef"
          :done="current.done"
          :open="instance.signupOpen"
        />
        <TeamStep
          v-else-if="current.key === 'team'"
          ref="stepRef"
          :done="current.done"
          :email-ready="!!instance.smtp"
          :password-sign-in="instance.passwordSignIn !== false"
        />
        <ProjectStep v-else-if="current.key === 'project'" ref="stepRef" :done="current.done" />
      </section>
    </div>

    <template #footer>
      <div v-if="finished" class="flex w-full justify-end">
        <Button
          :label="$t('home.wizard.close')"
          size="small"
          data-test-id="home-wizard-close"
          @click="$emit('close')"
        />
      </div>
      <div v-else class="flex w-full flex-wrap items-center gap-2">
        <Button
          v-if="index < pages.length - 1"
          :label="$t('home.wizard.finishLater')"
          severity="secondary"
          variant="text"
          size="small"
          data-test-id="home-wizard-later"
          @click="$emit('close')"
        />
        <span class="flex-1" />
        <span
          v-if="index > 0"
          class="shrink-0 text-xs text-muted-color"
          data-test-id="home-wizard-step-count"
        >
          {{ $t('home.wizard.stepOf', { step: index, total: steps.length }) }}
        </span>
        <Button
          v-if="index > 0"
          :label="$t('home.wizard.back')"
          severity="secondary"
          size="small"
          outlined
          @click="index--"
        />
        <template v-if="action">
          <Button
            :label="$t('home.wizard.skip')"
            severity="secondary"
            size="small"
            :disabled="action.busy"
            data-test-id="home-wizard-skip"
            @click="advance"
          />
          <Button
            :label="last ? action.lastLabel : action.label"
            size="small"
            :loading="action.busy"
            :disabled="!action.ready"
            data-test-id="home-wizard-action"
            @click="runAction"
          />
        </template>
        <Button
          v-else-if="!last"
          :label="current.key === 'welcome' ? $t('home.wizard.start') : $t('home.wizard.next')"
          size="small"
          data-test-id="home-wizard-next"
          @click="index++"
        />
        <Button
          v-else
          :label="$t('home.wizard.finish')"
          size="small"
          data-test-id="home-wizard-finish"
          @click="finish"
        />
      </div>
    </template>
  </CDialog>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import AiProviderStep from './AiProviderStep.vue'
import EmailStep from './EmailStep.vue'
import ProjectStep from './ProjectStep.vue'
import SignupStep from './SignupStep.vue'
import TeamStep from './TeamStep.vue'
import StarterButtons from '../StarterButtons.vue'

const { CDialog, CStepNumber } = components

// The first-run walk through the setup steps the person may do (band.js), each
// with its form in place; any step can be skipped, and whatever is left stays
// on the home page as the checklist. A step's own action (Connect, Save,
// Create) is the footer's one primary button, moving on once it succeeds; a
// step with nothing left to do offers Next. With every step done it ends on a
// page of places to go (the welcome's starters).
const props = defineProps({
  visible: { type: Boolean, default: false },
  steps: { type: Array, required: true },
  instance: { type: Object, required: true },
  // the step to open on instead of the welcome page
  startStep: { type: String, default: '' },
  starters: { type: Array, default: () => [] },
  // (app) => the line describing an application
  describe: { type: Function, default: () => '' },
  // () => Promise: reads the instance facts again
  reload: { type: Function, default: async () => {} },
})

const emit = defineEmits(['close', 'start'])

const { t } = useI18n()
const pages = computed(() => [{ key: 'welcome', done: false }, ...props.steps])
const index = ref(
  Math.max(
    0,
    pages.value.findIndex(p => p.key === props.startStep),
  ),
)
const current = computed(() => pages.value[Math.min(index.value, pages.value.length - 1)])

// The last page: shown once the last open step is saved, or on Finish with
// nothing left open; any step in the rail leads back from it.
const allDone = computed(() => props.steps.length > 0 && props.steps.every(s => s.done))
const finished = ref(false)
watch(allDone, (now, was) => now && !was && (finished.value = true))

const shown = i => !finished.value && i === index.value
const last = computed(() => index.value >= pages.value.length - 1)

// The shown step's action, while it has one to offer.
const stepRef = ref(null)
const action = computed(() => {
  const a = !finished.value && stepRef.value?.action
  return a?.offered ? a : null
})

function advance() {
  if (last.value) finish()
  else index.value++
}

// A run changes the instance: its facts are read again before moving on, so the
// step's tick and the checklist behind the dialog follow.
async function runAction() {
  const ok = await action.value.run()
  await props.reload()
  if (ok) advance()
}
function go(i) {
  finished.value = false
  index.value = i
}
function finish() {
  if (allDone.value) finished.value = true
  else emit('close')
}

const pageTitle = key =>
  key === 'welcome' ? t('home.wizard.welcome.title') : t(`home.setup.steps.${key}.title`)

// A page's step state: done, the one shown, or still to do.
const markerState = (page, i) => {
  if (page.done) return 'done'
  if (i === index.value) return 'current'
  return 'todo'
}
</script>
