<template>
  <nav
    class="w-full lg:w-72 shrink-0 bg-surface border border-surface border-b-0 lg:border-b rounded-xl rounded-b-none lg:rounded-b-xl p-2 lg:overflow-auto"
    data-test-id="section-nav"
  >
    <!-- Below lg the menu folds into this row, which names the current section -->
    <button
      v-if="currentSection"
      type="button"
      class="lg:hidden w-full flex items-center gap-3 min-h-12 py-2 px-3 rounded-lg text-left hover:bg-emphasis"
      :aria-expanded="open ? 'true' : 'false'"
      data-test-id="nav-fold-toggle"
      @click="open = !open"
    >
      <span
        class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
        :class="hue(currentSection.hue).solid"
      >
        <i :class="currentSection.icon" />
      </span>
      <span class="flex-1 min-w-0 flex flex-col leading-tight">
        <span class="text-base font-semibold text-color whitespace-normal break-words">
          {{ $t(currentSection.navLabelKey || currentSection.labelKey) }}
        </span>
        <span v-if="currentSubItem" class="text-sm text-muted-color whitespace-normal break-words">
          {{ $t(currentSubItem.labelKey) }}
        </span>
      </span>
      <i
        class="pi pi-chevron-down text-muted-color transition-transform"
        :class="{ 'rotate-180': open }"
      />
    </button>

    <div
      :class="[
        open || !currentSection ? 'max-h-[60vh] overflow-auto' : 'hidden',
        { 'mt-2': open && currentSection },
        'lg:block lg:max-h-none lg:overflow-visible lg:mt-0',
      ]"
      data-test-id="nav-fold-list"
    >
      <!-- Numbered steps, in order -->
      <template v-if="stage.nav !== 'groups'">
        <template v-for="(section, i) in stage.sections" :key="section.key">
          <div
            v-if="headingAt(i)"
            class="px-3 pb-2 flex items-center gap-2 text-xs font-bold tracking-widest uppercase text-muted-color"
            :class="i === 0 ? 'pt-1.5' : 'pt-4'"
            :data-test-id="`nav-group-${headingAt(i).key}`"
          >
            {{ $t(headingAt(i).labelKey) }}
            <span class="font-semibold tracking-normal rounded-full px-2 py-0.5 bg-emphasis">
              {{ headingAt(i).count }}
            </span>
          </div>
          <button
            type="button"
            class="w-full flex items-center gap-3 min-h-12 py-2 px-3 rounded-lg border text-left transition-colors"
            :class="rowClass(section)"
            :data-test-id="`section-${section.key}`"
            :data-state="stepState(i)"
            @click="select(section.key)"
          >
            <span
              class="w-6 h-6 rounded-full grid place-items-center shrink-0 text-xs font-bold tabular-nums"
              :class="numberClass(i)"
            >
              {{ String(i + 1).padStart(2, '0') }}
            </span>
            <span
              class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
              :class="hue(section.hue).solid"
            >
              <i :class="section.icon" />
            </span>
            <span
              class="flex-1 min-w-0 text-base leading-tight text-color"
              :class="isCurrent(section) ? 'font-semibold' : 'font-medium'"
            >
              {{ $t(section.navLabelKey || section.labelKey) }}
            </span>
          </button>
          <div
            v-if="i < stage.sections.length - 1 && !headingAt(i + 1)"
            class="h-2.5 ml-6 border-l-2"
            :class="i < currentIndex ? 'border-teal-600' : 'border-surface'"
          />
          <div
            v-if="isCurrent(section) && section.subs?.length"
            class="mt-0.5 mb-1.5 ml-5 pl-2.5 border-l border-surface flex flex-col gap-0.5"
            :data-test-id="`section-subs-${section.key}`"
          >
            <button
              v-for="(sub, j) in section.subs"
              :key="sub.key"
              type="button"
              class="w-full flex items-center gap-2.5 py-1.5 px-2.5 rounded-md text-left text-sm transition-colors"
              :class="
                isCurrentSub(section, j, sub)
                  ? 'bg-emphasis font-semibold text-color'
                  : 'text-muted-color hover:bg-emphasis'
              "
              :aria-current="isCurrentSub(section, j, sub) ? 'page' : undefined"
              :data-test-id="`section-sub-${sub.key}`"
              @click="selectSub(sub.key)"
            >
              <i :class="sub.icon" class="text-xs" />
              {{ $t(sub.labelKey) }}
            </button>
          </div>
        </template>
      </template>

      <!-- Grouped, with counts -->
      <template v-else>
        <div v-for="group in groups" :key="group.key" class="mb-3">
          <div
            v-if="group.labelKey"
            class="px-3 pt-3 pb-2 text-xs font-bold tracking-widest uppercase text-muted-color"
          >
            {{ $t(group.labelKey) }}
          </div>
          <template v-for="(section, i) in group.sections" :key="section.key">
            <button
              type="button"
              class="w-full flex items-center gap-3 min-h-12 py-2 px-3 rounded-lg border text-left transition-colors"
              :class="rowClass(section)"
              :data-test-id="`section-${section.key}`"
              @click="select(section.key)"
            >
              <span
                class="w-8 h-8 rounded-lg grid place-items-center shrink-0"
                :class="hue(section.hue).solid"
              >
                <i :class="section.icon" />
              </span>
              <span
                class="flex-1 min-w-0 text-base leading-tight text-color"
                :class="isCurrent(section) ? 'font-semibold' : 'font-medium'"
              >
                {{ $t(section.labelKey) }}
              </span>
              <span
                v-if="counts[section.key] != null"
                class="text-xs font-semibold rounded-full px-2 py-0.5 bg-emphasis text-muted-color"
                :data-test-id="`section-count-${section.key}`"
              >
                {{ counts[section.key] }}
              </span>
            </button>
            <div
              v-if="i < group.sections.length - 1"
              class="h-2.5 ml-6 border-l-2 border-surface"
            />
          </template>
        </div>
      </template>
    </div>
  </nav>
