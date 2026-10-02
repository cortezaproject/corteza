<template>
  <div class="flex flex-col gap-2.5">
    <div
      class="flex items-center gap-3 px-4 py-3 rounded-xl border border-surface bg-surface"
      :data-test-id="`pg-row-${page.pageID}`"
    >
      <button
        v-if="node.children.length"
        v-tooltip.bottom="$t(`${BASE}.${open ? 'collapse' : 'expand'}`)"
        type="button"
        class="w-6 h-6 grid place-items-center shrink-0 rounded-md text-muted-color hover:bg-emphasis"
        :aria-expanded="open"
        :aria-label="$t(`${BASE}.${open ? 'collapse' : 'expand'}`)"
        data-test-id="pg-row-chevron"
        @click="open = !open"
      >
        <i class="pi text-xs" :class="open ? 'pi-chevron-down' : 'pi-chevron-right'" />
      </button>
      <span v-else-if="!depth" class="w-6 shrink-0" />

      <span class="flex-1 min-w-0 flex items-center gap-2.5">
        <button
          v-tooltip.bottom="$t(`${BASE}.openBuilder`)"
          type="button"
          class="min-w-0 inline-flex items-center gap-2 text-left text-base font-bold text-color hover:underline"
          data-test-id="pg-row-title"
          @click="$emit('open', page)"
        >
          <span class="truncate" data-test-id="pg-row-name">{{ page.title }}</span>
          <i class="pi pi-external-link text-xs text-muted-color" />
        </button>
        <CPill
          v-if="moduleName"
          variant="outline"
          tone="indigo"
          icon="pi pi-database"
          class="shrink-0"
          data-test-id="pg-row-module"
        >
          {{ $t(`${BASE}.recordPage`, { module: moduleName }) }}
        </CPill>
      </span>

      <button
        v-if="editable"
        v-tooltip.bottom="$t(`${BASE}.${page.visible ? 'hide' : 'show'}`)"
        type="button"
        class="shrink-0 rounded-full disabled:opacity-60"
        :disabled="busy.includes(String(page.pageID))"
        :aria-pressed="!!page.visible"
        data-test-id="pg-row-visibility"
        @click="$emit('toggle-visible', page)"
      >
        <CPill :tone="page.visible ? 'green' : 'neutral'" data-test-id="pg-row-state">
          {{ stateLabel }}
        </CPill>
      </button>
      <CPill v-else :tone="page.visible ? 'green' : 'neutral'" data-test-id="pg-row-state">
        {{ stateLabel }}
      </CPill>
    </div>

    <div
      v-if="open && node.children.length"
      class="flex flex-col gap-2.5 pl-8"
      :data-test-id="`pg-children-${page.pageID}`"
    >
      <PageTreeRow
        v-for="child in node.children"
        :key="child.page.pageID"
        :node="child"
        :depth="depth + 1"
        :modules="modules"
        :editable="editable"
        :busy="busy"
        @toggle-visible="$emit('toggle-visible', $event)"
        @open="$emit('open', $event)"
      />
    </div>
  </div>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { isRecordPage } from '../../config/pages'

// One page of the Page tree and, while open, the pages under it: its title
// (opens Human's page builder in a new tab), the module of a record page and
// whether it is in the menu — a button that flips it on the draft.
const props = defineProps({
  // { page, children: [node] }
  node: { type: Object, required: true },
  depth: { type: Number, default: 0 },
  // moduleID → name
  modules: { type: Object, default: () => ({}) },
  editable: { type: Boolean, default: false },
  // IDs of pages being saved
  busy: { type: Array, default: () => [] },
})

defineEmits(['toggle-visible', 'open'])

defineOptions({ name: 'PageTreeRow' })

const BASE = 'project.console.pages.tree'

const { CPill } = components
const { t } = useI18n()

const open = ref(true)

const page = computed(() => props.node.page)

const moduleName = computed(() =>
  isRecordPage(page.value)
    ? props.modules[String(page.value.moduleID)] || String(page.value.moduleID)
    : '',
)

const stateLabel = computed(() => t(`${BASE}.${page.value.visible ? 'visible' : 'hidden'}`))
</script>
