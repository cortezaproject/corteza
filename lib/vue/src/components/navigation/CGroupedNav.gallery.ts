import { h } from 'vue'
import type { GalleryEntry } from '../gallery'
import CGroupedNav from './CGroupedNav.vue'

export default {
  name: 'CGroupedNav',
  family: 'navigation',
  summary: "A section's menu: rows in their group's hue under uppercase headings.",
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
  ],
} satisfies GalleryEntry
