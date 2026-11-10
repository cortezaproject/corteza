<template>
  <div class="panel-body" v-bind="rest">
    <div
      class="panel-body__row"
      :class="{
        'panel-body__row--aside': !!$slots.aside,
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
// (1392px, or 1296px once 1549px wide; less the aside's minimum when one sits
// beside it), and an optional `aside` column of
// side cards beside it, at least 320px and filling the rest of the body;
// below 880px the aside stacks under the main column. `asideFirst` puts the
// aside before it; `wideAside` splits the row 3 : 2, the aside at least
// 400px. A class lands on the main column; other attributes on the body.
defineOptions({ inheritAttrs: false })

defineProps({
  asideFirst: { type: Boolean, default: false },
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
    align-self: stretch;
  }
}
@container (min-width: 1549px) {
  .panel-body__column {
    width: min(1296px, 100%);
  }
  .panel-body__row--aside > .panel-body__column {
    width: min(1296px, 100% - 1rem - 320px);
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
  }
}
</style>
