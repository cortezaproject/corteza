import { Apply, HumanID, ISO8601Date, NoID } from '../../cast'
import { IsOf } from '../../guards'
import type { IconDef } from './icon'
import type { Typed } from './values'

/**
 * NgAutomation metadata interface
 */
interface NgAutomationMeta {
  short: string
  description?: string
  icon?: IconDef | string
  /** Palette hue of the TAQ's tile; empty takes its concern's. */
  color?: string
}

/**
 * Expression for step arguments/results (matches backend Expr type)
 */
export interface Expr {
  argumentName?: string
  target?: string
  type: string
  value?: string | number | boolean | object | null
  expr?: string // Expression string for dynamic values
  scope?: string // Handle of the step whose output to reference (e.g., "step_1")
  source?: string // Result name from that step (e.g., "response")
}

/**
 * Typed constraint value matching backend NgTriggerConstraintValue
 */
export interface ConstraintValue {
  '@type': string
  '@value': string
}

/**
 * Trigger constraint for filtering events
 * Matches backend NgTriggerConstraint
 */
export interface TriggerConstraint {
  name: string
  op: string
  values: ConstraintValue[]
}

/**
 * Declared input parameter for the agent trigger.
 * Matches backend NgAutomationTriggerParam.
 */
export interface NgAutomationTriggerParam {
  name: string
  type: string
  required?: boolean
  description?: string
}

/**
 * NgAutomationTrigger - defines what initiates an automation
 * Aligned with backend JSON structure
 */
export interface NgAutomationTrigger {
  triggerID: string
  handle?: string // Human-readable identifier (e.g., trigger_1)
  enabled: boolean
  resourceType: string
  eventType: string
  constraints?: TriggerConstraint[]
  input?: Record<string, unknown>
  // Agent trigger only: declared params the caller must supply.
  inputSchema?: NgAutomationTriggerParam[]
  meta?: { short?: string; description?: string; icon?: IconDef | string }
  createdAt?: string
  updatedAt?: string
  deletedAt?: string
}

/**
 * NgAutomationStep - defines an action in the automation flow
 * Aligned with backend JSON structure
 */
export interface NgAutomationStep {
  stepID: string
  handle?: string // Human-readable identifier (e.g., step_1)
  kind: string // Function kind: 'function', 'iterator', 'gateway', etc.
  ref: string // Function reference
  meta?: { short?: string; description?: string; icon?: IconDef | string }
  arguments?: Expr[]
  results?: Expr[]
}

/**
 * NgAutomationPath - defines connections between steps
 * Aligned with backend JSON structure (uses IDs)
 */
export interface NgAutomationPath {
  parentID: string // Source step ID
  childID: string // Target step ID
  handle?: string // Human-readable identifier (e.g., path_1_2)
  condition?: Record<string, unknown> // ASTNode condition for gateway paths
  meta?: { short?: string; description?: string }
}

/**
 * What an issue is about: a step, trigger or path, named by the parameters of its type
 */
export interface TAQIssueDetail {
  type: string
  parameters?: Record<string, unknown>
  details?: TAQIssueDetail[]
}

/**
 * TAQ issue interface
 */
export interface TAQIssue {
  code?: string
  message: string
  severity?: 'warning' | 'error'
  details?: TAQIssueDetail[]
}

export type TAQIssueSet = TAQIssue[]

/**
 * Partial NgAutomation interface for constructor/apply
 */
type PartialNgAutomation = Partial<
  Omit<NgAutomation, 'createdAt' | 'updatedAt' | 'deletedAt' | 'meta'>
> & {
  automationID?: string
  meta?: Partial<NgAutomationMeta>
  createdAt?: string | number | Date
  updatedAt?: string | number | Date
  deletedAt?: string | number | Date
  triggers?: NgAutomationTrigger[]
  steps?: NgAutomationStep[]
  paths?: NgAutomationPath[]
}

