import type { components } from './api-schema'

export type User = components['schemas']['User']
export type Issue = components['schemas']['Issue']
export type IssueList = components['schemas']['IssueList']
export type IssueDetail = components['schemas']['IssueDetail']
export type IssueEventDetail = components['schemas']['IssueEventDetail']
export type EventList = components['schemas']['EventList']
export type EventListItem = components['schemas']['EventListItem']
export type EventDetail = components['schemas']['EventDetail']
export type IssueEventPreview = components['schemas']['IssueEventPreview']
export type IssueEventSummary = components['schemas']['IssueEventSummary']
export type TagGroup = components['schemas']['TagGroup']
export type ContextGroup = components['schemas']['ContextGroup']
export type HistoryEntry = components['schemas']['HistoryEntry']
export type GroupingInfo = components['schemas']['GroupingInfo']
export type TrendBucket = components['schemas']['TrendBucket']
export type DisplayException = components['schemas']['DisplayException']
export type DisplayFrame = components['schemas']['DisplayFrame']
export type IngestKey = components['schemas']['IngestKey']
export type APIToken = components['schemas']['APIToken']
export type CreatedAPIToken = components['schemas']['CreatedAPIToken']
export type Organisation = components['schemas']['Organisation']
export type UserAdmin = components['schemas']['UserAdmin']
export type UserPublic = components['schemas']['UserPublic']
export type DirectoryPerson = UserAdmin | UserPublic
export type Invite = components['schemas']['Invite']
export type InvitePreview = components['schemas']['InvitePreview']
export type Team = components['schemas']['Team']
export type Project = components['schemas']['Project']
export type RuleCondition = components['schemas']['RuleCondition']
export type RoutingRule = components['schemas']['RoutingRule']
export type GroupingRewriteRule = components['schemas']['GroupingRewriteRule']
export type GroupingRewriteRuleInput = components['schemas']['GroupingRewriteRuleInput']
export type GroupingFingerprintRule = components['schemas']['GroupingFingerprintRule']
export type GroupingFingerprintRuleInput = components['schemas']['GroupingFingerprintRuleInput']
export type GroupingFingerprintCondition = components['schemas']['GroupingFingerprintCondition']
export type GroupingPreview = components['schemas']['GroupingPreview']
export type Bootstrap = components['schemas']['Bootstrap']
export type SetupRequest = components['schemas']['SetupRequest']
export type SetupResponse = components['schemas']['SetupResponse']
export type LoginResponse = components['schemas']['LoginResponse']
export type UpdateOrgRequest = components['schemas']['UpdateOrgRequest']
export type UpdateMeRequest = components['schemas']['UpdateMeRequest']
export type UpdateUserRequest = components['schemas']['UpdateUserRequest']
export type CreateInviteRequest = components['schemas']['CreateInviteRequest']
export type CreateProjectRequest = components['schemas']['CreateProjectRequest']
export type UpdateProjectRequest = components['schemas']['UpdateProjectRequest']
export type UpdateTeamRequest = components['schemas']['UpdateTeamRequest']
export type RoutingRuleInput = components['schemas']['RoutingRuleInput']
export type IssuePatch = components['schemas']['IssuePatch']
export type IssueBulkPatch = components['schemas']['IssueBulkPatch']
export type IssueBulkActionResult = components['schemas']['IssueBulkActionResult']
export type Person = components['schemas']['Person']
export type Dashboard = components['schemas']['Dashboard']
export type DashboardProject = components['schemas']['DashboardProject']
export type DashboardAssignee = components['schemas']['DashboardAssignee']
export type LinearTeam = components['schemas']['LinearTeam']
export type LinearProject = components['schemas']['LinearProject']
export type SlackChannel = components['schemas']['SlackChannel']
export type LinearDraft = components['schemas']['LinearDraft']
export type CreateLinearIssueRequest = components['schemas']['CreateLinearIssueRequest']

async function req<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    credentials: 'include',
    headers: { 'Content-Type': 'application/json', ...(init?.headers ?? {}) },
    ...init,
  })
  if (!res.ok) {
    let msg = res.statusText
    try {
      const body = (await res.json()) as { error?: string }
      if (body.error) msg = body.error
    } catch {
      /* ignore */
    }
    throw new Error(msg)
  }
  if (res.status === 204) {
    return undefined as T
  }
  return res.json() as Promise<T>
}

function asQueryList(v?: string | string[]) {
  return (Array.isArray(v) ? v : v != null ? [v] : []).filter(Boolean)
}

