import type { components } from './api-schema'

export type User = components['schemas']['User']
export type Issue = components['schemas']['Issue']
export type IssueList = components['schemas']['IssueList']
export type IssueDetail = components['schemas']['IssueDetail']
export type IssueEventDetail = components['schemas']['IssueEventDetail']
export type IssueEventSummary = components['schemas']['IssueEventSummary']
export type TagGroup = components['schemas']['TagGroup']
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
export type Invite = components['schemas']['Invite']
export type InvitePreview = components['schemas']['InvitePreview']
export type Team = components['schemas']['Team']
export type Project = components['schemas']['Project']
export type RuleCondition = components['schemas']['RuleCondition']
export type RoutingRule = components['schemas']['RoutingRule']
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
export type IssueAction = components['schemas']['IssueActionRequest']['action']
export type IssueActionRequest = components['schemas']['IssueActionRequest']
export type IssueBulkActionRequest = components['schemas']['IssueBulkActionRequest']
export type IssueBulkActionResult = components['schemas']['IssueBulkActionResult']
export type Person = components['schemas']['Person']
export type Dashboard = components['schemas']['Dashboard']
export type DashboardProject = components['schemas']['DashboardProject']
export type DashboardAssignee = components['schemas']['DashboardAssignee']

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
  return res.json() as Promise<T>
}

function asQueryList(v?: string | string[]) {
  return (Array.isArray(v) ? v : v != null ? [v] : []).filter(Boolean)
}

