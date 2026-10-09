<template>
  <span
    class="inline-flex items-center gap-1 rounded-md border border-surface px-1.5 py-0.5 text-xs text-color whitespace-nowrap"
  >
    <i
      :class="kind === 'workflow' ? 'pi pi-sitemap' : 'pi pi-share-alt'"
      class="text-[0.7rem] text-muted-color"
    />
    {{ $t(`project.console.automations.types.${kind}`) }}
  </span>
</template>

<script setup>
// Whether an automation is a TAQ or a workflow, as a chip with its icon.
defineProps({
  kind: { type: String, required: true },
})
</script>
