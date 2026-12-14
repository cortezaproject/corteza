---
title: Messaging
description: Rooms and private conversations between the people of an instance — messages, files, reactions, mentions, link chips, what administrators set, and who may start a conversation.
---

# Messaging

**Messaging** is where the people of an instance talk to each other: in
**rooms**, which have a name and people who come and go, and in **private
conversations** between a fixed small group. Messages arrive as they are
written, on every screen a person has open.

Open it with the **@** button in the top bar, which shows it in a drawer
beside whatever you are working on, or as the **Messaging** application, which
gives a conversation the whole page. The button carries the number of unread
messages.

## Rooms and private conversations

**New conversation** starts either kind.

|                    | Room                                                     | Private conversation                          |
| ------------------ | -------------------------------------------------------- | --------------------------------------------- |
| **Who is in it**   | The people its owners and moderators add                 | You and up to 7 other people, chosen at start |
| **Changing that**  | Owners and moderators add and remove people              | Nobody can be added or removed                |
| **Name**           | A name of up to 200 characters, and a tile               | Named after the other people in it            |
| **Leaving**        | Anyone can leave; an owner or moderator can add you back | You cannot leave                              |
| **@Human answers** | The default assistant, or the room's own                 | The default assistant                         |

Starting a private conversation with the same people again opens the one you
already have.

Only the people in a conversation can read it, post in it or fetch its files.
No role opens someone else's conversation, an administrator's included, and to
everyone outside it a conversation looks the same as one that does not exist.

Everyone in a room has a role, shown beside their name on the People page of
**Room details**:

| Role          | What they can do                                                                                      |
| ------------- | ----------------------------------------------------------------------------------------------------- |
| **Owner**     | Everything: rename the room and set its tile, add and remove anyone, give roles, choose its assistant |
| **Moderator** | Rename the room and set its tile, add people, remove members                                          |
| **Member**    | Read, post and leave                                                                                  |

The person who creates a room is its first owner. An owner makes someone else
an owner, a moderator or a member from **⋯** beside them; a room always keeps
at least one owner. An owner who leaves, when no other owner can sign in,
hands the room to whoever has been in it longest, and the same happens when
an owner's account is deleted or suspended.

## Messages

A message is text of up to **8,000 characters**. Web addresses in it become
links. You can edit or delete your own messages: an edited message is marked
_(edited)_, and a deleted one stays in place as "Message deleted" with its
text, files and reactions gone for good. Nobody can edit or remove someone
else's message.

A conversation you have on screen counts as read while the browser tab is
visible. Rooms with unread messages show a count in the list.

Small faces at the end of a message show who in the conversation has read up
to it: each person's face sits at the last message they have read, and moves
as they read on. Your own face is not shown to you.

### Replies

**Reply** in a message's hover bar answers that message. Your reply shows
the start of the message it answers above its own text, as that message is
now: edited, it shows the new text, and deleted, it says "Message deleted".
Clicking it goes back to the original, loading older messages to reach it.

Whoever wrote the message you reply to is told as if you had mentioned
them: the reply is marked for them, their bell says you replied to them,
and they get an email if it is still unread after 10 minutes. Nobody is told
of a reply to their own message, or to an @Human answer.

### Reactions

Anyone in a conversation can react to a message with an emoji. A message
carries up to 20 different emoji; hovering one names who reacted. Reactions do
not count as unread messages.

### Files

Attach files with the paperclip, by dropping them on the conversation or by
pasting. A message carries up to **10 files** of up to **25 MB** each.
Pictures are shown in the message and open at full size; every other file is
offered as a download. Files are served only to the people in the
conversation.

### Mentions

Typing `@` offers the people in the conversation. A mentioned person:

- sees the message highlighted,
- gets an outlined **@** on the conversation in their list until they read it,
- gets a notification in the bell, and
- gets an email if the message is still unread after the delay an
  administrator set (10 minutes unless changed).

In a room, **@room** mentions everyone in it. A mention reaches only people in
the conversation, and a name typed without picking it from the list is plain
text.

