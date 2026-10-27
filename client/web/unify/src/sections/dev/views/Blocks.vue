<template>
  <Teleport to="#topbar-title" defer>
    <span>Building blocks</span>
  </Teleport>

  <div class="flex h-full min-h-0" data-test-id="dev-blocks">
    <nav
      class="w-64 shrink-0 overflow-y-auto border-r border-surface bg-surface p-3 flex flex-col gap-4"
      aria-label="Blocks"
    >
      <div v-for="group in families" :key="group.family" class="flex flex-col gap-1">
        <span class="px-2 text-xs font-bold uppercase tracking-wider text-muted-color">
          {{ group.family }}
        </span>
        <a
          v-for="entry in group.entries"
          :key="entry.name"
          :href="`#${entry.name}`"
          class="rounded-lg px-2 py-1 text-sm text-color whitespace-normal break-words hover:bg-emphasis"
          :data-test-id="`dev-blocks-nav-${entry.name}`"
        >
          {{ entry.name }}
        </a>
      </div>
    </nav>

    <div class="flex-1 min-w-0 overflow-y-auto">
      <div class="mx-auto flex max-w-5xl flex-col gap-8 p-4 md:p-6">
        <header class="flex flex-wrap items-start justify-between gap-3">
          <p class="min-w-0 flex-1 text-sm text-muted-color whitespace-normal break-words">
            Every lib/vue block with a *.gallery.ts beside it, in the app's own theme. Check here
            before building something by hand.
          </p>
          <SelectButton
            v-model="theme"
            :options="THEMES"
            option-label="label"
            option-value="value"
            :allow-empty="false"
            size="small"
            data-test-id="dev-blocks-theme"
          />
        </header>

        <section
          v-for="entry in entries"
          :id="entry.name"
          :key="entry.name"
          class="flex flex-col gap-3 scroll-mt-4"
          :data-test-id="`dev-blocks-entry-${entry.name}`"
        >
          <div class="flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <h2 class="text-base font-semibold text-color">{{ entry.name }}</h2>
            <span class="text-sm text-muted-color whitespace-normal break-words">
              {{ entry.summary }}
            </span>
          </div>
          <div
            v-for="variant in entry.variants"
            :key="variant.name"
            class="flex flex-col gap-3 rounded-xl border border-surface bg-surface p-4"
          >
            <span class="text-xs font-bold uppercase tracking-wider text-muted-color">
              {{ variant.name }}
            </span>
            <component :is="variant.render" />
          </div>
        </section>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { currentTheme, useTheme } from '@planetcrust/human-vue'
import { loadGallery } from '@planetcrust/human-vue/src/components/gallery'

const THEMES = [
  { label: 'Light', value: 'light' },
  { label: 'Dark', value: 'dark' },
]

const entries = ref([])
const families = computed(() => {
  const groups = new Map()
  for (const entry of entries.value) {
    if (!groups.has(entry.family)) groups.set(entry.family, [])
    groups.get(entry.family).push(entry)
  }
  return [...groups].map(([family, list]) => ({ family, entries: list }))
})

// The theme shown here is a preview: leaving the gallery puts back the one the
// user had, and nothing is saved.
const userTheme = currentTheme.value
const theme = ref(userTheme)
watch(theme, value => useTheme(value))
onBeforeUnmount(() => {
  if (currentTheme.value !== userTheme) useTheme(userTheme)
})

onMounted(async () => {
  entries.value = await loadGallery()
})
</script>
