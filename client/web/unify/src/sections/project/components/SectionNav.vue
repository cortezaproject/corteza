<template>
  <nav
    class="w-full lg:w-72 shrink-0 bg-surface border border-surface border-b-0 lg:border-b rounded-xl rounded-b-none lg:rounded-b-xl p-2 lg:overflow-auto"
    data-test-id="section-nav"
  >
    <!-- What holds for every section of the stage -->
    <div v-if="$slots.lead" class="mb-2">
      <slot name="lead" />
    </div>
    <!-- Below lg the menu folds into this row, which names the current section -->
    <button
      v-if="currentSection"
      type="button"
      class="lg:hidden w-full flex items-center gap-3 min-h-12 py-2 px-3 rounded-lg text-start hover:bg-emphasis"
      :aria-expanded="open ? 'true' : 'false'"
      data-test-id="nav-fold-toggle"
      @click="open = !open"
    >
      <CEntityLabel
        :icon="currentSection.navIcon || currentSection.icon"
        :hue="currentSection.hue"
        size="sm"
        :title="$t(currentSection.navLabelKey || currentSection.labelKey)"
        :subtitle="currentSubItem ? $t(currentSubItem.labelKey) : ''"
        class="flex-1"
      />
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
      <!-- Steps, in order -->
      <template v-if="stage.nav !== 'groups'">
        <template v-for="(section, i) in stage.sections" :key="section.key">
          <div
            v-if="headingAt(i)"
            class="px-3 pb-2 text-xs font-bold tracking-widest uppercase text-muted-color"
            :class="i === 0 ? 'pt-1.5' : 'pt-4'"
            :data-test-id="`nav-group-${headingAt(i).key}`"
          >
            {{ $t(headingAt(i).labelKey) }}
          </div>
          <button
            type="button"
            class="group w-full flex items-center gap-3 min-h-12 py-2 px-3 rounded-lg border text-start transition-colors"
            :class="rowClass(section)"
            :data-test-id="`section-${section.key}`"
            :data-state="stepState(i)"
            @click="select(section.key)"
          >
            <CEntityLabel
              :icon="section.navIcon || section.icon"
              :hue="section.hue"
              :tile="tileOf(isCurrent(section))"
              :lift="!isCurrent(section)"
              size="sm"
              class="flex-1"
              :class="{ [UNBUILT]: section.unbuilt }"
            >
              <template #title>
                <span :class="isCurrent(section) ? 'font-semibold' : 'font-medium'">
                  {{ $t(section.navLabelKey || section.labelKey) }}
                </span>
              </template>
            </CEntityLabel>
            <i
              v-if="section.unbuilt"
              class="pi pi-hourglass text-xs text-muted-color"
              role="img"
              :title="$t('project.console.unbuilt')"
              :aria-label="$t('project.console.unbuilt')"
              :data-test-id="`section-unbuilt-${section.key}`"
            />
            <i
              v-if="marks[section.key]"
              class="text-sm"
              :class="[marks[section.key].icon, marks[section.key].tone]"
              role="img"
              :title="marks[section.key].label"
              :aria-label="marks[section.key].label"
              :data-test-id="`section-mark-${section.key}`"
              :data-state="marks[section.key].state"
            />
          </button>
          <div
            v-if="i < stage.sections.length - 1 && !headingAt(i + 1)"
            class="h-2.5 ms-[27px] border-s-2"
            :class="i < currentIndex ? 'border-teal-600' : 'border-surface'"
          />
          <div
            v-if="isCurrent(section) && section.subs?.length"
            class="mt-0.5 mb-1.5 ms-5 ps-2.5 border-s border-surface flex flex-col gap-0.5"
            :data-test-id="`section-subs-${section.key}`"
          >
            <button
              v-for="(sub, j) in section.subs"
              :key="sub.key"
              type="button"
              class="w-full flex items-center gap-2.5 py-1.5 px-2.5 rounded-md text-start text-sm transition-colors"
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

      <!-- Grouped; sections and queues carry counts, category headings none -->
      <template v-else>
        <div v-for="group in groups" :key="group.key" class="mb-3">
          <div
            v-if="group.labelKey"
            class="px-3 pt-3 pb-2 text-xs font-bold tracking-widest uppercase text-muted-color"
          >
            {{ $t(group.labelKey) }}
          </div>
          <!-- Each category a heading over its queues -->
          <template v-if="group.queues">
            <div v-for="section in group.sections" :key="section.key" class="mb-2">
              <div
                class="px-3 pt-3 pb-2 text-xs font-bold tracking-widest uppercase text-muted-color"
                :data-test-id="`nav-category-${section.key}`"
              >
                <span class="whitespace-normal break-words">{{ $t(section.labelKey) }}</span>
              </div>
              <template v-for="(sub, j) in section.subs" :key="sub.key">
                <button
                  type="button"
                  class="group w-full flex items-center gap-3 min-h-12 py-2 px-3 rounded-lg border text-start transition-colors"
                  :class="queueClass(section, j, sub)"
                  :aria-current="isCurrentQueue(section, j, sub) ? 'page' : undefined"
                  :data-test-id="`queue-${sub.key}`"
                  @click="selectQueue(section.key, sub.key)"
                >
                  <CEntityLabel
                    :icon="sub.icon"
                    :hue="section.hue"
                    :tile="tileOf(isCurrentQueue(section, j, sub))"
                    :lift="!isCurrentQueue(section, j, sub)"
                    size="sm"
                    class="flex-1 min-w-0"
                  >
                    <template #title>
                      <span
                        class="whitespace-normal break-words"
                        :class="isCurrentQueue(section, j, sub) ? 'font-semibold' : 'font-medium'"
                      >
                        {{ $t(sub.labelKey) }}
                      </span>
                    </template>
                  </CEntityLabel>
                  <CCount
                    v-if="queueCount(section, sub) != null"
                    :value="queueCount(section, sub)"
                    :data-test-id="`queue-count-${sub.key}`"
                  />
                </button>
                <div
                  v-if="j < section.subs.length - 1"
                  class="h-2.5 ms-[27px] border-s-2 border-surface"
                />
              </template>
            </div>
          </template>
          <template v-for="(section, i) in group.sections" v-else :key="section.key">
            <button
              type="button"
              class="group w-full flex items-center gap-3 min-h-12 py-2 px-3 rounded-lg border text-start transition-colors"
              :class="rowClass(section)"
              :data-test-id="`section-${section.key}`"
              @click="select(section.key)"
            >
              <CEntityLabel
                :icon="section.navIcon || section.icon"
                :hue="section.hue"
                :tile="tileOf(isCurrent(section))"
                :lift="!isCurrent(section)"
                size="sm"
                class="flex-1"
                :class="{ [UNBUILT]: section.unbuilt }"
              >
                <template #title>
                  <span :class="isCurrent(section) ? 'font-semibold' : 'font-medium'">
                    {{ $t(section.labelKey) }}
                  </span>
                </template>
              </CEntityLabel>
              <i
                v-if="section.unbuilt"
                class="pi pi-hourglass text-xs text-muted-color"
                role="img"
                :title="$t('project.console.unbuilt')"
                :aria-label="$t('project.console.unbuilt')"
                :data-test-id="`section-unbuilt-${section.key}`"
              />
              <i
                v-if="marks[section.key]"
                class="text-sm"
                :class="[marks[section.key].icon, marks[section.key].tone]"
                role="img"
                :title="marks[section.key].label"
                :aria-label="marks[section.key].label"
                :data-test-id="`section-mark-${section.key}`"
                :data-state="marks[section.key].state"
              />
              <CCount
                v-if="counts[section.key] != null"
                :value="counts[section.key]"
                :tone="section.countTone"
                :data-test-id="`section-count-${section.key}`"
              />
            </button>
            <div
              v-if="i < group.sections.length - 1"
              class="h-2.5 ms-[27px] border-s-2 border-surface"
            />
          </template>
        </div>
      </template>
    </div>
  </nav>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { computed, ref } from 'vue'

