<template>
  <div class="panel-body p-5">
    <div class="panel-body__column" v-bind="$attrs">
      <slot />
    </div>
  </div>
</template>

<script setup>
// A panel's body under its PanelHeader: the page padding and a left-aligned
// column as wide as a CEditorSections card column at the same width (1392px,
// or up to 1296px less the rail's room once 1549px wide). Classes and
// attributes land on the column, so it takes the body's own layout.
defineOptions({ inheritAttrs: false })
</script>

<style>
.panel-body {
  container-type: inline-size;
}
.panel-body__column {
  width: min(1392px, 100%);
}
@container (min-width: 1549px) {
  .panel-body__column {
    width: min(1296px, 100% - 525px);
  }
}
</style>
