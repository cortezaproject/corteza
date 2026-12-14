// Global rich text content styles — apply .rt-content class to any container showing Tiptap HTML
import './assets/css/rt-content.css'
import './assets/css/new-tab.css'

// Export Vue plugins
export { default as AuthPlugin } from './plugins/auth'
export {
  AutomationAPIPlugin,
  ComposeAPIPlugin,
  DiscoveryAPIPlugin,
  FederationAPIPlugin,
  SystemAPIPlugin,
} from './plugins/human-api'
export { I18nPlugin } from './plugins/i18n'
export { SettingsPlugin } from './plugins/settings'
export { PrimeVueComponentsPlugin } from './plugins/primevue-components'
export {
  primeVueLocale,
  localeDateFormat,
  localeDirection,
  localeFirstDayOfWeek,
  systemLocale,
} from './plugins/primevue-locale'
export {
  applyPageDirection,
  pageDirection,
  usePageDirection,
  type Direction,
} from './plugins/page-direction'
export { ToastPlugin } from './plugins/toast'
export { EventBusPlugin } from './plugins/event-bus'

// Corredor client-side automation: the script bus, the manual-script hooks and
// the exec contexts client scripts run in
export {
  ComposeCtx,
  ComposeUIHelper,
  ScriptBusKey,
  ScriptBusPlugin,
  UIHooks,
  UIHooksKey,
  UIHooksPlugin,
  WebappCtx,
  constraintChips,
  loadClientScripts,
  registerServerScripts,
  wellKnownScriptPairs,
} from './corredor'
export type { Script as CorredorScript, ScriptEvent } from './corredor'

// Export stores
export { useRBACStore } from './composables/useRBAC'
export { useApplicationsStore } from './stores/useApplicationsStore'
export { useNotificationsStore } from './stores/useNotificationsStore'
export { useOpenNotification } from './composables/useOpenNotification'
export { useNotificationToast } from './composables/useNotificationToast'
export { usePresenceStore } from './stores/usePresenceStore'
export type { PresenceSender, LiveChange, TypingPerson } from './stores/usePresenceStore'
export { useStatusStore, AWAY_AFTER } from './stores/useStatusStore'
export type { PersonStatus, StatusSender } from './stores/useStatusStore'
export { useAgentChatStore } from './stores/useAgentChatStore'
export { useChatStore } from './stores/useChatStore'
export { forgetDrafts } from './utils/chatDrafts'
export { saveOwnSettings } from './utils/ownSettings'
export { useWorkflowPromptsStore } from './stores/useWorkflowPromptsStore'
export { useToastStackStore } from './stores/useToastStackStore'
export type { ToastInput, ToastItem, ToastKind } from './stores/useToastStackStore'
export { useNamespaceStore } from './stores/useNamespaceStore'
export { useModuleStore } from './stores/useModuleStore'
export { useChartStore } from './stores/useChartStore'
export { usePageStore } from './stores/usePageStore'
export { usePageLayoutStore } from './stores/usePageLayoutStore'
export { useAgentStore } from './stores/useAgentStore'
export { useChatbotStore } from './stores/useChatbotStore'
export { useWorkflowStore } from './stores/useWorkflowStore'
export { useAutomationStore } from './stores/useAutomationStore'
export { useRecordStore } from './stores/useRecordStore'
export { useUserStore } from './stores/useUserStore'
export { useRightSidebarStore } from './stores/useRightSidebarStore'
export { useConfirmDelete } from './composables/useConfirmDelete'
export { useModuleConsequences } from './composables/useModuleConsequences'
export { useSignedFiles } from './composables/useSignedFiles'
export type { SignedFile } from './composables/useSignedFiles'
export type {
  ConsequencesDecision,
  ConsequencesQuestion,
} from './composables/useModuleConsequences'
export { useAgentTurn } from './composables/useAgentTurn'
export { PAGE_HUE, providePageHue, usePageHue } from './composables/usePageHue'
export { useDecoratedMentions } from './composables/useDecoratedMentions'
export { useResourceList } from './composables/useResourceList'
export { useCursorPages } from './composables/useCursorPages'
export { useClientPages } from './composables/useClientPages'
export { useLabelCatalogue, invalidateLabelCatalogue } from './composables/useLabelCatalogue'
export { LABEL_HUES, LABEL_ICONS, labelFilterParam, labelKeys } from './components/label/labels'
export type { LabelDefinition, LabelSet } from './components/label/labels'
export {
  CHANGED_AT_KEY,
  CHANGED_AT_SORT,
  changedAt,
  changedAtField,
  changedAtText,
  changedAtTitle,
  resourceState,
} from './composables/useChangedAt'
export { statusFilter, statusOf } from './composables/useResourceStatus'
export {
  currentTheme,
  getTheme,
  getThemeVariables,
  setThemes,
  useIsDark,
  useTheme,
} from './composables/useTheme'
export { followTheme, resolveTheme } from './composables/useThemeSetting'
export { brandLogoUrl, useBrandLogo, useOsColorScheme } from './composables/useBrandLogo'
export { useDeferredBusy } from './composables/useDeferredBusy'
export { useHeldLoading } from './composables/useHeldLoading'
export { useTableBusy } from './composables/useTableBusy'
export { useGrowOnlyColumns } from './composables/useGrowOnlyColumns'
export { useMinDuration, withMinDuration } from './composables/useMinDuration'
export { useUserResolver } from './composables/useUserResolver'
export { useFileUpload } from './composables/useFileUpload'
export { providePermissions, usePermissions, PermissionsKey } from './composables/usePermissions'
export { useRightSidebarResize } from './composables/useRightSidebarResize'
export {
  useSystemNotificationPermission,
  useSystemNotifications,
} from './composables/useSystemNotifications'
export { useAgentRouteContextProvider } from './composables/useAgentRouteContextProvider'
export { useAgentScreen, agentScreen } from './composables/useAgentScreen'
export type { ScreenDescription } from './composables/useAgentScreen'
export { useUnsavedGuard, allowUnload } from './composables/useUnsavedGuard'
export {
  useIdleSignOut,
  idleTimeoutSeconds,
  IDLE_MIN_SECONDS,
  IDLE_WARN_SECONDS,
} from './composables/useIdleSignOut'
export { useLeaveConfirm } from './composables/useLeaveConfirm'
export { useDraftGuard } from './composables/useDraftGuard'
export { useSaveConflict, isStaleError, STALE_DATA } from './composables/useSaveConflict'
export { usePresence } from './composables/usePresence'
export { useTyping } from './composables/useTyping'
export { useStatus } from './composables/useStatus'
export { useAwayTracker } from './composables/useAwayTracker'
export type { SaveConflictInfo, SaveConflictOptions } from './composables/useSaveConflict'
export { useHistoryBack } from './composables/useHistoryBack'
export { appIconFallback, appTile, hasOwnAppLogo, resolveAppLogoUrl } from './utils/appIcons'
export { renderIcon } from './utils/iconImage'
export { isAppUrlLocal, resolveAppUrl } from './utils/appUrl'
export { CONCERN_HUES, HUES, HUE_NAMES, hue, isHue, tile } from './utils/hues'
export { RESOURCE_KINDS, openTint, plainKeys, resourceKind } from './utils/resourceKinds'
export type { ResourceKind, ResourceKindType } from './utils/resourceKinds'
export { PAGE_BLOCKS, pageBlock } from './utils/pageBlocks'
export type { PageBlock, PageBlockKind } from './utils/pageBlocks'
export { durationLabel, isPositiveDuration } from './components/input/duration'
export { pageIconImage, pagePreset, presetNavIcon, withPagePreset } from './utils/pageIcons'
export type { PageNavIcon, PagePreset } from './utils/pageIcons'
export { ITEM_ICONS, moduleTile, ownTile } from './utils/itemIcons'
export {
  avatarStack,
  initialsOf,
  userAvatarColors,
  userAvatarPerson,
  userAvatarSrc,
  userDisplayName,
} from './utils/avatars'
export type { AvatarPerson, AvatarStack } from './utils/avatars'
export {
  triggerEventLabel,
  triggerLabel,
  triggerResourceLabel,
  triggerShortLabel,
} from './utils/triggers'
export type { Concern, Hue, HueName } from './utils/hues'
export * as websocket from './libs/websocket'

