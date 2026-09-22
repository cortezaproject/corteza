import { defineStore } from 'pinia'
import { MANAGE_COUNTS, MEMBERS, PROJECTS } from '../mock/data'

const slug = name =>
  name
    .toLowerCase()
    .replace(/[^a-z0-9]+/g, '-')
    .replace(/^-|-$/g, '') || 'project'

// Console state over the mock data: the project list, its members, the
// landing scope, and which version of each project is open. The editable
// version is always the draft, so opening a project selects that one.
export const useConsoleStore = defineStore('project-console', {
  state: () => ({
    projects: PROJECTS.map(p => ({ ...p })),
    members: MEMBERS.map(m => ({ ...m })),
    scope: 'mine',
    versionByProject: {},
    manageCounts: { ...MANAGE_COUNTS },
  }),

  getters: {
    projectById: state => id => state.projects.find(p => p.id === id) || null,

    // `mine` is the user's own; `team` adds the team's; `all` is everything.
    scopedProjects: state => {
      const rank = { mine: 0, team: 1, all: 2 }
      const max = rank[state.scope] ?? 2
      return state.projects.filter(p => (rank[p.scope] ?? 2) <= max)
    },

    scopeCounts: state => ({
      mine: state.projects.filter(p => p.scope === 'mine').length,
      team: state.projects.filter(p => p.scope !== 'all').length,
      all: state.projects.length,
    }),

    membersFor: state => project =>
      (project?.memberIds || []).map(id => state.members.find(m => m.id === id)).filter(Boolean),

    currentVersion: state => project => {
      if (!project) return null
      const label = state.versionByProject[project.id]
      return (
        project.versions.find(v => v.label === label) ||
        project.versions.find(v => v.state === 'draft') ||
        project.versions[0]
      )
    },

    activeVersion: () => project => project?.versions.find(v => v.state === 'active') || null,
  },

  actions: {
    setScope(scope) {
      this.scope = scope
    },

    selectVersion(projectId, label) {
      this.versionByProject[projectId] = label
    },

    // A fresh project starts genuinely empty: one draft version, nothing built.
    addProject({ name, description }) {
      const base = slug(name)
      let id = base
      for (let n = 2; this.projects.some(p => p.id === id); n++) id = `${base}-${n}`
      const project = {
        id,
        name,
        domain: '',
        scope: 'mine',
        team: '',
        description: description || '',
        risk: null,
        stage: 'draft',
        icon: 'pi pi-folder',
        hue: 'blue',
        updatedAt: new Date().toISOString(),
        memberIds: [1],
        versions: [{ label: 'v1', state: 'draft' }],
        fresh: true,
      }
      this.projects.unshift(project)
      return project
    },

    updateProject(id, patch) {
      const project = this.projectById(id)
      if (project) Object.assign(project, patch, { updatedAt: new Date().toISOString() })
      return project
    },
  },
})
