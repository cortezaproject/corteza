<template>
  <div class="panel-body" v-bind="rest">
    <div
      class="panel-body__row"
      :class="{
        'panel-body__row--aside': !!$slots.aside,
        'panel-body__row--fill-aside': !!$slots.aside && fillAside,
        'panel-body__row--wide-aside': !!$slots.aside && wideAside,
      }"
      data-panel-body-row
    >
      <div v-if="$slots.aside && asideFirst" class="panel-body__aside" data-panel-body-aside>
        <slot name="aside" />
      </div>
      <div class="panel-body__column" :class="$attrs.class" data-panel-body-main>
        <slot />
      </div>
      <div v-if="$slots.aside && !asideFirst" class="panel-body__aside" data-panel-body-aside>
        <slot name="aside" />
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, useAttrs } from 'vue'

// A panel's body under its PanelHeader, its cards flush with the header
// card: a left-aligned main column as wide as a list page's container
// (1392px, or 1296px once 1549px wide), and an optional `aside` column of
// side cards, 320px to 480px wide, beside it; with an aside the main column
// is a CEditorSections card column (up to 1296px less the rail's room once
// 1549px wide). Below 880px the aside stacks under the main column. `asideFirst` puts the aside before
// it. `fillAside` lets the aside grow past 480px to the body's edge;
// `wideAside` splits the row 3 : 2, the aside at least 400px. A class
// lands on the main column; other attributes on the body.
defineOptions({ inheritAttrs: false })

defineProps({
  asideFirst: { type: Boolean, default: false },
  fillAside: { type: Boolean, default: false },
  wideAside: { type: Boolean, default: false },
})

const attrs = useAttrs()
const rest = computed(() => {
  const { class: _class, ...others } = attrs
  return others
})
</script>

<style>
.panel-body {
  container-type: inline-size;
}
.panel-body__row {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}
.panel-body__column {
  width: min(1392px, 100%);
}
@container (min-width: 880px) {
  .panel-body__row--aside {
    flex-direction: row;
    align-items: flex-start;
  }
  .panel-body__row--aside > .panel-body__column {
    flex: none;
    width: min(1392px, 100% - 1rem - 320px);
  }
  .panel-body__aside {
    flex: 1 1 0;
    min-width: 320px;
    max-width: 480px;
    align-self: stretch;
  }
  .panel-body__row--fill-aside > .panel-body__aside {
    max-width: none;
  }
}
@container (min-width: 1549px) {
  .panel-body__column {
    width: min(1296px, 100%);
  }
  .panel-body__row--aside > .panel-body__column {
    width: min(1296px, 100% - 525px);
  }
}
@container (min-width: 880px) {
  .panel-body__row--wide-aside > .panel-body__column {
    flex: 3 1 0;
    min-width: 0;
  }
  .panel-body__row--wide-aside > .panel-body__aside {
    flex: 2 1 0;
    min-width: 400px;
    max-width: none;
  }
}
</style>
