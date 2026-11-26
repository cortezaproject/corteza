import { Apply, HumanID, ISO8601Date, NoID } from '../../cast'
import { IsOf } from '../../guards'

/** Who Home's Ask and the Assistant with its drawer offer the agent to. */
export interface AgentOffer {
  everyone: boolean
  roles: string[]
  users: string[]
  /** The places the agent is left out of ("home", "assistant"); absent is both. */
  notIn?: string[]
}

interface AgentMeta {
  short: string
  description: string
  offer: AgentOffer
  /** Preset icon class and palette hue of the agent's tile; empty takes its kind's. */
  icon?: string
  color?: string
  /** Its chat does not show the model's thinking. */
  hideReasoning?: boolean
  /** Its chat does not show the tools it calls. */
  hideToolUsage?: boolean
}

interface AgentBehaviorKnowledgeBase {
  id: string
  [key: string]: unknown
}

// Instructions @Human adds to every agent's prompt. A rule left out is on; only
// an explicit false turns it off.
interface AgentBehaviorPlatformRules {
  grounding?: boolean
  citations?: boolean
  confirmDeletes?: boolean
}

interface AgentBehavior {
  systemPrompt: string
  // Lines added to the prompt that the agent is told to follow.
  rules: string[]
  platformRules: AgentBehaviorPlatformRules
  knowledgeBases: AgentBehaviorKnowledgeBase[]
}

interface AgentExecutionModel {
  llmProviderID: string
  model: string
  temperature: number | null
}

interface AgentExecutionLimits {
  maxIterations: number
  // Cumulative cost-weighted tokens one conversation may spend; 0 is unlimited.
  budget: number
  outputTokens: number
  timeout: string
  softLimitRatio: number
}

interface AgentExecution {
  model: AgentExecutionModel
  limits: AgentExecutionLimits
}

interface AgentAccessAllow {
  namespaceID: string
  moduleIDs: string[]
}

interface AgentAccessTool {
  // A grant names one tool, or a whole group capped by risk. Never both.
  // `taq_<id>` and `workflow_<id>` name the tool that runs that one TAQ or
  // workflow; no group covers them.
  name: string
  group?: string
  maxRisk?: string
  // How an allowed call is treated: 'always' runs it, 'ask' puts it to the
  // user first, 'deny' refuses it. Empty follows the tool's own risk.
  permission?: string
  description: string
  allow: AgentAccessAllow[] | null
  context?: {
    defaults?: Record<string, unknown>
    // Arguments fixed for every call; the model cannot set them.
    overrides?: Record<string, unknown>
  }
}

// One thing that keeps an agent from running, as the server reads it: code
// says what, and provider, model or namespaceID what it is about.
export interface AgentProblem {
  code: string
  provider?: string
  model?: string
  namespaceID?: string
}

interface AgentAccess {
  tools: AgentAccessTool[]
  // The agent's own scope. It bounds every tool however that tool was granted,
  // including the ones an agent with no tools inherits from its invoker.
  allow: AgentAccessAllow[]
}

interface PartialAgent extends Partial<Omit<Agent, 'createdAt' | 'updatedAt' | 'deletedAt'>> {
  createdAt?: string | number | Date
  updatedAt?: string | number | Date
  deletedAt?: string | number | Date
}

export class Agent {
  public agentID = NoID
  // The project the agent belongs to; NoID for a standalone agent.
  public projectID = NoID
  public handle = ''
  public status = 'active'
  public revision = 0
  public labels: Record<string, string> = {}

  public meta: AgentMeta = {
    short: '',
    description: '',
    offer: { everyone: false, roles: [], users: [] },
  }

  public behavior: AgentBehavior = {
    systemPrompt: '',
    rules: [],
    platformRules: {},
    knowledgeBases: [],
  }

  public execution: AgentExecution = {
    model: {
      llmProviderID: NoID,
      model: '',
      temperature: null,
    },
    limits: {
      maxIterations: 25,
      budget: 500000,
      outputTokens: 0,
      timeout: '5m',
      softLimitRatio: 0.8,
    },
  }

  public access: AgentAccess = {
    tools: [],
    allow: [],
  }

  public createdAt?: Date = undefined
  public updatedAt?: Date = undefined
  public deletedAt?: Date = undefined

  public createdBy = NoID
  public updatedBy = NoID
  public deletedBy = NoID

  public canGrant = false
  public canRunAgent = false
  public canUpdateAgent = false
  public canDeleteAgent = false

  // What keeps the agent from running; read only, never saved.
  public problems: AgentProblem[] = []

  constructor(o?: PartialAgent) {
    this.apply(o)
  }

  apply(o?: PartialAgent): void {
    Apply(this, o, HumanID, 'agentID', 'projectID', 'createdBy', 'updatedBy', 'deletedBy')
    Apply(this, o, ISO8601Date, 'createdAt', 'updatedAt', 'deletedAt')
    Apply(this, o, String, 'handle', 'status')
    Apply(this, o, Number, 'revision')
    Apply(this, o, Boolean, 'canGrant', 'canRunAgent', 'canUpdateAgent', 'canDeleteAgent')

    if (IsOf(o, 'problems')) {
      this.problems = Array.isArray(o.problems) ? o.problems.map(p => ({ ...p })) : []
    }

    if (IsOf(o, 'labels')) {
      this.labels = { ...o.labels }
    }

    if (IsOf(o, 'meta')) {
      this.meta = {
        ...this.meta,
        ...o.meta,
        offer: {
          everyone: !!o.meta?.offer?.everyone,
          roles: Array.isArray(o.meta?.offer?.roles) ? o.meta.offer.roles : [],
          users: Array.isArray(o.meta?.offer?.users) ? o.meta.offer.users : [],
          ...(Array.isArray(o.meta?.offer?.notIn) && o.meta.offer.notIn.length
            ? { notIn: o.meta.offer.notIn }
            : {}),
        },
      }
    }

    if (IsOf(o, 'behavior')) {
      this.behavior = {
        ...this.behavior,
        ...o.behavior,
        rules: Array.isArray(o.behavior?.rules) ? o.behavior.rules : this.behavior.rules,
        platformRules: { ...(o.behavior?.platformRules || {}) },
        knowledgeBases: Array.isArray(o.behavior?.knowledgeBases)
          ? o.behavior.knowledgeBases
          : this.behavior.knowledgeBases,
      }
    }

    if (IsOf(o, 'execution')) {
      const m = o.execution?.model || {}
      this.execution = {
        model: {
          ...this.execution.model,
          ...m,
          temperature:
            'temperature' in m
              ? m.temperature
              : this.agentID
                ? null
                : this.execution.model.temperature,
        },
        limits: { ...this.execution.limits, ...(o.execution?.limits || {}) },
      }
    }

    if (IsOf(o, 'access')) {
      this.access = {
        tools: Array.isArray(o.access?.tools) ? o.access.tools : this.access.tools,
        allow: Array.isArray(o.access?.allow) ? o.access.allow : this.access.allow,
      }
    }
  }

  clone(): Agent {
    return new Agent(JSON.parse(JSON.stringify(this)))
  }
}
