<template>
  <div
    ref="barEl"
    data-testid="app-topbar"
    class="header-navigation flex flex-wrap items-center p-2 !pe-3"
  >
    <!-- Sidebar toggle + small logo -->
    <div v-if="!hideLogo && !sidebarExpanded" class="flex items-center">
      <!-- No sidebar on this route: the wordmark logo the sidebar would carry,
           ruled off from the page title when there is one -->
      <template v-if="sidebarDisabled">
        <img
          :src="logo"
          data-testid="topbar-logo"
          alt=""
          class="h-10 w-auto max-w-48 py-1 px-2 object-contain"
        />
        <span
          v-if="hasTitle"
          data-testid="topbar-logo-separator"
          aria-hidden="true"
          class="w-px h-6 mx-1 bg-[var(--p-content-border-color)]"
        />
      </template>

      <!-- Normal mode: hamburger toggle only when collapsed -->
      <template v-else>
        <Button
          data-test-id="button-sidebar-toggle"
          severity="secondary"
          icon="pi pi-bars"
          variant="text"
          rounded
          @click="sidebarExpanded = true"
        />
      </template>
    </div>

    <!-- basis-0: the title gives up width before the row wraps, its text
         wrapping onto more lines down to the 12rem floor; the tools + right
         cluster drop below it (root flex-wrap) only past that floor. -->
    <div class="topbar-title-area flex grow shrink basis-0 max-w-full items-center gap-2 ms-2 me-2">
      <div
        id="topbar-title"
        ref="titleEl"
        class="topbar-title flex items-center gap-3 min-w-48 whitespace-normal break-words text-lg font-semibold leading-tight text-color mb-0"
      />

      <div v-if="visiblePageButtons.length" class="flex items-center gap-2">
        <a
          v-for="(btn, i) in visiblePageButtons"
          :key="i"
          :href="btn.url"
          :target="btn.newTab ? '_blank' : '_self'"
          rel="noopener noreferrer"
          class="no-underline shrink-0"
          @click="!btn.newTab && onAnchorClick($event, btn.url)"
        >
          <Button
            v-tooltip.bottom="btn.description || undefined"
            :label="btn.label"
            severity="secondary"
            outlined
            size="small"
          />
        </a>
      </div>
    </div>

    <!-- One wrapper so tools + right icons wrap below the title as a single
         right-aligned unit when the row runs out of room. -->
    <div class="ms-auto flex items-center gap-2">
      <div
        id="topbar-tools"
        ref="toolsEl"
        class="topbar-tools tools-wrapper flex items-center gap-2"
      >
        <slot name="tools" />
      </div>

      <div class="topbar-right flex items-center gap-1">
        <a
          v-if="!settings?.hideHomeButton"
          :href="homeURL"
          class="no-underline"
          @click="onAnchorClick($event, homeURL)"
        >
          <Button
            v-tooltip.bottom="labels.home || 'Home'"
            icon="pi pi-home"
            severity="secondary"
            variant="text"
            rounded
          />
        </a>

        <Button
          v-if="!hideAppSelector && !settings?.hideAppSelector"
          v-tooltip.bottom="labels.appMenu"
          data-test-id="app-selector"
          :icon="RESOURCE_KINDS['system:application'].icon"
          severity="secondary"
          variant="text"
          rounded
          :class="rightSidebar.isOpen('app-list') && openTint('system:application')"
          @click="onAppMenuClick"
        />

        <slot name="right-tools" />

        <CAgentSidebarButton v-if="!settings?.hideAgentSidebar" />
        <CNotificationButton v-if="!settings?.hideNotifications" />

        <div v-if="!settings?.hideProfile" class="flex">
          <Button
            ref="profileMenuRef"
            data-test-id="dropdown-profile"
            rounded
            variant="outlined"
            severity="secondary"
            size="large"
            class="text-color !p-0 !w-10 !h-10"
            @click="toggleProfileMenu"
          >
            <template #default>
              <CAvatar
                :name="userDisplayName(me)"
                :src="avatar"
                :color="avatarColors.color"
                :bg-color="avatarColors.bgColor"
                tooltip=""
                size="lg"
                :lift="false"
                class="!w-full !h-full !border-0"
              />
            </template>
          </Button>

          <TieredMenu ref="profileMenu" :model="profileMenuItems" popup>
            <template #item="{ item, props: itemProps, hasSubmenu }">
              <a v-bind="itemProps.action" :href="item.url" :target="item.target || undefined">
                <span v-if="item.icon" v-bind="itemProps.icon" />
                <span v-bind="itemProps.label">{{ item.label }}</span>
                <CCount
                  v-if="item.badge"
                  :value="item.badge"
                  tone="attention"
                  class="ms-auto"
                  data-profile-item-badge
                />
                <span v-if="hasSubmenu" v-bind="itemProps.submenuicon" class="pi pi-angle-right" />
              </a>
            </template>
          </TieredMenu>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { computed, inject, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useInternalLink } from '../../composables/useInternalLink'
