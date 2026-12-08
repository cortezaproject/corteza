/**
 * @planetcrust/human-js
 *
 * Core JavaScript/TypeScript library for @Human
 * Provides API clients, type definitions, utilities, and models
 */

// Core utilities
export { NoID } from './cast'

// Handles made from names: lower snake case, unique among the taken ones
export { HANDLE_PATTERN, handleFrom, uniqueHandle } from './handle'

// Markdown renderer (shared by chat surfaces — agent chat, chatbot inbox, embeddable widget)
export {
  markdownLine,
  renderChatMarkdown,
  renderMarkdown,
  renderMarkdownInline,
  sanitizeHtml,
} from './markdown'
export type { MarkdownOptions } from './markdown'

// POST requests answered with a stream of server-sent events (agent runs)
export { postEventStream, getEventStream, parseEvents, StreamError } from './eventStream'
export type { StreamEvent, StreamClient } from './eventStream'

// Event bus for client-side event handling
export * as eventbus from './eventbus'

// Corredor automation scripting support
export * as corredor from './corredor'

// Validation utilities
export * as validator from './validator/validator'

// Compose module (records, modules, namespaces, pages, charts, etc.)
export * as compose from './compose'

// System module (users, roles, applications, settings, etc.)
export * as system from './system'

// Automation module (workflows, triggers, etc.)
export * as automation from './automation'

// Shared utilities and types
export * as shared from './shared'

// API Clients for backend communication
export * as apiClients from './api-clients'

// Formatting utilities (dates, numbers, etc.)
export * as fmt from './formatting'
