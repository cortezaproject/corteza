import { Apply, HumanID, ISO8601Date, NoID } from '../../cast'
import { IsOf } from '../../guards'

interface PartialTemplate extends Partial<
  Omit<Template, 'createdAt' | 'updatedAt' | 'deletedAt' | 'lastUsedAt'>
> {
  createdAt?: string | number | Date
  updatedAt?: string | number | Date
  deletedAt?: string | number | Date
  lastUsedAt?: string | number | Date
}

interface Meta {
  short?: string
  description?: string
  // Referenced templates rendered as header.html / footer.html when this
  // template is rendered to PDF via Gotenberg. Backend JSON-encodes these
  // uint64 IDs as strings, so they're handled here like other ID fields.
  headerTemplateID?: string
  footerTemplateID?: string
}

export class Template {
  public templateID = NoID
  public handle = ''
  public language = ''
  public type = 'text/html'
  public partial = false
  public meta: Meta = {
    short: '',
    description: '',
  }

  public template = ''
  public labels: object = {}
  public ownerID = NoID
  public createdAt?: Date = undefined
  public updatedAt?: Date = undefined
  public deletedAt?: Date = undefined
  public lastUsedAt?: Date = undefined
  public canGrant = false
  public canUpdateTemplate = false
  public canDeleteTemplate = false
  public canExportTemplate = false

  constructor(r?: PartialTemplate) {
    this.apply(r)
  }

  apply(r?: PartialTemplate): void {
    Apply(this, r, HumanID, 'templateID', 'ownerID')

    Apply(this, r, String, 'handle', 'language', 'type', 'template')
    Apply(
      this,
      r,
      Boolean,
      'partial',
      'canGrant',
      'canUpdateTemplate',
      'canDeleteTemplate',
      'canExportTemplate',
    )

    if (r && IsOf(r, 'meta')) {
      this.meta = r.meta
    }

    Apply(this, r, ISO8601Date, 'createdAt', 'updatedAt', 'deletedAt', 'lastUsedAt')

    if (IsOf(r, 'labels')) {
      this.labels = { ...r.labels }
    }
  }

  /**
   * Returns resource ID
   */
  get resourceID(): string {
    return `${this.resourceType}:${this.templateID}`
  }

  /**
   * Resource type
   */
  get resourceType(): string {
    return 'system:template'
  }

  clone(): Template {
    return new Template(JSON.parse(JSON.stringify(this)))
  }
}
