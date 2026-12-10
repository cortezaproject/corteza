import { defineComponent, provide } from 'vue'
import { useChatStore } from '../../stores/useChatStore'
import { useUserStore } from '../../stores/useUserStore'

const ME = '1'
const at = (minutesAgo: number) => new Date(Date.now() - minutesAgo * 60000).toISOString()

const message = (seq: number, createdBy: string, body: string, minutesAgo: number) => ({
  messageID: String(100 + seq),
  roomID: '10',
  seq,
  body,
  createdBy,
  createdAt: at(minutesAgo),
})

const MESSAGES = [
  message(1, '2', '<p>The shortlist export failed again overnight.</p>', 1500),
  {
    ...message(2, '3', '<p>Rate limit on the HR system. I can rerun at noon.</p>', 62),
    reactions: [
      { emoji: '👍', userIDs: [ME, '2'] },
      { emoji: '👀', userIDs: ['2'] },
    ],
  },
  message(3, ME, '<p>Thanks, rerun at noon then.</p>', 60),
]

const member = (userID: string, role = 'member') => ({ roomID: '10', userID, role })

// Signs a person in and gives them two conversations, one of them open with
// its messages, so a messaging block has something to show without a server.
export const WithConversations = defineComponent({
  props: { active: { type: Boolean, default: true } },
  setup(props, { slots }) {
    provide('$Auth', { user: { userID: ME } })

    useUserStore().storeUsers([
      { userID: ME, name: 'Dana Avsec' },
      { userID: '2', name: 'Maja Kovač' },
      { userID: '3', name: 'Luka Novak' },
    ])

    const chat = useChatStore()
    chat.rooms = [
      {
        roomID: '10',
        kind: 'room',
        name: 'Service desk',
        members: [member(ME, 'owner'), member('2'), member('3')],
        lastSeq: 3,
        lastReadSeq: 3,
        lastMessageID: '103',
        lastMessage: MESSAGES[2],
        unread: 0,
        canUpdate: true,
        canManageMembers: true,
        canSetRoles: true,
        canLeave: true,
      },
      {
        roomID: '11',
        kind: 'direct',
        name: '',
        members: [member(ME), member('3')],
        lastSeq: 4,
        lastReadSeq: 2,
        lastMessageID: '204',
        lastMessage: { ...message(4, '3', '<p>Sent the list.</p>', 5), roomID: '11' },
        unread: 2,
        canUpdate: false,
        canManageMembers: false,
        canLeave: false,
        canClose: true,
      },
    ]
    chat.loaded = true
    chat.threads = {
      '10': { messages: MESSAGES, cursor: '', loading: false, loaded: true, failed: false },
    }
    chat.activeRoomID = props.active ? '10' : ''

    return () => slots.default?.()
  },
})