import { useBrandLogo } from '../../composables/useBrandLogo'
import { userAvatarColors, userAvatarSrc, userDisplayName } from '../../utils/avatars'
import { saveOwnSettings } from '../../utils/ownSettings'
import CAvatar from '../avatar/CAvatar.vue'
import { useUserStore } from '../../stores/useUserStore'
import CNotificationButton from '../notifications/CNotificationButton.vue'
import CCount from '../chip/CCount.vue'
import CAgentSidebarButton from '../agent/CAgentSidebarButton.vue'
import { useRightSidebarStore } from '../../stores/useRightSidebarStore'
import { RESOURCE_KINDS, openTint } from '../../utils/resourceKinds'
import { followTheme, resolveTheme } from '../../composables/useThemeSetting'
import { applyPageDirection, pageDirection } from '../../plugins/page-direction'
import { setTopbarToolsShown } from './topbarTools'

const { onAnchorClick } = useInternalLink()

const sidebarExpanded = defineModel('sidebarExpanded', {
  type: Boolean,
  default: false,
})

const props = defineProps({
  settings: {
    type: Object,
    default: () => ({}),
  },
  hideLogo: {
    type: Boolean,
    default: false,
  },
  sidebarDisabled: {
    type: Boolean,
    default: false,
  },
  hideAppSelector: {
    type: Boolean,
    default: false,
  },
  appSelectorURL: {
    type: String,
    default: '/',
  },
  // Where the home button leads; the shell's root when unset.
  homeUrl: {
    type: String,
    default: '',
  },
  labels: {
    type: Object,
    required: true,
  },
  // Profile-menu items after the built-in ones; one may carry `badge`, a count
  // shown as a pill after its label.
  customProfileItems: {
    type: Array,
    default: () => [],
  },
})

const emit = defineEmits(['app-menu-click'])

const rightSidebar = useRightSidebarStore()

const onAppMenuClick = () => {
  emit('app-menu-click')
}

const $Auth = inject('$Auth')
const $SystemAPI = inject('$SystemAPI')
const $Settings = inject('$Settings')

const settings = computed(() => {
  return {
    ...$Settings.get('ui.topbar', {}),
    ...props.settings,
  }
})

// Page buttons: filter by URL substring match, kept reactive for SPA navigation
const currentHref = ref(window.location.href)

const updateHref = () => {
  currentHref.value = window.location.href
}

// Listen for browser back/forward
onMounted(() => {
  window.addEventListener('popstate', updateHref)

  // Patch pushState/replaceState to detect SPA route changes
  const origPush = history.pushState.bind(history)
  const origReplace = history.replaceState.bind(history)
  history.pushState = (...args) => {
    origPush(...args)
    updateHref()
  }
  history.replaceState = (...args) => {
    origReplace(...args)
    updateHref()
  }

  // Store originals so we can restore later
  window.__pageButtonsOrigPush = origPush
  window.__pageButtonsOrigReplace = origReplace
})

onBeforeUnmount(() => {
  window.removeEventListener('popstate', updateHref)
  // Restore original history methods
  if (window.__pageButtonsOrigPush) history.pushState = window.__pageButtonsOrigPush
  if (window.__pageButtonsOrigReplace) history.replaceState = window.__pageButtonsOrigReplace
})

// Whether a screen has teleported a title into the bar. Teleport leaves empty
// text anchors behind, so only an element or non-blank text counts.
const titleEl = ref(null)
const hasTitle = ref(false)
let titleObserver = null

const readTitle = () => {
  hasTitle.value = Array.from(titleEl.value?.childNodes || []).some(
    n => n.nodeType === Node.ELEMENT_NODE || !!n.textContent?.trim(),
  )
}

onMounted(() => {
  if (!titleEl.value) return
  readTitle()
  titleObserver = new MutationObserver(readTitle)
  titleObserver.observe(titleEl.value, { childList: true, characterData: true, subtree: true })
})

onBeforeUnmount(() => titleObserver?.disconnect())

// Whether the tools area is drawn, read again whenever the bar's width, which
// its container query measures, changes.
const barEl = ref(null)
const toolsEl = ref(null)
let toolsObserver = null

