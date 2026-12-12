import { reactive, ref } from 'vue'

// The instance facts the setup steps are read from, each loaded only for
// someone allowed to act on it, and left undefined when it cannot be read.
export function useInstanceSetup({ $SystemAPI, can }) {
  const instance = reactive({})
  const loaded = ref(false)

  const count = r => (r?.set || []).length

  async function load() {
    const tasks = []

    if (can('llm-provider.create')) {
      tasks.push(
        $SystemAPI.llmProviderList({ status: 'active', limit: 1 }).then(r => {
          instance.aiProviders = count(r)
        }),
      )
    }

    if (can('settings.manage')) {
      tasks.push(
        $SystemAPI.settingsList({}).then(r => {
          const set = Array.isArray(r) ? r : r?.set || []
          const value = name => set.find(s => s.name === name)?.value
          instance.smtp = !!value('smtp.servers')?.[0]?.host
          // Never stored reads as the server's default, which is off.
          instance.passwordSignIn = value('auth.internal.enabled') === true
          // Never stored reads as the server's default, which is closed.
          instance.signupOpen = value('auth.internal.signup.enabled') === true
          // An administrator chose to keep sign-up open.
          instance.signupDecided = value('auth.internal.signup.decided') === true
        }),
      )
    }

    if (can('user.create')) {
      tasks.push(
        $SystemAPI.userList({ limit: 2 }).then(r => {
          instance.users = count(r)
        }),
      )
    }

    if (can('project.create')) {
      tasks.push(
        $SystemAPI.projectList({ limit: 1, headsOnly: true }).then(r => {
          instance.projects = count(r)
        }),
      )
    }

    await Promise.allSettled(tasks)
    loaded.value = true
  }

  return { instance, loaded, load }
}
