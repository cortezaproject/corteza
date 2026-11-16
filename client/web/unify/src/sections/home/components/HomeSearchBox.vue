<template>
  <!-- Ask's place for someone without the Assistant: opens the search -->
  <button
    type="button"
    class="home-search flex w-full cursor-pointer items-center gap-3 text-start text-muted-color"
    :class="hero ? 'home-search-hero p-5 text-lg md:p-6' : 'p-4'"
    data-test-id="home-search"
    @click="$emit('open')"
  >
    <i class="pi pi-search" aria-hidden="true" />
    <span class="min-w-0 flex-1 whitespace-normal break-words">
      {{ $t('home.search.placeholder') }}
    </span>
  </button>
</template>

<script setup>
defineProps({
  // Nothing waits on the person: the box is the page's centre, as Ask is.
  hero: { type: Boolean, default: false },
})
defineEmits(['open'])
</script>

<style scoped>
.home-search {
  background-color: var(--p-content-background);
  border: 1px solid var(--p-content-border-color);
  border-radius: 1rem;
  box-shadow: var(--p-overlay-popover-shadow);
  font: inherit;
}
.home-search:hover {
  border-color: color-mix(in srgb, var(--p-primary-color) 45%, var(--p-content-border-color));
}
.home-search:focus-visible {
  outline: 2px solid var(--p-primary-color);
  outline-offset: 2px;
}
.home-search-hero {
  border-color: color-mix(in srgb, var(--p-primary-color) 45%, var(--p-content-border-color));
  box-shadow: 0 22px 44px -30px color-mix(in srgb, var(--p-primary-color) 60%, transparent);
}
</style>
