<template>
  <span
    class="flex items-center self-center gap-2 leading-normal"
    data-test-id="desk-project-picker"
  >
    <Button
      size="small"
      :aria-label="$t(`${D}.filters.project`)"
      :title="$t(`${D}.filters.project`)"
      data-test-id="desk-project"
      @click="popover.toggle($event)"
    >
      <i class="pi pi-folder text-xs" />
      <span class="whitespace-nowrap" data-test-id="desk-project-label">
        {{ picked ? picked.name : $t(`${D}.filters.allProjects`) }}
      </span>
      <i class="pi pi-chevron-down text-xs" />
    </Button>
    <Button
      v-if="picked"
      as="router-link"
      :to="{ name: 'project.open', params: { projectId: picked.id } }"
      size="small"
      severity="secondary"
      variant="outlined"
      :aria-label="$t(`${D}.openProject`, { name: picked.name })"
      :title="$t(`${D}.openProject`, { name: picked.name })"
      data-test-id="desk-open-project"
    >
      <i class="pi pi-external-link text-xs" />
    </Button>
  </span>

  <Popover ref="popover">
    <div class="flex flex-col min-w-60">
      <div class="px-2 py-1 text-sm font-semibold text-muted-color">
        {{ $t(`${D}.filters.project`) }}
      </div>
      <button
        v-for="option in options"
        :key="option.root"
        type="button"
        class="flex items-center gap-3 px-2 py-2 rounded-lg text-left hover:bg-emphasis"
        :class="option.root === modelValue ? 'bg-emphasis' : ''"
        :data-test-id="`desk-project-${option.root || 'all'}`"
        @click="pick(option.root)"
      >
        <i
          class="pi pi-check text-xs w-3"
          :class="option.root === modelValue ? 'text-color' : 'invisible'"
        />
        <span class="flex-1 text-sm text-color whitespace-normal break-words">
          {{ option.name }}
        </span>
      </button>
    </div>
  </Popover>
</template>

<script setup>
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

// The Service Desk's project filter, in the top bar beside its title: every
// project the viewer can see, by its chain's root, or all of them. A picked
// project opens in its console from the button beside it.
const props = defineProps({
  modelValue: { type: String, default: '' },
  projects: { type: Array, required: true },
})

const emit = defineEmits(['update:modelValue'])

const D = 'project.console.desk'
const { t } = useI18n()
const popover = ref(null)

const options = computed(() => [
  { root: '', name: t(`${D}.filters.allProjects`) },
  ...props.projects,
])
const picked = computed(() => props.projects.find(p => p.root === props.modelValue) || null)

const pick = root => {
  popover.value.hide()
  if (root !== props.modelValue) emit('update:modelValue', root)
}
</script>
