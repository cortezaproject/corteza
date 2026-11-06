// Translations contract for the shared CAgentChat component.
// Each caller (sidebar, page block, agent preview, ...) owns its own i18n keys
// and builds this object from its own prefix via makeAgentChatTranslations(t, prefix).

export interface AgentChatTranslations {
  title: string
  placeholder: string
  thinking: string
  empty: string
  newChat: string
  clearAllChats: string
  chatTab: (id: number) => string
  noAgents: string
  approval: {
    title: string
    body: (tool: string) => string
    destructive: string
    allow: string
    allowChat: string
    deny: string
    denied: string
  }
  // The list of conversations beside the chat.
  list: {
    show: string
    close: string
    earlier: string
    newReply: string
    deleteConfirm: string
    moreActions: string
  }
  history: {
    button: string
    empty: string
    loading: string
    deleteTooltip: string
    untitled: string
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
    thinking: k('thinking'),
    empty: k('empty'),
    newChat: k('newChat'),
    clearAllChats: k('clearAllChats'),
    chatTab: (id: number) => k('chatTab', { id }),
    noAgents: k('noAgents'),
    approval: {
      title: k('approval.title'),
      body: (tool: string) => k('approval.body', { tool }),
      destructive: k('approval.destructive'),
      allow: k('approval.allow'),
      allowChat: k('approval.allowChat'),
      deny: k('approval.deny'),
      denied: k('approval.denied'),
    },
    list: {
      show: k('list.show'),
      close: k('list.close'),
      earlier: k('list.earlier'),
      newReply: k('list.newReply'),
      deleteConfirm: k('list.deleteConfirm'),
      moreActions: k('list.moreActions'),
    },
    history: {
      button: k('history.button'),
      empty: k('history.empty'),
      loading: k('history.loading'),
      deleteTooltip: k('history.deleteTooltip'),
      untitled: k('history.untitled'),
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