/**
 * NgAutomation (Next-Gen Automation) class
 *
 * Represents a workflow automation definition with triggers, steps, and paths.
 * Internal naming follows backend convention; TAQ is kept as user-facing alias.
 */
export class NgAutomation {
  public automationID = NoID
  public projectID = NoID
  public handle = ''
  public labels: Record<string, string> = {}
  public meta: NgAutomationMeta = { short: '' }
  public enabled = true

  public triggers: NgAutomationTrigger[] = []
  public steps: NgAutomationStep[] = []
  public paths: NgAutomationPath[] = []

  // How much time to keep completed sessions (in seconds)
  public keepSessions = 0

  // Initial input scope
  public scope: Typed | null = null

  // Collection of issues from the last parse
  public issues: TAQIssueSet = []

  public runAs = NoID

  public ownedBy = NoID
  public createdAt?: Date = undefined
  public createdBy = NoID
  public updatedAt?: Date = undefined
  public updatedBy = NoID
  public deletedAt?: Date = undefined
  public deletedBy = NoID

  public canGrant = false
  public canUpdateNgAutomation = false
  public canDeleteNgAutomation = false
  public canUndeleteNgAutomation = false
  public canExecuteNgAutomation = false
  public canManageNgAutomationExecutions = false
  public canExportNgAutomation = false

  constructor(t?: PartialNgAutomation) {
    this.apply(t)
  }

  apply(t?: PartialNgAutomation): void {
    if (IsOf(t, 'automationID')) {
      Apply(this, t, HumanID, 'automationID')
    }

    Apply(this, t, String, 'handle')

    Apply(this, t, Boolean, 'enabled')
    Apply(this, t, Number, 'keepSessions')

    Apply(this, t, ISO8601Date, 'createdAt', 'updatedAt', 'deletedAt')
    Apply(this, t, HumanID, 'projectID', 'runAs', 'ownedBy', 'createdBy', 'updatedBy', 'deletedBy')

    Apply(
      this,
      t,
      Boolean,
      'canGrant',
      'canUpdateNgAutomation',
      'canDeleteNgAutomation',
      'canUndeleteNgAutomation',
      'canExecuteNgAutomation',
      'canManageNgAutomationExecutions',
      'canExportNgAutomation',
    )

    if (IsOf(t, 'meta')) {
      this.meta = { short: '', ...t.meta }
    }

    if (IsOf(t, 'labels')) {
      this.labels = { ...t.labels }
    }

    if (IsOf(t, 'triggers')) {
      this.triggers = JSON.parse(JSON.stringify(t.triggers || []))
    }

    if (IsOf(t, 'steps')) {
      this.steps = JSON.parse(JSON.stringify(t.steps || []))
    }

    if (IsOf(t, 'paths')) {
      this.paths = JSON.parse(JSON.stringify(t.paths || []))
    }

    if (IsOf(t, 'scope')) {
      this.scope = t.scope ? { ...t.scope } : null
    }

    if (IsOf(t, 'issues')) {
      this.issues = [...(t.issues || [])]
    }
  }

  /**
   * Returns resource ID
   */
  get resourceID(): string {
    return `${this.resourceType}:${this.automationID}`
  }

  /**
   * Resource type
   */
  get resourceType(): string {
    return 'automation:ng-automation'
  }

  /**
   * Clone the NgAutomation instance
   */
  clone(): NgAutomation {
    return new NgAutomation(this)
  }

  /**
   * Serialize to backend format for API calls
   */
  toJSON(): Record<string, unknown> {
    return {
      automationID: this.automationID,
      projectID: this.projectID,
      handle: this.handle,
      labels: this.labels,
      meta: this.meta,
      enabled: this.enabled,
      triggers: this.triggers,
      steps: this.steps,
      paths: this.paths,
      keepSessions: this.keepSessions,
      scope: this.scope,
      runAs: this.runAs,
      ownedBy: this.ownedBy,
    }
  }
}

/**
 * TAQ is kept as a user-facing alias for NgAutomation
 */
export { NgAutomation as TAQ }
