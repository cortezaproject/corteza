// Where each realtime message goes. Every message is re-broadcast on the event
// bus first, so a section on show can react to its own types; then the first
// store that claims it has it, in this order: notifications (a new one also
// raises a toast and an OS notification), presence, people's online status,
// the assistant's runs, the person's conversations. What none claims is matched by type: reminders and
// workflow prompts.
export function createRealtimeDispatch({
  eventBus,
  notifications,
  presence,
  status,
  agentChat,
  chat,
  reminders,
  workflowPrompts,
  toast,
  systemNotifications,
  currentWebapp,
}) {
  return function dispatch(msg) {
    eventBus?.emit('realtime', msg)

    if (notifications.handleRealtime(msg)) {
      if (msg['@type'] === 'notification') {
        toast.show(msg['@value'])
        systemNotifications.notify(msg['@value'])
      }
      return
    }
    if (presence.handleRealtime(msg)) return
    if (status?.handleRealtime(msg)) return
    if (agentChat.handleRealtime(msg)) return
    if (chat.handleRealtime(msg)) return

    switch (msg['@type']) {
      case 'reminder':
        reminders.handleRealtimeReminder(msg['@value'])
        break
      case 'workflowSessionPrompt':
        workflowPrompts.newPrompt(msg['@value'], currentWebapp())
        break
      case 'workflowSessionResumed':
        workflowPrompts.clear(msg['@value'])
        break
    }
  }
}
