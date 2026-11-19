import { defineConfig } from 'vitepress'
import llmstxt, { copyOrDownloadAsMarkdownButtons } from 'vitepress-plugin-llms'

export default defineConfig({
  title: '@Human Docs',
  description: 'Build apps, automations and AI agents on @Human.',
  cleanUrls: true,
  // Quickstart points at the reader's own local instance.
  ignoreDeadLinks: 'localhostLinks',
  lastUpdated: true,

  // Generated pages keep the .gen marker on disk and drop it from the URL.
  rewrites: {
    'reference/environment.gen.md': 'reference/environment.md',
    'reference/permissions/:name.gen.md': 'reference/permissions/:name.md',
    'reference/expressions/:name.gen.md': 'reference/expressions/:name.md',
    'reference/taq/:name.gen.md': 'reference/taq/:name.md',
    'reference/mcp-tools.gen.md': 'reference/mcp-tools.md',
  },

  head: [
    ['link', { rel: 'icon', type: 'image/svg+xml', href: '/icon.svg' }],
    ['meta', { name: 'theme-color', content: '#09344E' }],
  ],

  markdown: {
    config(md) {
      md.use(copyOrDownloadAsMarkdownButtons)
    },
  },

  vite: {
    plugins: [
      llmstxt({ title: '@Human', description: 'Build apps, automations and AI agents on @Human.' }),
    ],
  },

  themeConfig: {
    logo: { light: '/logo.svg', dark: '/logo-dark.svg', alt: '@Human' },
    siteTitle: false,

    nav: [
      { text: 'Get started', link: '/get-started/', activeMatch: '^/get-started/' },
      { text: 'Platform', link: '/platform/', activeMatch: '^/platform/' },
      { text: 'Reference', link: '/reference/expressions/', activeMatch: '^/reference/' },
    ],

    sidebar: [
      {
        text: 'Get started',
        items: [
          { text: 'What is @Human', link: '/get-started/' },
          { text: 'Quickstart', link: '/get-started/quickstart' },
          { text: 'Core concepts', link: '/get-started/concepts' },
          { text: 'How building works', link: '/get-started/building' },
          { text: 'Glossary', link: '/get-started/glossary' },
        ],
      },
      {
        text: 'Platform',
        items: [
          { text: 'Overview', link: '/platform/' },
          { text: 'Home and apps', link: '/platform/home' },
          { text: 'Namespaces and data', link: '/platform/namespaces' },
          { text: 'Automation (TAQ)', link: '/platform/automation' },
          { text: 'Agents', link: '/platform/agents' },
          { text: 'Chatbots', link: '/platform/chatbots' },
          { text: 'Messaging', link: '/platform/messaging' },
          { text: 'Projects', link: '/platform/projects' },
          { text: 'Administration', link: '/platform/administration' },
          { text: 'Federation', link: '/platform/federation' },
        ],
      },
      {
        text: 'Reference',
        items: [
          { text: 'Expressions', link: '/reference/expressions/' },
          { text: 'Expression functions', link: '/reference/expressions/functions' },
          { text: 'Expression types', link: '/reference/expressions/types' },
          { text: 'TAQ triggers', link: '/reference/taq/triggers' },
          { text: 'TAQ steps', link: '/reference/taq/steps' },
          { text: 'MCP tools', link: '/reference/mcp-tools' },
          { text: 'Schemas', link: '/reference/schemas' },
          { text: 'Environment variables', link: '/reference/environment' },
          {
            text: 'Permissions',
            link: '/reference/permissions/',
            collapsed: true,
            items: [
              { text: 'System', link: '/reference/permissions/system' },
              { text: 'Compose', link: '/reference/permissions/compose' },
              { text: 'Automation', link: '/reference/permissions/automation' },
              { text: 'Federation', link: '/reference/permissions/federation' },
            ],
          },
        ],
      },
      {
        text: 'Upgrading',
        items: [{ text: 'From Corteza', link: '/upgrading/corteza' }],
      },
    ],

    search: { provider: 'local' },
    outline: { level: [2, 3], label: 'On this page' },
    docFooter: { prev: 'Previous', next: 'Next' },
    footer: { message: 'Released under the Apache 2.0 License.' },
  },
})
