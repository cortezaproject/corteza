// This is a generated file.
// See README.md file for update instructions

import axios, { AxiosInstance, AxiosRequestConfig, AxiosResponse } from 'axios'

interface KV {
  [header: string]: unknown
}

interface Headers {
  [header: string]: string
}

interface Ctor {
  baseURL?: string
  accessTokenFn?: () => string | undefined
  headers?: Headers
}

interface HumanErrorDetail {
  kind?: string
  message?: string
  meta?: { [key: string]: unknown }
}

interface HumanError {
  message?: string
  details?: HumanErrorDetail[]
  meta?: { type?: string; [key: string]: unknown }
}

// `type` is the error's stable name ("staleData", "notFound"), the one part
// of the server's meta that survives production masking; the message is
// translated and may be reworded.
export interface HumanApiError extends Error {
  details?: HumanErrorDetail[]
  type?: string
}

interface HumanResponse {
  error?: string | HumanError
  response?: unknown
}

// The API reports failure in the body of a 200, as either a bare string or an
// { message } object. Both reach callers as an Error so that a catch block can
// read .message and stringify to something a user can act on.
//
// `details` rides along where the API sends it: record validation reports one
// entry per issue, each naming the field it belongs to, and the summary message
// on its own ("2 issue(s) found") says nothing a caller can place or act on.
function stdResolve(response: AxiosResponse<HumanResponse>): KV | Promise<never> {
  if (response.data.error) {
    const err = response.data.error
    if (typeof err === 'string') {
      return Promise.reject(new Error(err))
    }

    const out: HumanApiError = new Error(err.message || 'unknown error')
    if (Array.isArray(err.details) && err.details.length > 0) {
      out.details = err.details
    }
    if (typeof err.meta?.type === 'string' && err.meta.type) {
      out.type = err.meta.type
    }

    return Promise.reject(out)
  } else if (response.data.response) {
    return response.data.response as KV
  } else {
    return response.data as KV
  }
}

export default class Automation {
  protected baseURL?: string
  protected accessTokenFn?: () => string | undefined
  protected headers: Headers = {}

  constructor({ baseURL, headers, accessTokenFn }: Ctor) {
    this.baseURL = baseURL
    this.accessTokenFn = accessTokenFn
    this.headers = {
      /**
       * All we send is JSON
       */
      'Content-Type': 'application/json',
    }

    this.setHeaders(headers)
  }

  setAccessTokenFn(fn: () => string | undefined): Automation {
    this.accessTokenFn = fn
    return this
  }

  setHeaders(headers?: Headers): Automation {
    if (typeof headers === 'object') {
      this.headers = headers
    }

    return this
  }

  setHeader(name: string, value: string | undefined): Automation {
    if (value === undefined) {
      delete this.headers[name]
    } else {
      this.headers[name] = value
    }

    return this
  }

  api(): AxiosInstance {
    const headers = { ...this.headers }
    const accessToken = this.accessTokenFn ? this.accessTokenFn() : undefined
    if (accessToken) {
      headers.Authorization = 'Bearer ' + accessToken
    }

    return axios.create({
      withCredentials: true,
      baseURL: this.baseURL,
      headers,
    })
  }

