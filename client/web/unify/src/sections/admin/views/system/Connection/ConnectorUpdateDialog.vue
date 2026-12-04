<template>
  <ConfirmDialog
    :group="CONNECTOR_UPDATE_GROUP"
    class="max-w-xl mx-4"
    :pt="{ message: { class: 'min-w-0 [overflow-wrap:anywhere]' } }"
  >
    <template #message="{ message }">
      <div class="flex gap-4 min-w-0" data-test-id="connector-update-message">
        <i class="pi pi-refresh text-2xl text-muted-color mt-1" aria-hidden="true" />
        <div class="flex flex-col gap-3 min-w-0">
          <span class="whitespace-normal break-words">{{ message.message }}</span>
          <div v-if="lines(message.changes).length" class="flex flex-col gap-2">
            <span class="font-semibold text-sm">{{ $t(`${BASE}.changesTitle`) }}</span>
            <ul
              class="flex flex-col gap-1.5 m-0 p-0 list-none"
              data-test-id="connector-update-changes"
            >
              <li
                v-for="(line, i) in lines(message.changes)"
                :key="i"
                class="flex gap-2 items-baseline text-sm"
                :data-test-id="`connector-update-change-${line.change}-${line.part}`"
              >
                <span class="w-20 shrink-0">
                  <CPill :tone="TONES[line.change]">
                    {{ $t(`${BASE}.changes.${line.change}`) }}
                  </CPill>
                </span>
                <span class="whitespace-normal break-words min-w-0">{{ line.text }}</span>
              </li>
            </ul>
          </div>
        </div>
      </div>
    </template>
  </ConfirmDialog>
</template>

<script setup>
import { components } from '@planetcrust/human-vue'
import { useI18n } from 'vue-i18n'
import { CONNECTOR_UPDATE_GROUP } from './useConnectorUpdate'

// The Update dialog of a library connector: the confirmation, then what its
// newer definition adds, changes and removes, one line per kind and part, the
// operations and triggers by name.
const { CPill } = components
const { t, te } = useI18n()

const BASE = 'system.connections.update'
const TONES = { added: 'positive', changed: 'attention', removed: 'negative' }
const ORDER = ['added', 'changed', 'removed']

const lines = (changes = []) =>
  [...(changes || [])]
    .filter(c => ORDER.includes(c.change))
    .sort((a, b) => ORDER.indexOf(a.change) - ORDER.indexOf(b.change))
    .map(c => {
      const part = te(`${BASE}.parts.${c.part}`) ? t(`${BASE}.parts.${c.part}`) : c.part
      return {
        change: c.change,
        part: c.part,
        text: c.names?.length ? `${part}: ${c.names.join(', ')}` : part,
      }
    })
</script>
