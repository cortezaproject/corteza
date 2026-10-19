// The list request for the page's filters: only what is set, and the cursor
// when loading older events.
export function buildParams(filter, beforeActionID) {
  return {
    from: filter.from ? filter.from.toISOString() : undefined,
    to: filter.to ? filter.to.toISOString() : undefined,
    resource: filter.resource || undefined,
    action: filter.action || undefined,
    origin: filter.origin || undefined,
    // actorID can be null when cleared via Select's clear button
    actorID: filter.actorID ? [filter.actorID] : undefined,
    agentID: filter.agentID || undefined,
    authClientID: filter.authClientID || undefined,
    projectID: filter.projectID || undefined,
    severity:
      filter.severity === null || filter.severity === undefined
        ? undefined
        : String(filter.severity),
    beforeActionID: beforeActionID || undefined,
    limit: 50,
  }
}