  // List workflows
  async workflowList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      workflowID,
      projectID,
      query,
      deleted,
      disabled,
      subWorkflow,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.workflowListEndpoint(),
    }
    cfg.params = {
      workflowID,
      projectID,
      query,
      deleted,
      disabled,
      subWorkflow,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowListEndpoint(): string {
    return '/workflows/'
  }

  // Create workflow
  async workflowCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      handle,
      projectID,
      labels,
      meta,
      enabled,
      keepSessions,
      scope,
      steps,
      paths,
      runAs,
      ownedBy,
    } = (a as KV) || {}
    if (!runAs) {
      throw Error('field runAs is empty')
    }
    if (!ownedBy) {
      throw Error('field ownedBy is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.workflowCreateEndpoint(),
    }
    cfg.data = {
      handle,
      projectID,
      labels,
      meta,
      enabled,
      keepSessions,
      scope,
      steps,
      paths,
      runAs,
      ownedBy,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowCreateEndpoint(): string {
    return '/workflows/'
  }

  // Update triger details
  async workflowUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      workflowID,
      handle,
      labels,
      meta,
      enabled,
      keepSessions,
      scope,
      steps,
      paths,
      runAs,
      ownedBy,
      updatedAt,
    } = (a as KV) || {}
    if (!workflowID) {
      throw Error('field workflowID is empty')
    }
    if (!runAs) {
      throw Error('field runAs is empty')
    }
    if (!ownedBy) {
      throw Error('field ownedBy is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.workflowUpdateEndpoint({
        workflowID,
      }),
    }
    cfg.data = {
      handle,
      labels,
      meta,
      enabled,
      keepSessions,
      scope,
      steps,
      paths,
      runAs,
      ownedBy,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowUpdateEndpoint(a: KV): string {
    const { workflowID } = a || {}
    return `/workflows/${workflowID}`
  }

  // Read workflow details
  async workflowRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { workflowID } = (a as KV) || {}
    if (!workflowID) {
      throw Error('field workflowID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.workflowReadEndpoint({
        workflowID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowReadEndpoint(a: KV): string {
    const { workflowID } = a || {}
    return `/workflows/${workflowID}`
  }

  // Remove workflow
  async workflowDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { workflowID } = (a as KV) || {}
    if (!workflowID) {
      throw Error('field workflowID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.workflowDeleteEndpoint({
        workflowID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowDeleteEndpoint(a: KV): string {
    const { workflowID } = a || {}
    return `/workflows/${workflowID}`
  }

  // Undelete workflow
  async workflowUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { workflowID } = (a as KV) || {}
    if (!workflowID) {
      throw Error('field workflowID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.workflowUndeleteEndpoint({
        workflowID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowUndeleteEndpoint(a: KV): string {
    const { workflowID } = a || {}
    return `/workflows/${workflowID}/undelete`
  }

  // Test workflow details
  async workflowTest(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { workflowID, scope, runAs } = (a as KV) || {}
    if (!workflowID) {
      throw Error('field workflowID is empty')
    }
    if (!runAs) {
      throw Error('field runAs is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.workflowTestEndpoint({
        workflowID,
      }),
    }
    cfg.data = {
      scope,
      runAs,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowTestCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowTest(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowTestEndpoint(a: KV): string {
    const { workflowID } = a || {}
    return `/workflows/${workflowID}/test`
  }

  // Executes workflow on a specific step (must be orphan step and connected to &#x27;onManual&#x27; trigger)
  async workflowExec(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { workflowID, stepID, input, trace, wait, async } = (a as KV) || {}
    if (!workflowID) {
      throw Error('field workflowID is empty')
    }
    if (!stepID) {
      throw Error('field stepID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.workflowExecEndpoint({
        workflowID,
      }),
    }
    cfg.data = {
      stepID,
      input,
      trace,
      wait,
      async,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowExecCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowExec(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowExecEndpoint(a: KV): string {
    const { workflowID } = a || {}
    return `/workflows/${workflowID}/exec`
  }

  // Export workflows with their triggers as a YAML file; module and namespace IDs travel as handles
  async workflowExport(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { filename, workflowID } = (a as KV) || {}
    if (!filename) {
      throw Error('field filename is empty')
    }
    if (!workflowID) {
      throw Error('field workflowID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.workflowExportEndpoint({
        filename,
      }),
    }
    cfg.params = {
      workflowID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowExportCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowExport(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowExportEndpoint(a: KV): string {
    const { filename } = a || {}
    return `/workflows/export/${filename}.yaml`
  }

  // Report what a workflow file holds and what this instance already has, without importing
  async workflowImportCheck(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { upload } = (a as KV) || {}
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.workflowImportCheckEndpoint(),
    }
    cfg.data = {
      upload,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowImportCheckCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowImportCheck(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowImportCheckEndpoint(): string {
    return '/workflows/import/check'
  }

  // Import a workflow file in one transaction
  async workflowImportRun(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { upload, modes, allowUnresolved } = (a as KV) || {}
    if (!upload) {
      throw Error('field upload is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.workflowImportRunEndpoint(),
    }
    cfg.data = {
      upload,
      modes,
      allowUnresolved,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  workflowImportRunCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.workflowImportRun(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  workflowImportRunEndpoint(): string {
    return '/workflows/import/run'
  }

  // List triggers
  async triggerList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      triggerID,
      projectID,
      workflowID,
      deleted,
      disabled,
      eventType,
      resourceType,
      query,
      labels,
      limit,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.triggerListEndpoint(),
    }
    cfg.params = {
      triggerID,
      projectID,
      workflowID,
      deleted,
      disabled,
      eventType,
      resourceType,
      query,
      labels,
      limit,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  triggerListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.triggerList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  triggerListEndpoint(): string {
    return '/triggers/'
  }

  // Create trigger
  async triggerCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      eventType,
      resourceType,
      enabled,
      workflowID,
      workflowStepID,
      input,
      labels,
      meta,
      constraints,
      ownedBy,
    } = (a as KV) || {}
    if (!eventType) {
      throw Error('field eventType is empty')
    }
    if (!resourceType) {
      throw Error('field resourceType is empty')
    }
    if (!workflowID) {
      throw Error('field workflowID is empty')
    }
    if (!workflowStepID) {
      throw Error('field workflowStepID is empty')
    }
    if (!ownedBy) {
      throw Error('field ownedBy is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.triggerCreateEndpoint(),
    }
    cfg.data = {
      eventType,
      resourceType,
      enabled,
      workflowID,
      workflowStepID,
      input,
      labels,
      meta,
      constraints,
      ownedBy,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  triggerCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.triggerCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  triggerCreateEndpoint(): string {
    return '/triggers/'
  }

  // Update trigger details
  async triggerUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      triggerID,
      eventType,
      resourceType,
      enabled,
      workflowID,
      workflowStepID,
      input,
      labels,
      meta,
      constraints,
      ownedBy,
      updatedAt,
    } = (a as KV) || {}
    if (!triggerID) {
      throw Error('field triggerID is empty')
    }
    if (!eventType) {
      throw Error('field eventType is empty')
    }
    if (!resourceType) {
      throw Error('field resourceType is empty')
    }
    if (!workflowID) {
      throw Error('field workflowID is empty')
    }
    if (!workflowStepID) {
      throw Error('field workflowStepID is empty')
    }
    if (!ownedBy) {
      throw Error('field ownedBy is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.triggerUpdateEndpoint({
        triggerID,
      }),
    }
    cfg.data = {
      eventType,
      resourceType,
      enabled,
      workflowID,
      workflowStepID,
      input,
      labels,
      meta,
      constraints,
      ownedBy,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  triggerUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.triggerUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  triggerUpdateEndpoint(a: KV): string {
    const { triggerID } = a || {}
    return `/triggers/${triggerID}`
  }

  // Read trigger details
  async triggerRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { triggerID } = (a as KV) || {}
    if (!triggerID) {
      throw Error('field triggerID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.triggerReadEndpoint({
        triggerID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  triggerReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.triggerRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  triggerReadEndpoint(a: KV): string {
    const { triggerID } = a || {}
    return `/triggers/${triggerID}`
  }

  // Remove trigger
  async triggerDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { triggerID } = (a as KV) || {}
    if (!triggerID) {
      throw Error('field triggerID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.triggerDeleteEndpoint({
        triggerID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  triggerDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.triggerDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  triggerDeleteEndpoint(a: KV): string {
    const { triggerID } = a || {}
    return `/triggers/${triggerID}`
  }

  // Undelete trigger
  async triggerUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { triggerID } = (a as KV) || {}
    if (!triggerID) {
      throw Error('field triggerID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.triggerUndeleteEndpoint({
        triggerID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  triggerUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.triggerUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  triggerUndeleteEndpoint(a: KV): string {
    const { triggerID } = a || {}
    return `/triggers/${triggerID}/undelete`
  }

  // List sessions
  async sessionList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      sessionID,
      workflowID,
      createdBy,
      completed,
      status,
      eventType,
      resourceType,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.sessionListEndpoint(),
    }
    cfg.params = {
      sessionID,
      workflowID,
      createdBy,
      completed,
      status,
      eventType,
      resourceType,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  sessionListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.sessionList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  sessionListEndpoint(): string {
    return '/sessions/'
  }

  // Read session details
  async sessionRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.sessionReadEndpoint({
        sessionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  sessionReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.sessionRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  sessionReadEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/sessions/${sessionID}`
  }

  // Cancel session
  async sessionCancel(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.sessionCancelEndpoint({
        sessionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  sessionCancelCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.sessionCancel(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  sessionCancelEndpoint(a: KV): string {
    const { sessionID } = a || {}
    return `/sessions/${sessionID}/cancel`
  }

  // Returns pending prompts from all sessions
  async sessionListPrompts(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.sessionListPromptsEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  sessionListPromptsCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.sessionListPrompts(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  sessionListPromptsEndpoint(): string {
    return '/sessions/prompts'
  }

  // Resume session
  async sessionResumeState(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { sessionID, stateID, input } = (a as KV) || {}
    if (!sessionID) {
      throw Error('field sessionID is empty')
    }
    if (!stateID) {
      throw Error('field stateID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.sessionResumeStateEndpoint({
        sessionID,
        stateID,
      }),
    }
    cfg.data = {
      input,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  sessionResumeStateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.sessionResumeState(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  sessionResumeStateEndpoint(a: KV): string {
    const { sessionID, stateID } = a || {}
    return `/sessions/${sessionID}/state/${stateID}`
  }

  // List runs of TAQs and workflows, newest first
  async runList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { kind, script, status, automationID, limit, incTotal, pageCursor } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.runListEndpoint(),
    }
    cfg.params = {
      kind,
      script,
      status,
      automationID,
      limit,
      incTotal,
      pageCursor,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  runListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.runList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  runListEndpoint(): string {
    return '/runs/'
  }

  // Read one run of a TAQ or a workflow
  async runRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { runID } = (a as KV) || {}
    if (!runID) {
      throw Error('field runID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.runReadEndpoint({
        runID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  runReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.runRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  runReadEndpoint(a: KV): string {
    const { runID } = a || {}
    return `/runs/${runID}`
  }

  // Available workflow functions
  async functionList(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.functionListEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  functionListCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.functionList(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  functionListEndpoint(): string {
    return '/functions/'
  }

  // Available workflow types
  async typeList(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.typeListEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  typeListCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.typeList(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  typeListEndpoint(): string {
    return '/types/'
  }

  // Available workflow types
  async eventTypesList(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.eventTypesListEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  eventTypesListCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.eventTypesList(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  eventTypesListEndpoint(): string {
    return '/event-types/'
  }

  // Retrieve defined permissions
  async permissionsList(extra: AxiosRequestConfig = {}): Promise<KV> {
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.permissionsListEndpoint(),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsListCancellable(extra: AxiosRequestConfig = {}): {
    response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>
    cancel: () => void
  } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsList(options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsListEndpoint(): string {
    return '/permissions/'
  }

  // Effective rules for current user
  async permissionsEffective(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { resource } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.permissionsEffectiveEndpoint(),
    }
    cfg.params = {
      resource,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsEffectiveCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsEffective(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsEffectiveEndpoint(): string {
    return '/permissions/effective'
  }

  // Evaluate rules for given user/role combo
  async permissionsTrace(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { resource, userID, roleID, explain } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.permissionsTraceEndpoint(),
    }
    cfg.params = {
      resource,
      userID,
      roleID,
      explain,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsTraceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsTrace(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsTraceEndpoint(): string {
    return '/permissions/trace'
  }

  // Retrieve role permissions
  async permissionsRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, resource } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.permissionsReadEndpoint({
        roleID,
      }),
    }
    cfg.params = {
      resource,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsReadEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/permissions/${roleID}/rules`
  }

  // Remove all defined role permissions
  async permissionsDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.permissionsDeleteEndpoint({
        roleID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsDeleteEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/permissions/${roleID}/rules`
  }

  // Update permission settings
  async permissionsUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { roleID, rules } = (a as KV) || {}
    if (!roleID) {
      throw Error('field roleID is empty')
    }
    if (!rules) {
      throw Error('field rules is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'patch',
      url: this.permissionsUpdateEndpoint({
        roleID,
      }),
    }
    cfg.data = {
      rules,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  permissionsUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.permissionsUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  permissionsUpdateEndpoint(a: KV): string {
    const { roleID } = a || {}
    return `/permissions/${roleID}/rules`
  }

  // List functions
  async constructLibraryFunctions(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.constructLibraryFunctionsEndpoint(),
    }
    cfg.params = {
      projectID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  constructLibraryFunctionsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.constructLibraryFunctions(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  constructLibraryFunctionsEndpoint(): string {
    return '/construct-library/functions'
  }

  // List triggers
  async constructLibraryTriggers(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { projectID } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.constructLibraryTriggersEndpoint(),
    }
    cfg.params = {
      projectID,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  constructLibraryTriggersCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.constructLibraryTriggers(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  constructLibraryTriggersEndpoint(): string {
    return '/construct-library/triggers'
  }

  // List automations
  async ngAutomationList(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      automationID,
      projectID,
      query,
      deleted,
      disabled,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.ngAutomationListEndpoint(),
    }
    cfg.params = {
      automationID,
      projectID,
      query,
      deleted,
      disabled,
      labels,
      limit,
      incTotal,
      pageCursor,
      sort,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationListCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationList(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationListEndpoint(): string {
    return '/ng-automation/'
  }

  // Create automation
  async ngAutomationCreate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      handle,
      projectID,
      labels,
      meta,
      enabled,
      keepSessions,
      scope,
      triggers,
      steps,
      paths,
      runAs,
      ownedBy,
    } = (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.ngAutomationCreateEndpoint(),
    }
    cfg.data = {
      handle,
      projectID,
      labels,
      meta,
      enabled,
      keepSessions,
      scope,
      triggers,
      steps,
      paths,
      runAs,
      ownedBy,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationCreateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationCreate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationCreateEndpoint(): string {
    return '/ng-automation/'
  }

  // Update triger details
  async ngAutomationUpdate(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const {
      automationID,
      handle,
      labels,
      meta,
      enabled,
      keepSessions,
      scope,
      triggers,
      steps,
      paths,
      runAs,
      ownedBy,
      updatedAt,
    } = (a as KV) || {}
    if (!automationID) {
      throw Error('field automationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'put',
      url: this.ngAutomationUpdateEndpoint({
        automationID,
      }),
    }
    cfg.data = {
      handle,
      labels,
      meta,
      enabled,
      keepSessions,
      scope,
      triggers,
      steps,
      paths,
      runAs,
      ownedBy,
      updatedAt,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationUpdateCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationUpdate(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationUpdateEndpoint(a: KV): string {
    const { automationID } = a || {}
    return `/ng-automation/${automationID}`
  }

  // Read automation details
  async ngAutomationRead(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { automationID } = (a as KV) || {}
    if (!automationID) {
      throw Error('field automationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.ngAutomationReadEndpoint({
        automationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationReadCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationRead(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationReadEndpoint(a: KV): string {
    const { automationID } = a || {}
    return `/ng-automation/${automationID}`
  }

  // Remove automation
  async ngAutomationDelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { automationID } = (a as KV) || {}
    if (!automationID) {
      throw Error('field automationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'delete',
      url: this.ngAutomationDeleteEndpoint({
        automationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationDeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationDelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationDeleteEndpoint(a: KV): string {
    const { automationID } = a || {}
    return `/ng-automation/${automationID}`
  }

  // Undelete automation
  async ngAutomationUndelete(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { automationID } = (a as KV) || {}
    if (!automationID) {
      throw Error('field automationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.ngAutomationUndeleteEndpoint({
        automationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationUndeleteCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationUndelete(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationUndeleteEndpoint(a: KV): string {
    const { automationID } = a || {}
    return `/ng-automation/${automationID}/undelete`
  }

  // Test automation details
  async ngAutomationTest(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { automationID, scope, runAs } = (a as KV) || {}
    if (!automationID) {
      throw Error('field automationID is empty')
    }
    if (!runAs) {
      throw Error('field runAs is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.ngAutomationTestEndpoint({
        automationID,
      }),
    }
    cfg.data = {
      scope,
      runAs,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationTestCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationTest(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationTestEndpoint(a: KV): string {
    const { automationID } = a || {}
    return `/ng-automation/${automationID}/test`
  }

  // Test-run a Script step&#x27;s source as a dry run; saves, deletes and notifications only log what they would do
  async ngAutomationScriptTest(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { source, args, records, timeout, projectID } = (a as KV) || {}
    if (!source) {
      throw Error('field source is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.ngAutomationScriptTestEndpoint(),
    }
    cfg.data = {
      source,
      args,
      records,
      timeout,
      projectID,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationScriptTestCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationScriptTest(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationScriptTestEndpoint(): string {
    return '/ng-automation/script/test'
  }

  // Executes automation on a specific step (must be orphan step and connected to &#x27;onManual&#x27; trigger)
  async ngAutomationExec(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { automationID, input, entryPoint, trace, wait, async } = (a as KV) || {}
    if (!automationID) {
      throw Error('field automationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.ngAutomationExecEndpoint({
        automationID,
      }),
    }
    cfg.data = {
      input,
      entryPoint,
      trace,
      wait,
      async,
    }
    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationExecCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationExec(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationExecEndpoint(a: KV): string {
    const { automationID } = a || {}
    return `/ng-automation/${automationID}/exec`
  }

  // Get automation executions
  async ngAutomationExecutions(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { automationID } = (a as KV) || {}
    if (!automationID) {
      throw Error('field automationID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.ngAutomationExecutionsEndpoint({
        automationID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationExecutionsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationExecutions(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationExecutionsEndpoint(a: KV): string {
    const { automationID } = a || {}
    return `/ng-automation/${automationID}/executions`
  }

  // Get automation execution trace
  async ngAutomationExecutionTrace(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { automationID, executionID } = (a as KV) || {}
    if (!automationID) {
      throw Error('field automationID is empty')
    }
    if (!executionID) {
      throw Error('field executionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.ngAutomationExecutionTraceEndpoint({
        automationID,
        executionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationExecutionTraceCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationExecutionTrace(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationExecutionTraceEndpoint(a: KV): string {
    const { automationID, executionID } = a || {}
    return `/ng-automation/${automationID}/execution/${executionID}/trace`
  }

  // Stop a queued or running automation execution
  async ngAutomationStopExecution(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { automationID, executionID } = (a as KV) || {}
    if (!automationID) {
      throw Error('field automationID is empty')
    }
    if (!executionID) {
      throw Error('field executionID is empty')
    }
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'post',
      url: this.ngAutomationStopExecutionEndpoint({
        automationID,
        executionID,
      }),
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationStopExecutionCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationStopExecution(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationStopExecutionEndpoint(a: KV): string {
    const { automationID, executionID } = a || {}
    return `/ng-automation/${automationID}/execution/${executionID}/stop`
  }

  // List all ng automation execution sessions
  async ngAutomationAllExecutions(a: KV, extra: AxiosRequestConfig = {}): Promise<KV> {
    const { automationID, eventType, resourceType, status, limit, incTotal, pageCursor } =
      (a as KV) || {}
    const cfg: AxiosRequestConfig = {
      ...extra,
      method: 'get',
      url: this.ngAutomationAllExecutionsEndpoint(),
    }
    cfg.params = {
      automationID,
      eventType,
      resourceType,
      status,
      limit,
      incTotal,
      pageCursor,
    }

    return this.api()
      .request(cfg)
      .then(result => stdResolve(result))
  }

  ngAutomationAllExecutionsCancellable(
    a: KV,
    extra: AxiosRequestConfig = {},
  ): { response: (a: KV, extra?: AxiosRequestConfig) => Promise<KV>; cancel: () => void } {
    const cancelTokenSource = axios.CancelToken.source()
    const options = { ...extra, cancelToken: cancelTokenSource.token }

    return {
      response: () => this.ngAutomationAllExecutions(a, options),
      cancel: () => {
        cancelTokenSource.cancel()
      },
    }
  }

  ngAutomationAllExecutionsEndpoint(): string {
    return '/ng-automation/executions'
  }
}