const readTools = () => {
  const el = toolsEl.value
  setTopbarToolsShown(!!el && getComputedStyle(el).display !== 'none')
}

onMounted(() => {
  readTools()
  if (typeof ResizeObserver === 'undefined' || !barEl.value) return
  toolsObserver = new ResizeObserver(readTools)
  toolsObserver.observe(barEl.value)
})

onBeforeUnmount(() => {
  toolsObserver?.disconnect()
  setTopbarToolsShown(false)
})

const homeURL = computed(() => props.homeUrl || window.location.origin)

const visiblePageButtons = computed(() => {
  const buttons = settings.value?.pageButtons || []
  const href = currentHref.value
  let pathname = ''
  try {
    pathname = new URL(href).pathname
  } catch {
    /* ignore */
  }
  const isRoot = pathname === '' || pathname === '/'
  return buttons.filter(btn => {
    if (!btn.label || !btn.url) return false
    if (!btn.urlMatch) return isRoot
    return href.includes(btn.urlMatch)
  })
})

const logo = useBrandLogo('main')

const profileMenuRef = ref()
const profileMenu = ref()

// Make theme reactive by using a ref
const currentTheme = ref($Auth.user?.meta?.theme || '')

// Watch for changes in the auth user's theme
watch(
  () => $Auth.user?.meta?.theme,
  newTheme => {
    currentTheme.value = newTheme || ''
  },
  { immediate: true },
)

const profileLinks = computed(() => {
  const { profileLinks = [] } = settings.value || {}
  return (profileLinks || []).filter(({ handle, url }) => handle && url)
})

const buildVersion = computed(() => {
  // eslint-disable-next-line no-undef
  return VERSION
})

// The user's display settings, each empty while it is the system's
const currentDirection = ref($Auth.user?.meta?.textDirection || '')
const currentLanguage = ref($Auth.user?.meta?.languageSetting || '')

const languages = ref([])
onMounted(() => {
  $SystemAPI
    ?.localeList?.()
    .then(({ set = [] } = {}) => {
      languages.value = set
    })
    .catch(() => {})
})

const themeLabel = theme => (theme === 'dark' ? props.labels.darkTheme : props.labels.lightTheme)
const directionLabel = dir => (dir === 'rtl' ? props.labels.rightToLeft : props.labels.leftToRight)
const languageLabel = tag => {
  const l = languages.value.find(l => l.tag === tag)
  if (!l) return tag
  return l.localizedName === l.name ? l.name : `${l.localizedName} (${l.name})`
}

// The System entry names what the system's setting gives right now.
const systemChoice = (resolved, checked, command) =>
  choice(`${props.labels.systemSetting} (${resolved})`, checked, command)

// The language the browser asks for first among those on offer, else English;
// what the server picks for a user with no language of their own.
const browserLanguage = () => {
  if (!currentLanguage.value && $Auth.user?.meta?.preferredLanguage) {
    return $Auth.user.meta.preferredLanguage
  }
  const offered = languages.value.map(l => l.tag)
  for (const tag of globalThis.navigator?.languages || []) {
    const base = tag.split('-')[0]
    const hit = offered.find(o => o === tag) || offered.find(o => o.split('-')[0] === base)
    if (hit) return hit
  }
  return 'en'
}

// A submenu entry; the one in force carries a check.
const choice = (label, checked, command) => ({
  label,
  icon: checked ? 'pi pi-check' : 'pi pi-fw',
  command,
})

const themeItem = computed(() => ({
  label: props.labels.userSettingsTheme,
  icon: 'pi pi-palette',
  items: [
    systemChoice(themeLabel(resolveTheme('')), !currentTheme.value, () => changeTheme('')),
    choice(props.labels.lightTheme, currentTheme.value === 'light', () => changeTheme('light')),
    choice(props.labels.darkTheme, currentTheme.value === 'dark', () => changeTheme('dark')),
  ],
}))

const languageItem = computed(() => ({
  label: props.labels.userSettingsLanguage,
  icon: 'pi pi-language',
  items: [
    systemChoice(languageLabel(browserLanguage()), !currentLanguage.value, () =>
      changeLanguage(''),
    ),
    ...languages.value.map(l =>
      choice(languageLabel(l.tag), currentLanguage.value === l.tag, () => changeLanguage(l.tag)),
    ),
  ],
}))