</template>

<script setup>
import { hue } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'

// Left section menu for one stage. Two shapes, chosen by `stage.nav`: the
// numbered steps most stages use, where steps above the current one read as
// passed, under count-badged headings when the stage has groups (Build), or
// grouped rows with count badges (Manage, Operations). Each row
// carries its section's solid hue tile. The current step lists its
// sub-items, if it has any, under itself. Below lg the list folds behind a
// row naming the current section and closes again once a row is picked;
// there it joins the pane below it as the pane's header.
const props = defineProps({
  stage: { type: Object, required: true },
  current: { type: String, default: '' },
  // The current section's sub-item; its first when empty.
  currentSub: { type: String, default: '' },
  counts: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['select', 'select-sub'])

const open = ref(false)

const select = key => {
  open.value = false
  emit('select', key)
}

const selectSub = key => {
  open.value = false
  emit('select-sub', key)
}

const isCurrent = section => props.current === section.key

const isCurrentSub = (section, i, sub) =>
  props.currentSub ? props.currentSub === sub.key : i === 0

const currentSection = computed(() => props.stage.sections.find(isCurrent))

const currentSubItem = computed(() => {
  const subs = currentSection.value?.subs
  if (!subs?.length) return null
  return subs.find(s => s.key === props.currentSub) || subs[0]
})

const currentIndex = computed(() => props.stage.sections.findIndex(s => s.key === props.current))

const stepState = i =>
  i === currentIndex.value ? 'active' : i < currentIndex.value ? 'done' : 'ahead'

const rowClass = section =>
  isCurrent(section)
    ? 'bg-teal-50 border-teal-200 dark:bg-teal-950/30 dark:border-teal-800/60'
    : 'border-transparent hover:bg-emphasis'

const numberClass = i => {
  if (i === currentIndex.value) return 'bg-primary text-primary-contrast'
  if (i < currentIndex.value)
    return 'bg-teal-50 text-teal-700 dark:bg-teal-950/40 dark:text-teal-300'
  return 'bg-emphasis text-muted-color'
}

// The heading over step `i` when it opens one of the stage's groups, with
// the count of steps under it.
const headingAt = i => {
  const s = props.stage.sections
  const g = props.stage.groups?.find(g => g.key === s[i]?.group)
  if (!g || (i > 0 && s[i - 1].group === g.key)) return null
  return { ...g, count: s.filter(x => x.group === g.key).length }
}

const groups = computed(() =>
  (props.stage.groups || [])
    .map(g => ({ ...g, sections: props.stage.sections.filter(s => s.group === g.key) }))
    .filter(g => g.sections.length),
)
</script>
