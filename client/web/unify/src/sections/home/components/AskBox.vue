<template>
  <form
    ref="formEl"
    class="home-composer flex flex-col gap-3"
    :class="hero ? 'home-composer-hero p-5 md:p-6' : 'p-4'"
    :style="slide ? { transform: `translateY(${slide}px)` } : undefined"
    data-test-id="home-ask"
    @submit.prevent="$emit('ask', question)"
  >
    <div class="flex items-start gap-2">
      <Textarea
        id="home-ask-input"
        v-model="question"
        auto-resize
        :rows="hero ? 4 : 2"
        :placeholder="$t('home.ask.placeholder')"
        :aria-label="$t('home.ask.placeholder')"
        class="min-w-0 flex-1 resize-none !border-0 !bg-transparent !p-0 !shadow-none"
        :class="{ 'text-lg': hero }"
        @keydown.enter.exact.prevent="$emit('ask', question)"
      />
      <Button
        type="submit"
        icon="pi pi-send"
        size="small"
        :label="hero ? $t('home.ask.submit') : undefined"
        :aria-label="$t('home.ask.submit')"
        :disabled="!question.trim()"
      />
    </div>
    <div class="flex min-w-0 flex-wrap items-center gap-2" data-test-id="home-ask-suggestions">
      <template v-if="agents.length > 1">
        <Button
          severity="secondary"
          variant="outlined"
          size="small"
          rounded
          class="min-w-0 !whitespace-normal !text-start"
          :aria-label="$t('home.ask.agent', { agent: agentLabel })"
          aria-haspopup="true"
          aria-controls="home-ask-agents"
          data-test-id="home-ask-agent"
          @click="agentMenu.toggle($event)"
        >
          <i
            class="pi pi-sparkles text-xs text-violet-600 dark:text-violet-400"
            aria-hidden="true"
          />
          <span>{{ agentLabel }}</span>
          <i class="pi pi-chevron-down text-[0.625rem]" aria-hidden="true" />
        </Button>
        <Menu
          id="home-ask-agents"
          ref="agentMenu"
          :model="agentItems"
          popup
          data-test-id="home-ask-agent-menu"
        >
          <template #start>
            <span
              class="block px-3 pt-2 text-xs font-semibold uppercase tracking-wide text-muted-color"
            >
              {{ $t('home.ask.agentMenu') }}
            </span>
          </template>
          <template #item="{ item, props: p }">
            <a v-bind="p.action" class="flex items-center gap-3">
              <span class="flex-1 whitespace-normal break-words">{{ item.label }}</span>
              <i v-if="item.current" class="pi pi-check text-xs text-primary" aria-hidden="true" />
            </a>
          </template>
        </Menu>
      </template>
      <Button
        v-for="s in suggestions"
        :key="s.key"
        severity="secondary"
        variant="outlined"
        size="small"
        rounded
        class="min-w-0 !whitespace-normal !text-start"
        data-test-id="home-ask-suggestion"
        @click="$emit('ask', s.text)"
      >
        <i :class="[s.icon, s.iconColor]" class="text-xs" aria-hidden="true" />
        <span>{{ s.text }}</span>
      </Button>
      <template v-if="moreItems.length">
        <Button
          icon="pi pi-ellipsis-h"
          severity="secondary"
          variant="outlined"
          size="small"
          rounded
          :aria-label="$t('home.ask.more')"
          aria-haspopup="true"
          aria-controls="home-ask-more"
          data-test-id="home-ask-more"
          @click="moreMenu.toggle($event)"
        />
        <Menu id="home-ask-more" ref="moreMenu" :model="moreItems" popup class="w-96 max-w-[90vw]">
          <template #submenulabel="{ item }">
            <span class="text-xs font-semibold uppercase tracking-wide text-muted-color">
              {{ item.label }}
            </span>
          </template>
          <template #item="{ item, props: p }">
            <a v-bind="p.action" class="flex items-start gap-2.5">
              <i
                :class="[item.icon, item.iconColor]"
                class="mt-1 w-4 shrink-0 text-center text-xs"
                aria-hidden="true"
              />
              <span class="text-body">{{ item.label }}</span>
            </a>
          </template>
        </Menu>
      </template>
    </div>
  </form>
</template>

<script setup>
import { computed, ref } from 'vue'

// Home's question box: beside the work, or the page's centre when nothing
// waits (hero). Suggestions come ready to show ({key, text, icon,
// iconColor}); the menu holds every preset. With more than one agent to ask
// ({id, label}, the one Home starts with first), a chip picks which.
const props = defineProps({
  suggestions: { type: Array, default: () => [] },
  moreItems: { type: Array, default: () => [] },
  agents: { type: Array, default: () => [] },
  hero: { type: Boolean, default: false },
  slide: { type: Number, default: 0 },
})

defineEmits(['ask'])

const question = defineModel({ type: String, default: '' })
const agent = defineModel('agent', { type: String, default: '' })
const moreMenu = ref()
const agentMenu = ref()

const agentLabel = computed(() => props.agents.find(a => a.id === agent.value)?.label || '')
const agentItems = computed(() =>
  props.agents.map(a => ({
    label: a.label,
    current: a.id === agent.value,
    command: () => (agent.value = a.id),
  })),
)
const formEl = ref()

defineExpose({ el: formEl })
</script>

<style scoped>
.home-composer {
  background-color: var(--p-content-background);
  border: 1px solid var(--p-content-border-color);
  border-radius: 1rem;
  box-shadow: var(--p-overlay-popover-shadow);
  transition: transform 300ms ease-in-out;
}
.home-composer-hero {
  border-color: color-mix(in srgb, var(--p-primary-color) 45%, var(--p-content-border-color));
  box-shadow: 0 22px 44px -30px color-mix(in srgb, var(--p-primary-color) 60%, transparent);
}
</style>
