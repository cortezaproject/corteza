import { Apply, HumanID, ISO8601Date, NoID } from '../../cast'
import { IsOf } from '../../guards'

interface PartialApplication extends Partial<
  Omit<Application, 'createdAt' | 'updatedAt' | 'deletedAt' | 'lastUsedAt'>
> {
  createdAt?: string | number | Date
  updatedAt?: string | number | Date
  deletedAt?: string | number | Date
}

interface Meta {
  description: string
  /** Preset icon and palette colour of its tile; empty takes its kind's. */
  icon?: string
  color?: string
}

interface Unify {
  name: string
  listed: boolean
  url: string
  config: string
  iconID: string
  logoID: string
  // '' serves a shell section or a link; 'custom' serves the application's own
  // HTML source in the app view.
  kind?: string
  // The instance-wide home application; at most one holds it.
  home?: boolean
  // A custom application's source cap in KB; unset means the server default.
  sourceMaxSize?: number
  // The home page group: 'build', 'run' or 'administer'; '' is build.
  group?: string
}

// What is known about a custom application's source without loading it.
interface SourceMeta {
  hash?: string
  size: number
  namespace?: string
  modules?: string[]
  writes?: string[]
  deletes?: string[]
  automations?: string[]
  // When the viewer is asked before each: 'once' per open page (empty),
  // 'always', or 'never'.
  askWrites?: string
  askDeletes?: string
  askAutomations?: string
  // Whether the viewer is warned before a link opens another site: 'always'
  // (empty) or 'never'.
  askLinks?: string
  // Whether a link in the page opens when clicked; absent is off.
  links?: boolean
  updatedAt?: string
  updatedBy?: string
}

export class Application {
  public applicationID = undefined
  public name = ''
  public ownerID = NoID
  public enabled = false
  public weight?: number = 0

  public meta?: Meta = {
    description: '',
  }

  public unify?: Unify = {
    name: '',
    listed: false,
    url: '',
    config: '',
    iconID: NoID,
    logoID: NoID,
    kind: '',
    home: false,
  }

  public sourceMeta?: SourceMeta = { size: 0 }

  public labels: Record<string, string> = {}

  public canGrant: boolean = true
  public canAccessApplication: boolean = true
  public canUpdateApplication: boolean = true
  public canDeleteApplication: boolean = true
  public canManageSourceOnApplication: boolean = false
  public canManagePublicOnApplication: boolean = false
  public createdAt?: Date = undefined
  public updatedAt?: Date = undefined
  public deletedAt?: Date = undefined

  constructor(r?: PartialApplication) {
    this.apply(r)
  }

  apply(r?: PartialApplication): void {
    Apply(this, r, HumanID, 'applicationID', 'ownerID')
    Apply(this, r, String, 'name')
    Apply(this, r, ISO8601Date, 'createdAt', 'updatedAt', 'deletedAt')
    Apply(this, r, Number, 'weight')
    Apply(
      this,
      r,
      Boolean,
      'enabled',
      'canGrant',
      'canAccessApplication',
      'canUpdateApplication',
      'canDeleteApplication',
      'canManageSourceOnApplication',
      'canManagePublicOnApplication',
    )

    if (r && IsOf(r, 'labels')) {
      this.labels = { ...r.labels }
    }

    if (r && IsOf(r, 'meta')) {
      this.meta = { ...this.meta, ...r.meta }
    }

    if (r && IsOf(r, 'unify')) {
      this.unify = { ...this.unify, ...r.unify }
    }

    if (r && IsOf(r, 'sourceMeta')) {
      this.sourceMeta = { size: 0, ...r.sourceMeta }
    }
  }

  /**
   * Returns resource ID
   */
  get resourceID(): string {
    return `${this.resourceType}:${this.applicationID}`
  }

  /**
   * Resource type
   */
  get resourceType(): string {
    return 'system:application'
  }

  clone(): Application {
    return new Application(JSON.parse(JSON.stringify(this)))
  }
}