const { CCount, CEntityLabel } = components

// How a section not built yet reads: its tile and name dimmed.
const UNBUILT = 'opacity-50'

// A row's tile: solid where the viewer is, soft everywhere else, filling
// while its row is hovered.
const tileOf = current => (current ? 'solid' : 'soft')

// Left section menu for one stage. Two shapes, chosen by `stage.nav`: the
// steps most stages use, where the rail above the current one reads as
// passed, under the stage's headings, or grouped rows with count badges
// (Manage, the Service Desk), where a group of queues shows each category as
// a heading over its queues and a group with no heading opens under a rule.
// Each row carries its section's hue as a soft tile, a solid one on the
// current row; a section not built yet is dimmed, with an hourglass at its
// end, and one with a mark (a Sign-off's gate state) ends in that. The current step lists its sub-items, if it has any, under itself. Below lg the list folds behind a
// row naming the current section and closes again once a row is picked;
// there it joins the pane below it as the pane's header.
const props = defineProps({
  stage: { type: Object, required: true },
  current: { type: String, default: '' },
  // The current section's sub-item; its first when empty.
  currentSub: { type: String, default: '' },
  counts: { type: Object, default: () => ({}) },
  // A state mark at the end of a section's row, by section key:
  // { icon, tone, label, state }.
  marks: { type: Object, default: () => ({}) },
})

const emit = defineEmits(['select', 'select-sub', 'select-queue'])

const open = ref(false)

const select = key => {
  open.value = false
  emit('select', key)
}

const selectSub = key => {
  open.value = false
  emit('select-sub', key)
}

const selectQueue = (section, queue) => {
  open.value = false
  emit('select-queue', section, queue)
}

const isCurrent = section => props.current === section.key

const isCurrentQueue = (section, i, sub) => isCurrent(section) && isCurrentSub(section, i, sub)

// A queue's own count; a category's only queue counts the category.
const queueCount = (section, sub) =>
  section.subs.length > 1 ? props.counts[`${section.key}.${sub.key}`] : props.counts[section.key]

const queueClass = (section, i, sub) =>
  isCurrentQueue(section, i, sub)
    ? 'bg-teal-50 border-teal-200 dark:bg-teal-950/30 dark:border-teal-800/60'
    : 'border-transparent hover:bg-emphasis'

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

// The heading over step `i` when it opens one of the stage's groups.
const headingAt = i => {
  const s = props.stage.sections
  const g = props.stage.groups?.find(g => g.key === s[i]?.group)
  if (!g || (i > 0 && s[i - 1].group === g.key)) return null
  return g
}

const groups = computed(() =>
  (props.stage.groups || [])
    .map(g => ({ ...g, sections: props.stage.sections.filter(s => s.group === g.key) }))
    .filter(g => g.sections.length),
)
</script>