Under **Notifications** in a conversation's details, each person chooses what
it sends them: **All messages**, **Mentions and replies** (where every
conversation starts) or **Muted**, which sends nothing. Someone who chooses
**All messages** gets the bell and a desktop notification for every message,
@Human's answers included, and the email too if the message is still unread
after the delay. **Also email me** turned off stops that conversation's
emails for them.

When a message is deleted, the notifications it raised lose its text and the
pending emails are cancelled. A pending email is also dropped, for good, when
it falls due while its conversation is deleted, or while Messaging or its
bells are off. A conversation erased for good takes the notifications it
raised with it.

### Links into @Human

A link to something in @Human — a record, a page, a project, a person, an
agent, another conversation — is drawn as a chip with the thing's kind and
name. Each reader gets the chip their own access allows: someone who may not
read the thing sees only what kind of thing it is.

### @Human

Typing `@` also offers **@Human**. A message that tags it is answered in the
conversation by an agent, for everyone there to read. What answers, and with
whose access, is covered in
[@Human in conversations](./agents#human-in-conversations).

## People who are no longer active

When someone's account is deleted or suspended, their messages stay. In a
private conversation with them you can still read the history and still write,
and a notice says they will not see new messages. They receive no
notifications or emails. **Room details** marks them **Deactivated**.

## Administration

**Admin › Interfaces › Messaging** holds the settings for the whole instance:

- **Messaging is on** — off hides Messaging for everyone and keeps every
  conversation as it is.
- **Notifications** — whether **@room** calls on everyone in the room (off,
  `@room` is plain text and notifies nobody); whether conversations ring the
  bell, for mentions, replies and every message to people who chose **All
  messages**; and whether a bell entry still unread is emailed. With the bell
  off, conversations send no bell entry, desktop notification or email to
  anyone, whatever each person chose; unread counts stay. Messaging sets its
  own minutes before that email and the template it is written with,
  separate from the ones **Admin › Email** sets for comment mentions.
- **Show read receipts** — off, nobody sees how far the others in a
  conversation have read, and no faces show at the end of messages.
- **@Human in conversations** — whether @Human answers, the default assistant,
  how many earlier messages it is given, and whose access answers are read
  with. See [@Human in conversations](./agents#human-in-conversations).
- **What rooms may change** — whether rooms change their name and icon,
  change their people, and choose their own assistant. A switch turned off
  holds in every room, whatever role anyone has there; the first two are on
  and the assistant is off until you turn it on.

Messaging is also an application in the menu, so its tile can be hidden or
shown per role like any other. See [Home and apps](./home). Under
**Admin › Appearance › Topbar**, **Show Messaging** takes the Messaging button
and its drawer out of the top bar for everyone when turned off; the Messaging
page still opens from the menu.

### Who may use Messaging

Seven permissions, in the **Messaging** card under
**Admin › Permissions › System**. Everyone signed in holds all of them at
first.

| Permission                        | What it lets a role do                                                                  |
| --------------------------------- | --------------------------------------------------------------------------------------- |
| **Read messages**                 | Open Messaging and read their conversations. Without it the button, drawer and page go. |
| **Send messages and reactions**   | Post, reply, react and send files in their conversations.                               |
| **Edit own messages**             | Change the text of messages they wrote.                                                 |
| **Delete own messages**           | Delete messages they wrote.                                                             |
| **Create rooms**                  | Start a named room.                                                                     |
| **Manage rooms you can moderate** | Rename a room and change its people, roles and assistant, as their room role allows.    |
| **Start private conversations**   | Start a private conversation with chosen people.                                        |

To narrow what a role may do, deny the permission on it. Someone denied
**Read messages** can still be added to conversations, but is sent nothing
from them (no live messages, notifications or emails) until it is allowed
again. Someone who may read but not send sees a line in place of the message
box saying their access lets them read the conversation but not write in it.

### What is recorded

The action log records that a message was posted, edited, deleted or reacted
to and by whom, and never the text. Messages are kept
until their author deletes them; there is no retention period, and there is no
screen from which an administrator reads or removes other people's
conversations.
