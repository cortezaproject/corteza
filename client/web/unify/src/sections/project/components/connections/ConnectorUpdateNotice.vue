<template>
  <p
    class="flex items-start gap-2 m-0 rounded-lg bg-amber-50 dark:bg-amber-950/40 px-3 py-2 text-sm text-amber-800 dark:text-amber-200 whitespace-normal break-words"
    data-test-id="cc-update-notice"
  >
    <i class="pi pi-exclamation-triangle mt-0.5" aria-hidden="true" />
    <span>
      {{ $t(`${BASE}.body`, { name }) }}
      <RouterLink
        v-if="entry.canUpdate"
        :to="{
          name: 'system.connections.configure',
          params: { connectionID: entry.connection.connectionID },
        }"
        class="font-semibold text-inherit underline"
        data-test-id="cc-update-link"
        @click.stop
      >
        {{ $t(`${BASE}.link`) }}
      </RouterLink>
      <template v-else>{{ $t(`${BASE}.others`) }}</template>
    </span>
  </p>
</template>

<script setup>
import { computed } from 'vue'
import { connectorName } from '../../config/connections'

// A permitted connector whose library has a newer version: who updates it, and
// for whoever may, the way to its page in Admin › Connections, where the
// update lists what it changes.
const props = defineProps({
  entry: { type: Object, required: true },
})

const BASE = 'project.console.connections.catalogue.update'

const name = computed(() => connectorName(props.entry))
</script>
