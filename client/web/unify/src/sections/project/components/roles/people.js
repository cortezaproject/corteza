// A person chosen in the user picker, in the shape the console keeps people
// in; nobody for an empty pick or a suspended account.
export const pickedPerson = user => {
  if (!user?.userID || user.suspendedAt) return null
  const id = String(user.userID)
  return { id, name: user.name || user.username || user.email || id, email: user.email || '' }
}
