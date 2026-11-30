// The parts of Admin › Messaging, in tab order, each with the route that
// shows it and the permission that reveals it: the instance's rooms,
// conversations and files to whoever may manage every room, the settings to
// whoever may read them.

export const MANAGE = ['system/', 'messaging-rooms.manage']
export const SETTINGS = ['system/', 'settings.read']

export const MESSAGING_TABS = [
  { key: 'overview', route: 'system.messaging.overview', check: MANAGE },
  { key: 'rooms', route: 'system.messaging.rooms', check: MANAGE },
  { key: 'files', route: 'system.messaging.files', check: MANAGE },
  { key: 'settings', route: 'system.messaging.settings', check: SETTINGS },
]

// Every route of Admin › Messaging, the bare address included.
export const MESSAGING_ROUTES = ['system.messaging', ...MESSAGING_TABS.map(t => t.route)]

// The tabs this viewer may open.
export const reachableTabs = can => MESSAGING_TABS.filter(tab => can(...tab.check))