export const api = {
  bootstrap: () => req<Bootstrap>('/api/bootstrap'),
  setup: (body: SetupRequest) => req<SetupResponse>('/api/setup', { method: 'POST', body: JSON.stringify(body) }),
  login: (email: string, password: string) =>
    req<LoginResponse>('/api/login', { method: 'POST', body: JSON.stringify({ email, password }) }),
  logout: () => req<components['schemas']['OK']>('/api/logout', { method: 'POST' }),
  me: () => req<User>('/api/me'),
  updateMe: (body: UpdateMeRequest) => req<User>('/api/me', { method: 'POST', body: JSON.stringify(body) }),
  uploadAvatar: (file: File) => {
    const body = new FormData()
    body.append('file', file)
    return fetch('/api/me/avatar', { method: 'POST', credentials: 'include', body }).then(async (res) => {
      if (!res.ok) {
        let msg = res.statusText
        try {
          const err = (await res.json()) as { error?: string }
          if (err.error) msg = err.error
        } catch {
          /* ignore */
        }
        throw new Error(msg)
      }
      return res.json() as Promise<User>
    })
  },
  deleteAvatar: () => req<User>('/api/me/avatar', { method: 'DELETE' }),
  tokens: () => req<APIToken[]>('/api/me/tokens'),
  createToken: (name: string) =>
    req<CreatedAPIToken>('/api/me/tokens', { method: 'POST', body: JSON.stringify({ name }) }),
  revokeToken: (id: string) =>
    req<components['schemas']['OK']>(`/api/me/tokens/${id}`, {
      method: 'POST',
      body: JSON.stringify({ action: 'revoke' }),
    }),
  issues: (
    status: string | string[],
    env: string | string[],
    project?: string | string[],
    assignee?: string | string[],
    page = 1,
    pageSize = 25,
  ) => {
    const q = new URLSearchParams({
      page: String(page),
      page_size: String(pageSize),
    })
    for (const s of asQueryList(status)) q.append('status', s)
    for (const e of asQueryList(env)) q.append('env', e)
    for (const key of asQueryList(project)) q.append('project', key)
    for (const id of asQueryList(assignee)) q.append('assignee', id)
    return req<IssueList>(`/api/issues?${q}`)
  },
  issue: (id: string, event?: string) => {
    const q = event ? `?event=${encodeURIComponent(event)}` : ''
    return req<IssueDetail>(`/api/issues/${id}${q}`)
  },
  issueAction: (id: string, body: IssueActionRequest) =>
    req<Issue>(`/api/issues/${id}`, { method: 'POST', body: JSON.stringify(body) }),
  issueBulkAction: (body: IssueBulkActionRequest) =>
    req<IssueBulkActionResult>('/api/issues/actions', { method: 'POST', body: JSON.stringify(body) }),
  people: () => req<Person[]>('/api/people'),
  dashboard: () => req<Dashboard>('/api/dashboard'),
  issueAssignees: (id: string) => req<Person[]>(`/api/issues/${id}/assignees`),
  org: () => req<Organisation>('/api/org'),
  updateOrg: (body: UpdateOrgRequest) => req<Organisation>('/api/org', { method: 'POST', body: JSON.stringify(body) }),
  users: () => req<UserAdmin[]>('/api/users'),
  updateUser: (id: string, body: UpdateUserRequest) =>
    req<UserAdmin>(`/api/users/${id}`, { method: 'POST', body: JSON.stringify(body) }),
  invites: () => req<Invite[]>('/api/invites'),
  createInvite: (body: CreateInviteRequest) =>
    req<Invite>('/api/invites', { method: 'POST', body: JSON.stringify(body) }),
  invitePreview: (token: string) => req<InvitePreview>(`/api/invite/${token}`),
  acceptInvite: (token: string, password: string) =>
    req<LoginResponse>(`/api/invite/${token}`, { method: 'POST', body: JSON.stringify({ password }) }),
  teams: () => req<Team[]>('/api/teams'),
  createTeam: (name: string) => req<Team>('/api/teams', { method: 'POST', body: JSON.stringify({ name }) }),
  updateTeam: (id: string, body: UpdateTeamRequest) =>
    req<Team>(`/api/teams/${id}`, { method: 'POST', body: JSON.stringify(body) }),
  archiveTeam: (id: string) =>
    req<components['schemas']['OK']>(`/api/teams/${id}`, { method: 'POST', body: JSON.stringify({ action: 'archive' }) }),
  projects: () => req<Project[]>('/api/projects'),
  createProject: (body: CreateProjectRequest) =>
    req<Project>('/api/projects', { method: 'POST', body: JSON.stringify(body) }),
  updateProject: (id: string, body: UpdateProjectRequest) =>
    req<Project>(`/api/projects/${id}`, { method: 'POST', body: JSON.stringify(body) }),
  archiveProject: (id: string) =>
    req<components['schemas']['OK']>(`/api/projects/${id}`, {
      method: 'POST',
      body: JSON.stringify({ action: 'archive' }),
    }),
  ingestKeys: () => req<IngestKey[]>('/api/ingest-keys'),
  createIngestKey: (name: string) =>
    req<IngestKey>('/api/ingest-keys', { method: 'POST', body: JSON.stringify({ name }) }),
  archiveIngestKey: (id: string) =>
    req<components['schemas']['OK']>(`/api/ingest-keys/${id}`, {
      method: 'POST',
      body: JSON.stringify({ action: 'archive' }),
    }),
  routingRules: () => req<RoutingRule[]>('/api/routing-rules'),
  createRoutingRule: (body: RoutingRuleInput) =>
    req<RoutingRule>('/api/routing-rules', { method: 'POST', body: JSON.stringify(body) }),
  updateRoutingRule: (id: string, body: RoutingRuleInput) =>
    req<RoutingRule>(`/api/routing-rules/${id}`, { method: 'POST', body: JSON.stringify(body) }),
  deleteRoutingRule: (id: string) =>
    req<components['schemas']['OK']>(`/api/routing-rules/${id}`, {
      method: 'POST',
      body: JSON.stringify({ action: 'delete' }),
    }),
  reorderRoutingRules: (ids: string[]) =>
    req<components['schemas']['OK']>('/api/routing-rules/reorder', {
      method: 'POST',
      body: JSON.stringify({ ids }),
    }),
}
