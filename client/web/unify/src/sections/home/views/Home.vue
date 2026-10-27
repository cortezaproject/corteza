<template>
  <div class="flex h-full p-3 gap-0 overflow-hidden">
    <!-- ── Apps column (left) ──────────────────────────────── -->
    <div class="column-panel flex flex-col shrink-0" :style="{ width: menuWidth + 'px' }">
      <div class="flex items-center gap-2 px-3 py-2 border-b border-surface shrink-0">
        <i class="pi pi-th-large text-primary text-sm" />
        <span class="font-semibold text-base text-color">{{ $t('home.column.apps') }}</span>
      </div>

      <div class="px-3 pt-3 pb-2 shrink-0">
        <CInputSearch v-model="appsQuery" size="small" class="w-full" />
      </div>

      <CNotice v-if="deniedSection" tone="attention" class="mx-3 mb-2 shrink-0">
        {{ $t('home.apps.denied', { app: deniedSection }) }}
      </CNotice>

      <CNotice v-if="homeUnavailable !== undefined" tone="attention" class="mx-3 mb-2 shrink-0">
        {{
          homeUnavailable
            ? $t('home.apps.homeUnavailable', { app: homeUnavailable })
            : $t('home.apps.homeUnavailableUnnamed')
        }}
      </CNotice>

      <div class="flex-1 overflow-y-auto px-3 pb-3">
        <CAppList
          variant="list"
          :query="appsQuery"
          :no-apps-text="$t('home.apps.empty')"
          :no-results-text="$t('home.apps.noResults')"
          :labels="{
            tileMenu: $t('navigation.appList.tileMenu'),
            setHome: $t('navigation.appList.setHome'),
            clearHome: $t('navigation.appList.clearHome'),
            homeSet: $t('navigation.appList.homeSet', { app: '{app}' }),
            homeSetTitle: $t('navigation.appList.homeSetTitle'),
            homeClearedTitle: $t('navigation.appList.homeClearedTitle'),
            homeErrorTitle: $t('navigation.appList.homeErrorTitle'),
            homeCleared: $t('navigation.appList.homeCleared', { app: '{app}' }),
            homeOwn: $t('navigation.appList.homeOwn'),
            homeGlobal: $t('navigation.appList.homeGlobal'),
          }"
        />
      </div>
    </div>

    <!-- ── Resize handle: menu / agent ──────────────────────── -->
    <div class="resize-handle group" @mousedown="startMenuResize">
      <div class="resize-handle-bar group-hover:opacity-100" />
    </div>

    <!-- ── Agent column (middle) ────────────────────────────── -->
    <!-- Same wiring as CAgentSidebar: translation namespace + route context
         provider so the inline agent block behaves identically to the
         right-side sidebar in other webapps. -->
    <div class="column-panel flex flex-col flex-1 min-w-0">
      <CAgentChat :translations="agentTranslations" :context-provider="agentContextProvider" />
    </div>

    <!-- ── Resize handle: agent / notifications ──────────────── -->
    <div class="resize-handle group" @mousedown="startNotificationsResize">
      <div class="resize-handle-bar group-hover:opacity-100" />
    </div>

    <!-- ── Notifications column (right) ─────────────────────── -->
    <div class="column-panel flex flex-col shrink-0" :style="{ width: notificationsWidth + 'px' }">
      <CNotificationsPanel />
    </div>
  </div>
</template>

<script setup>
import {
  components,
  makeAgentChatTranslations,
  useAgentRouteContextProvider,
  useNotificationsStore,
} from '@planetcrust/human-vue'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import { useColumnResize } from '../composables/useColumnResize'

const { CInputSearch, CAppList, CAgentChat, CNotice, CNotificationsPanel } = components

const appsQuery = ref('')

// The section the router refused before sending the user here. Without it a
// denied deep link looks like the app simply ignored the address.
const route = useRoute()
const deniedSection = computed(() => String(route.query.denied || '').replace(/^\//, ''))

// The home application the entry redirect could not open, by name ('' when it
// has none the user can see); undefined when there was no such redirect.
const homeUnavailable = computed(() =>
  route.query.homeUnavailable === undefined ? undefined : String(route.query.homeUnavailable),
)

// ── Notifications column ─────────────────────────────────────
useNotificationsStore()

// ── Agent column ─────────────────────────────────────────────
// Mirrors the CAgentSidebar wiring used by every other webapp's App.vue —
// the `agent.sidebar.*` namespace already exists in the home locale, so the
// inline block picks up the same labels.
const { t } = useI18n()
const agentTranslations = computed(() => makeAgentChatTranslations(t, 'agent.sidebar.'))
const agentContextProvider = useAgentRouteContextProvider()

// ── Column resize ────────────────────────────────────────────
const { menuWidth, notificationsWidth, startMenuResize, startNotificationsResize } =
  useColumnResize()
</script>

<style scoped>
/* Matches .right-sidebar visual style from useTheme.ts */
.column-panel {
  background-color: var(--p-content-background);
  border: 1px solid var(--p-content-border-color);
  border-radius: var(--p-border-radius-xl);
  box-shadow: var(--p-overlay-popover-shadow);
  overflow: hidden;
}

/* Slim drag handle between columns */
.resize-handle {
  width: 12px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: ew-resize;
}

.resize-handle-bar {
  width: 2px;
  height: 2rem;
  border-radius: 9999px;
  background-color: var(--p-content-border-color);
  opacity: 0.4;
  transition: opacity 150ms;
}
</style>
