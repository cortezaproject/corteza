// Translations contract for the shared CAgentChat component.
// Each caller (sidebar, page block, agent preview, ...) owns its own i18n keys
// and builds this object from its own prefix via makeAgentChatTranslations(t, prefix).

export interface AgentChatTranslations {
  title: string
  placeholder: string
  // The composer's line on a conversation somebody else started.
  notYours: string
  thinking: string
  empty: string
  newChat: string
  clearAllChats: string
  chatTab: (id: number) => string
  noAgents: string
  approval: {
    title: string
    body: (tool: string) => string
    // The body for a record update the card previews; record may be empty.
    update: (record: string, module: string) => string
    destructive: string
    allow: string
    allowChat: (tool: string) => string
    allowAll: string
    allowAllNote: string
    deny: string
    denied: string
  }
  // The list of conversations beside the chat.
  list: {
    show: string
    close: string
    // Marks the agent a new chat starts with in New chat's menu.
    defaultAgent: string
    earlier: string
    newReply: string
    deleteConfirm: string
    moreActions: string
    failed: string
  }
  // Files sent with a message, for an agent that takes them.
  files: {
    attach: string
    open: (name: string) => string
    remove: string
    tooLarge: string
    tooMany: (max: number) => string
    uploadFailed: string
    readingScan: string
    readingPicture: string
    readPages: (read: number, pages: number) => string
  }
  history: {
    button: string
    empty: string
    loading: string
    deleteTooltip: string
    untitled: string
  }
  // What a run that did not finish says, by its notice code, and what it
  // offers to do next.
  failure: {
    say: (code: string, detail: Record<string, string>) => string
    fix: (code: string) => string
    tryAgain: string
    newChat: string
    details: string
  }
  // A run as it goes and once it has ended: its steps, reasoning and time,
  // and stopping it.
  run: {
    reasoning: string
    stop: string
    stopped: string
    working: string
    workedFor: (duration: string) => string
    steps: (count: number) => string
    loadingTools: string
    stepFailed: string
    stepWaiting: string
    today: string
    yesterday: string
    copy: string
    copyPlain: string
    askAgain: string
    copied: string
    moreActions: string
  }
  // What a run that found no AI provider to use says, to someone who can set
  // one up and to someone who cannot.
  setup: {
    noProvider: string
    noProviderAdmin: string
    chooseProvider: string
    chooseProviderAdmin: (link: string) => string
    waiting: string
  }
}

type TFn = (key: string, params?: Record<string, any>) => string

export function makeAgentChatTranslations(t: TFn, prefix: string): AgentChatTranslations {
  const k = (key: string, params?: Record<string, any>) => t(`${prefix}${key}`, params || {})
  return {
    title: k('title'),
    placeholder: k('placeholder'),
    notYours: k('notYours'),
    thinking: k('thinking'),
    empty: k('empty'),
    newChat: k('newChat'),
    clearAllChats: k('clearAllChats'),
    chatTab: (id: number) => k('chatTab', { id }),
    noAgents: k('noAgents'),
    approval: {
      title: k('approval.title'),
      body: (tool: string) => k('approval.body', { tool }),
      update: (record: string, module: string) =>
        record ? k('approval.update', { record, module }) : k('approval.updateUnnamed', { module }),
      destructive: k('approval.destructive'),
      allow: k('approval.allow'),
      allowChat: (tool: string) => k('approval.allowChat', { tool }),
      allowAll: k('approval.allowAll'),
      allowAllNote: k('approval.allowAllNote'),
      deny: k('approval.deny'),
      denied: k('approval.denied'),
    },
    list: {
      show: k('list.show'),
      close: k('list.close'),
      defaultAgent: k('list.defaultAgent'),
      earlier: k('list.earlier'),
      newReply: k('list.newReply'),
      deleteConfirm: k('list.deleteConfirm'),
      moreActions: k('list.moreActions'),
      failed: k('list.failed'),
    },
    files: {
      attach: k('files.attach'),
      open: (name: string) => k('files.open', { name }),
      remove: k('files.remove'),
      tooLarge: k('files.tooLarge'),
      tooMany: (max: number) => k('files.tooMany', { max }),
      uploadFailed: k('files.uploadFailed'),
      readingScan: k('files.readingScan'),
      readingPicture: k('files.readingPicture'),
      readPages: (read: number, pages: number) => k('files.readPages', { read, pages }),
    },
    history: {
      button: k('history.button'),
      empty: k('history.empty'),
      loading: k('history.loading'),
      deleteTooltip: k('history.deleteTooltip'),
      untitled: k('history.untitled'),
    },
    failure: {
      say: (code: string, detail: Record<string, string>) => failureText(k, code, detail),
      fix: (code: string) => (FIXES[code] ? k(`failure.fix.${FIXES[code]}`) : ''),
      tryAgain: k('failure.tryAgain'),
      newChat: k('failure.newChat'),
      details: k('failure.details'),
    },
    run: {
      reasoning: k('run.reasoning'),
      stop: k('run.stop'),
      stopped: k('run.stopped'),
      working: k('run.working'),
      workedFor: (duration: string) => k('run.workedFor', { duration }),
      steps: (count: number) => (count === 1 ? k('run.oneStep') : k('run.steps', { count })),
      loadingTools: k('run.loadingTools'),
      stepFailed: k('run.stepFailed'),
      stepWaiting: k('run.stepWaiting'),
      today: k('run.today'),
      yesterday: k('run.yesterday'),
      copy: k('run.copy'),
      copyPlain: k('run.copyPlain'),
      askAgain: k('run.askAgain'),
      copied: k('run.copied'),
      moreActions: k('run.moreActions'),
    },
    setup: {
      noProvider: k('setup.noProvider'),
      noProviderAdmin: k('setup.noProviderAdmin'),
      chooseProvider: k('setup.chooseProvider'),
      chooseProviderAdmin: (link: string) => k('setup.chooseProviderAdmin', { link }),
      waiting: k('setup.waiting'),
    },
  }
}

// The settings a failure can be fixed in, by notice code.
const FIXES: Record<string, string> = {
  timeout: 'timeLimit',
  budget: 'budget',
  model_unavailable: 'model',
  provider_key: 'provider',
  no_provider: 'addProvider',
  provider_not_chosen: 'chooseProvider',
}

// The sentences a failure is said in, by notice code; a detail the sentence
// names but the notice lacks picks the variant without it.
const SAYINGS: Record<string, [string, string?]> = {
  timeout: ['timeout', 'limit'],
  budget: ['budget'],
  model_unavailable: ['modelUnavailable', 'model'],
  provider_key: ['providerKey'],
  provider_busy: ['providerBusy'],
  too_long: ['tooLong'],
  provider_failed: ['providerFailed'],
  tools_failed: ['toolsFailed'],
  guard_blocked: ['guardBlocked', 'reason'],
  withheld: ['withheld'],
  no_provider: ['noProvider'],
  provider_not_chosen: ['providerNotChosen'],
}

function failureText(
  k: (key: string, params?: Record<string, any>) => string,
  code: string,
  detail: Record<string, string>,
): string {
  const [key, param] = SAYINGS[code] || ['failed']
  if (param && !detail?.[param]) return k(`failure.${key}Plain`)
  return k(`failure.${key}`, detail)
}
