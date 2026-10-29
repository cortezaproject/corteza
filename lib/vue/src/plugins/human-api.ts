import { apiClients } from '@planetcrust/human-js'
import type { AxiosError, AxiosInstance, InternalAxiosRequestConfig } from 'axios'
import type { App } from 'vue'

interface Options {
  baseURL?: string
  accessTokenFn?: () => string | undefined
  refreshFn?: () => Promise<boolean>
}

type Retried = InternalAxiosRequestConfig & { retriedWithNewToken?: boolean }

/**
 * Makes a client take a new access token once when the server refuses the
 * one a request carried, and send that request again. A publish revokes the
 * tokens of the retired version's role members; the refresh carries the roles
 * they hold now.
 */
export function retryOn401<T extends { api: () => AxiosInstance }>(
  client: T,
  accessTokenFn: () => string | undefined,
  refresh: () => Promise<boolean>,
): T {
  const api = client.api.bind(client)

  client.api = () => {
    const instance = api()
    instance.interceptors.response.use(undefined, async (error: AxiosError) => {
      const cfg = error.config as Retried | undefined
      if (error.response?.status !== 401 || !cfg || cfg.retriedWithNewToken) {
        throw error
      }
      if (!(await refresh())) {
        throw error
      }

      const token = accessTokenFn()
      cfg.retriedWithNewToken = true
      cfg.headers.set('Authorization', token ? `Bearer ${token}` : undefined)
      return instance.request(cfg)
    })
    return instance
  }

  return client
}

const getBaseURL = (service: string, opt: Options = {}) => {
  if (opt.baseURL) {
    return opt.baseURL
  } else {
    // @ts-ignore
    if (!window.HumanAPI) {
      throw new Error('config.js missing or window.HumanAPI not set')
    }

    // @ts-ignore
    return `${window.HumanAPI}/${service}`
  }
}

const getAccessTokenFn = (app: App, opt: Options = {}) => {
  if (opt.accessTokenFn) {
    return opt.accessTokenFn
  }

  return app.config.globalProperties.$Auth.accessTokenFn
}

const getRefreshFn = (app: App, opt: Options = {}) => {
  if (opt.refreshFn) {
    return opt.refreshFn
  }

  const auth = app.config.globalProperties.$Auth
  return (): Promise<boolean> => (auth?.refresh ? auth.refresh() : Promise.resolve(false))
}

const getOptions = (service: string, app: App, opt: Options = {}) => {
  return {
    baseURL: getBaseURL(service, opt),
    accessTokenFn: getAccessTokenFn(app, opt),
  }
}

const withRetry = <T extends { api: () => AxiosInstance }>(
  client: T,
  app: App,
  opt: Options = {},
): T => retryOn401(client, getAccessTokenFn(app, opt), getRefreshFn(app, opt))

export const SystemAPIPlugin = {
  install(app: App, opt: Options) {
    const SystemAPI = withRetry(new apiClients.System(getOptions('system', app, opt)), app, opt)
    app.config.globalProperties.$SystemAPI = SystemAPI
    app.provide('$SystemAPI', SystemAPI)
  },
}

export const ComposeAPIPlugin = {
  install(app: App, opt: Options) {
    const ComposeAPI = withRetry(new apiClients.Compose(getOptions('compose', app, opt)), app, opt)
    app.config.globalProperties.$ComposeAPI = ComposeAPI
    app.provide('$ComposeAPI', ComposeAPI)
  },
}

export const AutomationAPIPlugin = {
  install(app: App, opt: Options) {
    const AutomationAPI = withRetry(
      new apiClients.Automation(getOptions('automation', app, opt)),
      app,
      opt,
    )
    app.config.globalProperties.$AutomationAPI = AutomationAPI
    app.provide('$AutomationAPI', AutomationAPI)
  },
}

export const FederationAPIPlugin = {
  install(app: App, opt: Options) {
    const FederationAPI = withRetry(
      new apiClients.Federation(getOptions('federation', app, opt)),
      app,
      opt,
    )
    app.config.globalProperties.$FederationAPI = FederationAPI
    app.provide('$FederationAPI', FederationAPI)
  },
}

export const DiscoveryAPIPlugin = {
  install(app: App, opt: Options) {
    const baseURL =
      opt?.baseURL ??
      (window as unknown as Record<string, string>).HumanDiscoveryAPI ??
      'http://localhost:3200/'
    const DiscoveryAPI = withRetry(
      new apiClients.Discovery({
        baseURL,
        accessTokenFn: getAccessTokenFn(app, opt),
      }),
      app,
      opt,
    )
    app.config.globalProperties.$DiscoveryAPI = DiscoveryAPI
    app.provide('$DiscoveryAPI', DiscoveryAPI)
  },
}
