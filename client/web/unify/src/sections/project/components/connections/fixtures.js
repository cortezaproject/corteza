import { ROLE_KEYS } from '../../config/projectRoles'

// A connector as `projectListConnections` lists it.
export const connector = (id, short, extra = {}) => ({
  connection: {
    connectionID: id,
    handle: short.toLowerCase(),
    meta: { short, description: `${short} API`, icon: short.toLowerCase(), tags: ['api'] },
    service: {},
    derivedParams: [],
  },
  permitted: false,
  configured: 0,
  ...extra,
})

// Project roles with user '5' holding Builder, whose matrix `builder` sets.
export const rolesWith = builder =>
  ROLE_KEYS.map(role => ({
    role,
    capabilities: role === 'builder' ? builder : {},
    defaults: {},
    implicit: role === 'organisation-owner',
    userIDs: role === 'builder' ? ['5'] : [],
  }))

export const auth = { user: { userID: '5', roles: [] } }
