import { Apply, HumanID, ISO8601Date, NoID } from '../../cast'
import { AreStrings, IsOf } from '../../guards'

interface PartialUser extends Partial<
  Omit<User, 'createdAt' | 'updatedAt' | 'deletedAt' | 'suspendedAt'>
> {
  createdAt?: string | number | Date
  updatedAt?: string | number | Date
  deletedAt?: string | number | Date
  suspendedAt?: string | number | Date
}

interface UserMeta {
  // The language in force, and the one the user picked (empty: the browser's)
  preferredLanguage?: string
  languageSetting?: string
  securityPolicy?: SecurityPolicy
  avatarID?: string
  avatarKind?: string
  avatarColor?: string
  avatarBgColor?: string
  // light or dark, or empty for the system's colour scheme
  theme?: string
  // ltr or rtl, or empty for the system locale's direction
  textDirection?: string
  homeApplicationID?: string
  onboarding?: UserOnboarding
}

// What the user has closed on the home page, each as when they did.
interface UserOnboarding {
  welcomeDismissedAt?: string
  wizardClosedAt?: string
  checklistHiddenAt?: string
  // The user chose who may sign up, keeping sign-up open.
  signupDecidedAt?: string
}

interface SecurityPolicy {
  mfa: MFA
}

interface MFA {
  enforcedEmailOTP: boolean
  enforcedTOTP: boolean
}

export class User {
  public userID = NoID
  public handle = ''
  public username = ''
  public userGroupID = NoID
  public email = ''
  public name = ''
  // 'sys' for the platform's own service accounts, which take no password.
  public kind = ''
  public emailConfirmed = false
  public labels: object = {}
  public meta: UserMeta = {
    preferredLanguage: 'en',
    securityPolicy: {
      mfa: {
        enforcedEmailOTP: false,
        enforcedTOTP: false,
      },
    },
    avatarID: NoID,
    avatarKind: '',
    avatarColor: '',
    avatarBgColor: '',
    theme: '',
  }

  public canGrant = false
  public canUpdateUser = false
  public canDeleteUser = false
  public canSuspendUser = false
  public canUnsuspendUser = false
  public canImpersonateUser = false
  public createdAt?: Date = undefined
  public updatedAt?: Date = undefined
  public deletedAt?: Date = undefined
  public suspendedAt?: Date = undefined
  public roles?: Array<string>

  constructor(u?: PartialUser) {
    this.apply(u)
  }

  apply(u?: PartialUser): void {
    Apply(this, u, HumanID, 'userID', 'userGroupID')
    Apply(this, u, String, 'handle', 'username', 'email', 'name', 'kind')
    Apply(this, u, ISO8601Date, 'createdAt', 'updatedAt', 'deletedAt', 'suspendedAt')
    Apply(
      this,
      u,
      Boolean,
      'emailConfirmed',
      'canGrant',
      'canUpdateUser',
      'canDeleteUser',
      'canSuspendUser',
      'canUnsuspendUser',
      'canImpersonateUser',
    )

    if (u?.roles) {
      this.roles = []
      if (AreStrings(u.roles)) {
        this.roles = [...u.roles]
      }
    }

    if (IsOf(u, 'meta')) {
      this.meta = { ...u.meta }
    }

    if (IsOf(u, 'labels')) {
      this.labels = { ...u.labels }
    }
  }

  /**
   * Returns resource ID
   */
  get resourceID(): string {
    return `${this.resourceType}:${this.userID}`
  }

  /**
   * Resource type
   */
  get resourceType(): string {
    return 'system:user'
  }

  get fts(): string {
    return [this.name, this.username, this.handle, this.email, this.userID]
      .join(' ')
      .toLocaleLowerCase()
  }

  clone(): User {
    return new User(JSON.parse(JSON.stringify(this)))
  }

  properties(): string[] {
    return [
      'userID',
      'handle',
      'username',
      'email',
      'userGroupID',
      'name',
      'emailConfirmed',
      'labels',
      'meta',
      'canGrant',
      'canUpdateUser',
      'canDeleteUser',
      'createdAt',
      'updatedAt',
      'deletedAt',
      'suspendedAt',
      'roles',
    ]
  }
}