const directionItem = computed(() => ({
  label: props.labels.userSettingsDirection,
  icon: 'pi pi-align-left',
  items: [
    systemChoice(directionLabel(pageDirection('')), !currentDirection.value, () =>
      changeDirection(''),
    ),
    choice(props.labels.leftToRight, currentDirection.value === 'ltr', () =>
      changeDirection('ltr'),
    ),
    choice(props.labels.rightToLeft, currentDirection.value === 'rtl', () =>
      changeDirection('rtl'),
    ),
  ],
}))

const profileMenuItems = computed(() => {
  const items = []

  if ($Auth.user.name) {
    items.push({
      label: $Auth.user.name,
      disabled: true,
      class: 'font-bold',
    })
  }

  if ($Auth.user.email) {
    items.push({
      label: $Auth.user.email,
      disabled: true,
      class: 'text-sm text-muted-color mb-2 -mt-2',
    })
  }

  profileLinks.value.forEach(profileLink => {
    items.push({
      label: profileLink.handle,
      url: profileLink.url,
      target: profileLink.newTab ? '_blank' : '',
    })
  })

  const hasBuiltInProfileItem =
    !settings.value?.hideProfileLink ||
    !settings.value?.hideChangePasswordLink ||
    !settings.value?.hideThemeSelector

  if (profileLinks.value.length && hasBuiltInProfileItem) {
    items.push({ separator: true })
  }

  if (!settings.value?.hideProfileLink) {
    items.push({
      label: props.labels.userSettingsProfile,
      url: $Auth.authURL,
      target: '_blank',
      icon: 'pi pi-user',
    })
  }

  if (!settings.value?.hideChangePasswordLink) {
    items.push({
      label: props.labels.userSettingsChangePassword,
      url: `${$Auth.authURL}/change-password`,
      target: '_blank',
      icon: 'pi pi-key',
    })
  }

  if (!settings.value?.hideThemeSelector) {
    items.push(themeItem.value)
  }

  items.push(languageItem.value, directionItem.value)

  if (props.customProfileItems.length) {
    items.push({ separator: true })
    items.push(...props.customProfileItems)
  }

  items.push({ separator: true })

  items.push({
    label: props.labels.userSettingsLogout,
    icon: 'pi pi-sign-out',
    command: () => logout(),
  })

  items.push({ separator: true })

  items.push({
    label: `${props.labels.version} ${buildVersion.value}`,
    disabled: true,
    class: 'text-sm text-muted-color',
  })

  return items
})

// The signed-in user's full record carries their avatar's kind and colours,
// which the session's copy does not
const userStore = useUserStore()
const me = computed(() => userStore.findByID($Auth.user?.userID) || $Auth.user)
watch(
  () => $Auth.user?.userID,
  id => {
    if (id) userStore.resolveUsers([id]).catch(() => {})
  },
  { immediate: true },
)

const avatar = computed(() => userAvatarSrc($SystemAPI.baseURL, me.value))
const avatarColors = computed(() => userAvatarColors(me.value))

const toggleProfileMenu = event => {
  profileMenu.value.toggle(event)
}

// Saves only the settings named; the rest of the user stays as stored.
const saveMeta = meta => saveOwnSettings($SystemAPI, $Auth.user.userID, meta)

const changeTheme = theme => {
  $Auth.user.meta.theme = theme
  currentTheme.value = theme
  followTheme(theme)
  saveMeta({ theme })
}

const changeDirection = dir => {
  $Auth.user.meta.textDirection = dir
  currentDirection.value = dir
  applyPageDirection(dir)
  saveMeta({ textDirection: dir })
}

// The translations load at start, so a new language takes a reload.
const changeLanguage = lang => {
  saveMeta({ preferredLanguage: lang })
    .then(() => window.location.reload())
    .catch(() => {})
}

const logout = () => {
  $Auth.logout()
}
</script>

<style scoped>
.header-navigation {
  width: 100%;
  min-height: var(--topbar-height);
  background-color: var(--topbar-bg);
  container-type: inline-size;
}

/* The tile a screen puts before its title, one size on every screen. */
.topbar-title :deep([data-topbar-part='tile']) {
  width: 2.25rem;
  height: 2.25rem;
}

.topbar-title :deep([data-topbar-part='tile'] > i) {
  font-size: 1rem;
}

.tools-wrapper > :deep(*) {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  flex-wrap: wrap;
}

/* Mobile trims only — the title is never force-moved; it wraps content-driven
   like every other row (see the template classes). Note the query measures the
   topbar's own width (window minus sidebar), not the viewport. */
@container (max-width: 550px) {
  .header-navigation {
    row-gap: 0.25rem;
  }

  .topbar-title {
    font-size: 1rem;
  }

  .topbar-tools {
    display: none !important;
  }
}
</style>