// Export filters
export * as filters from './filters'

// Coordinate helpers shared with anything that stores a map view
export * as mapGeo from './components/map/geo'
export { geoSearchProvider, useGeoSearchProvider } from './components/map/geosearch'

// Export components
export * as components from './components'

// Direct named exports for specific components
export { CEmojiPicker } from './components'
export { registerAllEchartsModules } from './components'
export { CManualScriptButtons } from './components'
export { loadEmojiData } from './utils/emoji'
export type { EmojiEntry } from './utils/emoji'
export { CChatbotInbox, makeChatbotInboxTranslations } from './components'
export {
  CAgentChat,
  CAgentConversations,
  CAgentSidebar,
  CAgentSidebarButton,
  CChatMessages,
  CConversationTabs,
  makeAgentChatTranslations,
  useConversationList,
} from './components'
export type { AgentChatTranslations } from './components/agent/translations'
export {
  CMessagingNewDialog,
  CMessagingRoomPanel,
  CMessagingRoomTile,
  CMessagingRooms,
  CMessagingSidebar,
  CMessagingSidebarButton,
  CMessagingThread,
} from './components'
export { roomTitle } from './components/messaging/rooms'
export { fileLook, fileSize, fileType, isPDFFile, isPictureFile } from './utils/files'
export { topbarToolsShown } from './components/navigation/topbarTools'
export {
  sidebarAgents,
  loadSidebarAgents,
  offeredIn,
  placeChoices,
  startingAgent,
  ASSISTANT_PLACES,
  SHIPPED_ASSISTANT_HANDLE,
} from './components/agent/sidebarAgents'
export type { AssistantPlace, AssistantPlaceSettings } from './components/agent/sidebarAgents'
export { ASSISTANT_LOGO_URL, agentFace, isShippedFace } from './components/agent/agentFace'
export type { AgentFace } from './components/agent/agentFace'

// Expression inputs: scope building for CInputExpression (exported from
// components) and CExpressionHint (registered globally by PrimeVueComponentsPlugin).
export {
  buildScope,
  buildExprScope,
  buildFieldExprScope,
  buildRoleScope,
  buildWorkflowScope,
  membersAt,
  resolvePath,
} from './components/expression/catalog'
export type {
  ScopeEntry,
  ScopeModule,
  ScopeSource,
  FieldExprKind,
  TriggerProperty,
} from './components/expression/catalog'
export {
  lintExpression,
  scanHoles,
  scanIdents,
  tokenRanges,
  QL_KEYWORDS,
  QL_SYSTEM_FIELDS,
  EXPR_FUNCTIONS,
} from './components/expression/syntax'
