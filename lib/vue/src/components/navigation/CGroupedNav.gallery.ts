import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CGroupedNav from './CGroupedNav.vue'

export default {
  name: 'CGroupedNav',
  family: 'navigation',
  summary:
    "A section's menu: rows in their group's hue under uppercase headings, searchable, nested.",
  variants: [
    {
      name: 'Groups, one row current',
      render: () =>
        h('div', { class: 'w-72' }, [
          h(CGroupedNav, {
            current: 'roles',
            groups: [
              { key: 'top', items: [{ key: 'dashboard', label: 'Dashboard', icon: 'pi pi-home' }] },
              {
                key: 'access',
                label: 'Access',
                hue: 'fuchsia',
                items: [
                  { key: 'users', label: 'Users', icon: 'pi pi-user' },
                  { key: 'roles', label: 'Roles', icon: 'pi pi-id-card' },
                  { key: 'permissions', label: 'Permissions', icon: 'pi pi-lock' },
                ],
              },
              {
                key: 'automation',
                label: 'Automation',
                hue: 'orange',
                items: [{ key: 'taq', label: 'TAQ', icon: 'pi pi-bolt' }],
              },
            ],
          }),
        ]),
    },
    {
      name: 'Searchable, counted, nested',
      render: () =>
        h('div', { class: 'w-72 h-96 flex flex-col' }, [
          h(CGroupedNav, {
            current: 'account',
            searchPlaceholder: 'Search pages',
            noResultsLabel: 'No pages match',
            groups: [
              {
                key: 'pages',
                label: 'Pages',
                hue: 'blue',
                count: 3,
                items: [
                  { key: 'overview', label: 'Sales overview', icon: 'pi pi-chart-line' },
                  {
                    key: 'accounts',
                    label: 'Accounts',
                    icon: 'pi pi-building',
                    children: [{ key: 'account', label: 'Account', icon: 'pi pi-file' }],
                  },
                  { key: 'contacts', label: 'Contacts', icon: 'pi pi-users', hue: 'teal' },
                ],
              },
            ],
          }),
        ]),
    },
  ],
} satisfies GalleryEntry