export const api = {
  bootstrap: () => req<Bootstrap>('/api/bootstrap'),
  setup: (body: SetupRequest) => req<SetupResponse>('/api/setup', { method: 'POST', body: JSON.stringify(body) }),
  setOnboardingStep: (step: string) =>
    req<{ ok: boolean; step: string }>('/api/onboarding', { method: 'PATCH', body: JSON.stringify({ step }) }),
  completeOnboarding: () => req<{ ok: boolean }>('/api/onboarding/complete', { method: 'POST' }),
  login: (email: string, password: string) =>
    req<LoginResponse>('/api/login', { method: 'POST', body: JSON.stringify({ email, password }) }),
  logout: () => req<components['schemas']['OK']>('/api/logout', { method: 'POST' }),
  me: () => req<User>('/api/me'),
  updateMe: (body: UpdateMeRequest) => req<User>('/api/me', { method: 'PATCH', body: JSON.stringify(body) }),
  uploadAvatar: (file: File) => {
    if (file.size > 2 << 20) {
      return Promise.reject(new Error('picture is too large (2 MB max)'))
    }
    if (file.type && !['image/jpeg', 'image/png', 'image/gif', 'image/webp'].includes(file.type)) {
      return Promise.reject(new Error('use a jpeg, png, gif, or webp'))
    }
    const body = new FormData()
    body.append('file', file)
    return fetch('/api/me/avatar', { method: 'PUT', credentials: 'include', body }).then(
      async (res) => {
        if (!res.ok) {
          let msg = res.status === 413 ? 'picture is too large (2 MB max)' : 'Could not upload picture'
          try {
            const err = (await res.json()) as { error?: string }
            if (err.error) msg = err.error
          } catch {
            /* ignore */
          }
          throw new Error(msg)
        }
        return res.json() as Promise<User>
      },
      () => {
        throw new Error(file.size > 2 << 20 ? 'picture is too large (2 MB max)' : 'Could not upload picture')
      },
    )
  },
  deleteAvatar: () => req<User>('/api/me/avatar', { method: 'DELETE' }),
  tokens: () => req<APIToken[]>('/api/me/tokens'),
  createToken: (name: string, password: string) =>
    req<CreatedAPIToken>('/api/me/tokens', { method: 'POST', body: JSON.stringify({ name, password }) }),
  revokeToken: (id: string) => req<components['schemas']['OK']>(`/api/me/tokens/${id}`, { method: 'DELETE' }),
  issues: (
    status: string | string[],
    env: string | string[],
    project?: string | string[],
    assignee?: string | string[],
    page = 1,
    pageSize = 25,
    q = '',
    sort = 'last_seen',
    order = 'desc',
  ) => {
    const params = new URLSearchParams({
      page: String(page),
      page_size: String(pageSize),
      sort,
      order,
    })
    for (const s of asQueryList(status)) params.append('status', s)
    for (const e of asQueryList(env)) params.append('env', e)
    for (const key of asQueryList(project)) params.append('project', key)
    for (const id of asQueryList(assignee)) params.append('assignee', id)
    const trimmed = q.trim()
    if (trimmed) params.set('q', trimmed)
    return req<IssueList>(`/api/issues?${params}`)
  },
  issue: (id: string) => req<Issue>(`/api/issues/${id}`),
  issueDetail: (id: string, event?: string) => {
    const q = new URLSearchParams({ include: 'all' })
    if (event) q.set('event', event)
    return req<IssueDetail>(`/api/issues/${id}?${q}`)
  },
  issueEventPreview: (id: string) => req<IssueEventPreview>(`/api/issues/${id}/event`),
  issueEvents: (id: string) => req<IssueEventSummary[]>(`/api/issues/${id}/events`),
  issueEvent: (id: string, eventId: string) => req<IssueEventDetail>(`/api/issues/${id}/events/${encodeURIComponent(eventId)}`),
  events: (
    env: string | string[],
    project?: string | string[],
    level?: string | string[],
    page = 1,
    pageSize = 25,
    q = '',
    sort = 'timestamp',
    order = 'desc',
  ) => {
    const params = new URLSearchParams({
      page: String(page),
      page_size: String(pageSize),
      sort,
      order,
    })
    for (const e of asQueryList(env)) params.append('env', e)
    for (const key of asQueryList(project)) params.append('project', key)
    for (const lv of asQueryList(level)) params.append('level', lv)
    const trimmed = q.trim()
    if (trimmed) params.set('q', trimmed)
    return req<EventList>(`/api/events?${params}`)
  },
  event: (eventId: string) => req<EventDetail>(`/api/events/${encodeURIComponent(eventId)}`),
  issueTags: (id: string) => req<TagGroup[]>(`/api/issues/${id}/tags`),
  issueContext: (id: string) => req<ContextGroup[]>(`/api/issues/${id}/context`),
  issueHistory: (id: string) => req<HistoryEntry[]>(`/api/issues/${id}/history`),
  createIssueComment: (id: string, body: { body: string }) =>
    req<HistoryEntry>(`/api/issues/${id}/comments`, { method: 'POST', body: JSON.stringify(body) }),
  updateIssueComment: (id: string, commentId: string, body: { body: string }) =>
    req<HistoryEntry>(`/api/issues/${id}/comments/${commentId}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteIssueComment: (id: string, commentId: string) =>
    req<void>(`/api/issues/${id}/comments/${commentId}`, { method: 'DELETE' }),
  issueTrend: (id: string) => req<TrendBucket[]>(`/api/issues/${id}/trend`),
  patchIssue: (id: string, body: IssuePatch) =>
    req<Issue>(`/api/issues/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  patchIssues: (body: IssueBulkPatch) =>
    req<IssueBulkActionResult>('/api/issues', { method: 'PATCH', body: JSON.stringify(body) }),
  deleteIssue: (id: string) => req<void>(`/api/issues/${id}`, { method: 'DELETE' }),
  deleteIssues: (ids: string[]) =>
    req<IssueBulkActionResult>('/api/issues', { method: 'DELETE', body: JSON.stringify({ ids }) }),
  dashboard: () => req<Dashboard>('/api/dashboard'),
  issueAssignees: (id: string) => req<Person[]>(`/api/issues/${id}/assignees`),
  linearTeams: () => req<LinearTeam[]>('/api/linear/teams'),
  previewLinearTeams: (linearApiKey: string) =>
    req<LinearTeam[]>('/api/linear/teams', { method: 'POST', body: JSON.stringify({ linear_api_key: linearApiKey }) }),
  slackChannels: () => req<SlackChannel[]>('/api/slack/channels'),
  previewSlackChannels: (slackBotToken: string) =>
    req<SlackChannel[]>('/api/slack/channels', {
      method: 'POST',
      body: JSON.stringify({ slack_bot_token: slackBotToken }),
    }),
  linearProjects: (linearTeamId: string) =>
    req<LinearProject[]>(`/api/linear/projects?linear_team_id=${encodeURIComponent(linearTeamId)}`),
  issueLinear: (id: string) => req<LinearDraft>(`/api/issues/${encodeURIComponent(id)}/linear`),
  createLinearIssue: (id: string, body: CreateLinearIssueRequest) =>
    req<Issue>(`/api/issues/${encodeURIComponent(id)}/linear`, {
      method: 'POST',
      body: JSON.stringify(body),
    }),
  org: () => req<Organisation>('/api/org'),
  updateOrg: (body: UpdateOrgRequest) => req<Organisation>('/api/org', { method: 'PATCH', body: JSON.stringify(body) }),
  users: () => req<DirectoryPerson[]>('/api/users'),
  user: (id: string) => req<UserAdmin>(`/api/users/${id}`),
  updateUser: (id: string, body: UpdateUserRequest) =>
    req<UserAdmin>(`/api/users/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  invites: () => req<Invite[]>('/api/invites'),
  createInvite: (body: CreateInviteRequest) =>
    req<Invite>('/api/invites', { method: 'POST', body: JSON.stringify(body) }),
  invitePreview: (token: string) => req<InvitePreview>(`/api/invites/${token}`),
  acceptInvite: (token: string, password: string) =>
    req<LoginResponse>(`/api/invites/${token}`, { method: 'POST', body: JSON.stringify({ password }) }),
  revokeInvite: (id: string) => req<components['schemas']['OK']>(`/api/invites/${id}`, { method: 'DELETE' }),
  teams: () => req<Team[]>('/api/teams'),
  team: (id: string) => req<Team>(`/api/teams/${id}`),
  createTeam: (name: string) => req<Team>('/api/teams', { method: 'POST', body: JSON.stringify({ name }) }),
  updateTeam: (id: string, body: UpdateTeamRequest) =>
    req<Team>(`/api/teams/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  archiveTeam: (id: string) => req<Team>(`/api/teams/${id}`, { method: 'PATCH', body: JSON.stringify({ archived: true }) }),
  projects: () => req<Project[]>('/api/projects'),
  project: (id: string) => req<Project>(`/api/projects/${id}`),
  createProject: (body: CreateProjectRequest) =>
    req<Project>('/api/projects', { method: 'POST', body: JSON.stringify(body) }),
  updateProject: (id: string, body: UpdateProjectRequest) =>
    req<Project>(`/api/projects/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  archiveProject: (id: string) =>
    req<Project>(`/api/projects/${id}`, { method: 'PATCH', body: JSON.stringify({ archived: true }) }),
  ingestKeys: () => req<IngestKey[]>('/api/ingest-keys'),
  ingestKey: (id: string) => req<IngestKey>(`/api/ingest-keys/${id}`),
  createIngestKey: (name: string, reach: IngestKey['reach']) =>
    req<IngestKey>('/api/ingest-keys', { method: 'POST', body: JSON.stringify({ name, reach }) }),
  updateIngestKeyReach: (id: string, reach: IngestKey['reach']) =>
    req<IngestKey>(`/api/ingest-keys/${id}`, { method: 'PATCH', body: JSON.stringify({ reach }) }),
  archiveIngestKey: (id: string) =>
    req<components['schemas']['OK']>(`/api/ingest-keys/${id}`, {
      method: 'PATCH',
      body: JSON.stringify({ archived: true }),
    }),
  routingRules: () => req<RoutingRule[]>('/api/routing-rules'),
  routingRule: (id: string) => req<RoutingRule>(`/api/routing-rules/${id}`),
  createRoutingRule: (body: RoutingRuleInput) =>
    req<RoutingRule>('/api/routing-rules', { method: 'POST', body: JSON.stringify(body) }),
  updateRoutingRule: (id: string, body: RoutingRuleInput) =>
    req<RoutingRule>(`/api/routing-rules/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteRoutingRule: (id: string) =>
    req<components['schemas']['OK']>(`/api/routing-rules/${id}`, { method: 'DELETE' }),
  reorderRoutingRules: (ids: string[]) =>
    req<components['schemas']['OK']>('/api/routing-rules', {
      method: 'PATCH',
      body: JSON.stringify({ ids }),
    }),
  groupingRewriteRules: () => req<GroupingRewriteRule[]>('/api/grouping-rewrite-rules'),
  groupingRewriteRule: (id: string) => req<GroupingRewriteRule>(`/api/grouping-rewrite-rules/${id}`),
  createGroupingRewriteRule: (body: GroupingRewriteRuleInput) =>
    req<GroupingRewriteRule>('/api/grouping-rewrite-rules', { method: 'POST', body: JSON.stringify(body) }),
  updateGroupingRewriteRule: (id: string, body: GroupingRewriteRuleInput) =>
    req<GroupingRewriteRule>(`/api/grouping-rewrite-rules/${id}`, { method: 'PATCH', body: JSON.stringify(body) }),
  deleteGroupingRewriteRule: (id: string) =>
    req<components['schemas']['OK']>(`/api/grouping-rewrite-rules/${id}`, { method: 'DELETE' }),
  reorderGroupingRewriteRules: (ids: string[]) =>
    req<components['schemas']['OK']>('/api/grouping-rewrite-rules', {
      method: 'PATCH',
      body: JSON.stringify({ ids }),
    }),
  previewGroupingRewrite: (message: string) =>
    req<GroupingPreview>('/api/grouping/preview', { method: 'POST', body: JSON.stringify({ message }) }),
  groupingFingerprintRules: () => req<GroupingFingerprintRule[]>('/api/grouping-fingerprint-rules'),
  groupingFingerprintRule: (id: string) => req<GroupingFingerprintRule>(`/api/grouping-fingerprint-rules/${id}`),
  createGroupingFingerprintRule: (body: GroupingFingerprintRuleInput) =>
    req<GroupingFingerprintRule>('/api/grouping-fingerprint-rules', { method: 'POST', body: JSON.stringify(body) }),
  updateGroupingFingerprintRule: (id: string, body: GroupingFingerprintRuleInput) =>
    req<GroupingFingerprintRule>(`/api/grouping-fingerprint-rules/${id}`, {
      method: 'PATCH',
      body: JSON.stringify(body),
    }),
  deleteGroupingFingerprintRule: (id: string) =>
    req<components['schemas']['OK']>(`/api/grouping-fingerprint-rules/${id}`, { method: 'DELETE' }),
  reorderGroupingFingerprintRules: (ids: string[]) =>
    req<components['schemas']['OK']>('/api/grouping-fingerprint-rules', {
      method: 'PATCH',
      body: JSON.stringify({ ids }),
    }),
}
