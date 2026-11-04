// The three exports the user list offers, in menu order: what each includes
// of the users' roles. Roles come only with memberships, as the server reads
// them only together.
export const USER_EXPORTS = [
  { key: 'users', inclRoleMembership: false, inclRoles: false },
  { key: 'memberships', inclRoleMembership: true, inclRoles: false },
  { key: 'roles', inclRoleMembership: true, inclRoles: true },
]

// The download URL of one export, signed in with the given token.
export function userExportURL(api, token, { inclRoleMembership, inclRoles }) {
  const query = new URLSearchParams({
    jwt: token,
    inclRoleMembership: String(inclRoleMembership),
    inclRoles: String(inclRoles),
  })

  return `${api.baseURL}${api.userExportEndpoint({ filename: 'users' })}?${query}`
}
