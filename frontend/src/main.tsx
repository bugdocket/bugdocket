import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  Outlet,
  RouterProvider,
  createRootRoute,
  createRoute,
  createRouter,
  redirect,
  type ErrorComponentProps,
} from '@tanstack/react-router'
import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import { AccountLayout } from '@/components/AccountLayout'
import { SettingsLayout } from '@/components/SettingsLayout'
import { api } from '@/lib/api'
import { IngestKeyDetailPage } from '@/pages/IngestKeyDetailPage'
import { IngestKeyNewPage } from '@/pages/IngestKeyNewPage'
import { IngestKeysPage } from '@/pages/IngestKeysPage'
import { InvitePage } from '@/pages/InvitePage'
import { DashboardPage } from '@/pages/DashboardPage'
import { EventPage } from '@/pages/EventPage'
import { EventsPage } from '@/pages/EventsPage'
import { IssuePage } from '@/pages/IssuePage'
import { IssuesPage } from '@/pages/IssuesPage'
import { LoginPage } from '@/pages/LoginPage'
import { OrgPage } from '@/pages/OrgPage'
import { SettingsHub } from '@/pages/SettingsHub'
import { SlackPage } from '@/pages/SlackPage'
import { NotificationsPage } from '@/pages/NotificationsPage'
import { ProjectSettingsLayout } from '@/components/ProjectSettingsLayout'
import { ProjectNotificationsPage } from '@/pages/ProjectNotificationsPage'
import { ProjectSlackPage } from '@/pages/ProjectSlackPage'
import { NotificationNewPage } from '@/pages/NotificationNewPage'
import { IntegrationsPage } from '@/pages/IntegrationsPage'
import { IntegrationNewPage } from '@/pages/IntegrationNewPage'
import { LinearPage } from '@/pages/LinearPage'
import { PeoplePage } from '@/pages/PeoplePage'
import { PersonDetailPage } from '@/pages/PersonDetailPage'
import { PersonNewPage } from '@/pages/PersonNewPage'
import { ProjectDetailPage } from '@/pages/ProjectDetailPage'
import { ProjectHub } from '@/pages/ProjectHub'
import { ProjectIntegrationsPage } from '@/pages/ProjectIntegrationsPage'
import { ProjectLinearPage } from '@/pages/ProjectLinearPage'
import { ProjectIssuesPage } from '@/pages/ProjectIssuesPage'
import { ProjectListPage } from '@/pages/ProjectListPage'
import { RuleDetailPage } from '@/pages/RuleDetailPage'
import { RuleNewPage } from '@/pages/RuleNewPage'
import { RulesPage } from '@/pages/RulesPage'
import { GroupingPage } from '@/pages/GroupingPage'
import { RewriteRuleNewPage } from '@/pages/RewriteRuleNewPage'
import { RewriteRuleDetailPage } from '@/pages/RewriteRuleDetailPage'
import { FingerprintRuleNewPage } from '@/pages/FingerprintRuleNewPage'
import { FingerprintRuleDetailPage } from '@/pages/FingerprintRuleDetailPage'
import { AccountHub } from '@/pages/AccountHub'
import { AccountPage } from '@/pages/AccountPage'
import { AppearancePage } from '@/pages/AppearancePage'
import { TokensPage } from '@/pages/TokensPage'
import { initTheme } from '@/lib/theme'
import { SetupPage } from '@/pages/SetupPage'
import { TeamDetailPage } from '@/pages/TeamDetailPage'
import { TeamNewPage } from '@/pages/TeamNewPage'
import { TeamsPage } from '@/pages/TeamsPage'
import './index.css'

initTheme()

const queryClient = new QueryClient()

function RootError({ error }: ErrorComponentProps) {
  const message = error instanceof Error ? error.message : String(error)
  return <div className="p-8 text-sm text-destructive">{message}</div>
}

const rootRoute = createRootRoute({
  component: () => <Outlet />,
  errorComponent: RootError,
})

const setupRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/setup',
  beforeLoad: async () => {
    const boot = await api.bootstrap()
    if (!boot.user) {
      throw redirect({ to: '/login' })
    }
    if (!boot.needs_setup && !boot.needs_onboarding) {
      throw redirect({ to: '/issues' })
    }
  },
  component: SetupPage,
})

const loginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/login',
  beforeLoad: async () => {
    const boot = await api.bootstrap()
    if (boot.user && (boot.needs_setup || boot.needs_onboarding)) {
      throw redirect({ to: '/setup' })
    }
    if (boot.user && !boot.needs_setup && !boot.needs_onboarding) {
      throw redirect({ to: '/issues' })
    }
  },
  component: LoginPage,
})

const inviteRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/invite/$token',
  component: function InviteRoute() {
    const { token } = inviteRoute.useParams()
    return <InvitePage token={token} />
  },
})

const authedRoute = createRoute({
  getParentRoute: () => rootRoute,
  id: 'authed',
  beforeLoad: async () => {
    const boot = await api.bootstrap()
    if (!boot.user) {
      throw redirect({ to: '/login' })
    }
    if (boot.needs_setup || boot.needs_onboarding) {
      throw redirect({ to: '/setup' })
    }
  },
  component: () => <Outlet />,
})

const indexRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: '/',
  beforeLoad: () => {
    throw redirect({ to: '/issues' })
  },
  component: () => null,
})

const dashboardRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: 'dashboard',
  component: DashboardPage,
})

const issuesRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: 'issues',
  validateSearch: (search: Record<string, unknown>): { project?: string; assignee?: string } => ({
    project: typeof search.project === 'string' ? search.project : undefined,
    assignee: typeof search.assignee === 'string' ? search.assignee : undefined,
  }),
  component: function IssuesRoute() {
    const { project, assignee } = issuesRoute.useSearch()
    return <IssuesPage key={`${project ?? ''}:${assignee ?? ''}`} project={project} assignee={assignee} />
  },
})

const eventsRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: 'events',
  component: EventsPage,
})

const eventRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: 'events/$eventId',
  component: function EventRoute() {
    const { eventId } = eventRoute.useParams()
    return <EventPage eventId={eventId} />
  },
})

const issueRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: 'issues/$id',
  component: function IssueRoute() {
    const { id } = issueRoute.useParams()
    return <IssuePage id={id} />
  },
})

const projectListRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: 'projects',
  component: ProjectListPage,
})

const projectSettingsRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: 'projects/$key/detail',
  component: function ProjectSettingsRoute() {
    const { key } = projectSettingsRoute.useParams()
    return <ProjectSettingsLayout projectKey={key} />
  },
})

const projectIdentityRoute = createRoute({
  getParentRoute: () => projectSettingsRoute,
  path: '/',
  component: function ProjectIdentityRoute() {
    const { key } = projectIdentityRoute.useParams()
    return <ProjectHub projectKey={key} />
  },
})

const projectGeneralRoute = createRoute({
  getParentRoute: () => projectSettingsRoute,
  path: 'settings',
  component: function ProjectGeneralRoute() {
    const { key } = projectGeneralRoute.useParams()
    return <ProjectDetailPage projectKey={key} />
  },
})

const projectIntegrationsRoute = createRoute({
  getParentRoute: () => projectSettingsRoute,
  path: 'integrations',
  component: function ProjectIntegrationsRoute() {
    const { key } = projectIntegrationsRoute.useParams()
    return <ProjectIntegrationsPage projectKey={key} />
  },
})

const projectIntegrationsLinearRoute = createRoute({
  getParentRoute: () => projectSettingsRoute,
  path: 'integrations/linear',
  component: function ProjectIntegrationsLinearRoute() {
    const { key } = projectIntegrationsLinearRoute.useParams()
    return <ProjectLinearPage projectKey={key} />
  },
})

const projectNotificationsRoute = createRoute({
  getParentRoute: () => projectSettingsRoute,
  path: 'notifications',
  component: function ProjectNotificationsRoute() {
    const { key } = projectNotificationsRoute.useParams()
    return <ProjectNotificationsPage projectKey={key} />
  },
})

const projectNotificationsSlackRoute = createRoute({
  getParentRoute: () => projectSettingsRoute,
  path: 'notifications/slack',
  component: function ProjectNotificationsSlackRoute() {
    const { key } = projectNotificationsSlackRoute.useParams()
    return <ProjectSlackPage projectKey={key} />
  },
})

const projectSlackRedirect = createRoute({
  getParentRoute: () => projectSettingsRoute,
  path: 'slack',
  beforeLoad: ({ params }) => {
    throw redirect({ to: '/projects/$key/detail/notifications', params: { key: params.key } })
  },
})

const projectIssuesRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: 'projects/$key',
  component: function ProjectIssuesRoute() {
    const { key } = projectIssuesRoute.useParams()
    return <ProjectIssuesPage projectKey={key} />
  },
})

const accountRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: 'account',
  component: AccountLayout,
})

const accountIndexRoute = createRoute({
  getParentRoute: () => accountRoute,
  path: '/',
  component: AccountHub,
})

const accountProfileRoute = createRoute({
  getParentRoute: () => accountRoute,
  path: 'profile',
  component: AccountPage,
})

const accountAppearanceRoute = createRoute({
  getParentRoute: () => accountRoute,
  path: 'appearance',
  component: AppearancePage,
})

const accountTokensRoute = createRoute({
  getParentRoute: () => accountRoute,
  path: 'tokens',
  component: TokensPage,
})

const settingsRoute = createRoute({
  getParentRoute: () => authedRoute,
  path: 'settings',
  component: SettingsLayout,
})

const settingsIndexRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: '/',
  component: SettingsHub,
})

const orgRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'organisation',
  component: OrgPage,
})

const notificationsRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'notifications',
  component: NotificationsPage,
})

const notificationsNewRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'notifications/new',
  component: NotificationNewPage,
})

const notificationsSlackRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'notifications/slack',
  component: SlackPage,
})

const integrationsRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'integrations',
  component: IntegrationsPage,
})

const integrationsNewRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'integrations/new',
  component: IntegrationNewPage,
})

const integrationsLinearRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'integrations/linear',
  component: LinearPage,
})

const slackSettingsRedirect = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'slack',
  beforeLoad: () => {
    throw redirect({ to: '/settings/notifications' })
  },
})

const teamsRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'teams',
  component: TeamsPage,
})

const teamNewRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'teams/new',
  component: TeamNewPage,
})

const teamDetailRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'teams/$id',
  component: function TeamDetailRoute() {
    const { id } = teamDetailRoute.useParams()
    return <TeamDetailPage id={id} />
  },
})

const peopleRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'people',
  component: PeoplePage,
})

const personNewRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'people/new',
  component: PersonNewPage,
})

const personDetailRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'people/$id',
  component: function PersonDetailRoute() {
    const { id } = personDetailRoute.useParams()
    return <PersonDetailPage id={id} />
  },
})

const ingestRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'ingest',
  component: IngestKeysPage,
})

const ingestNewRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'ingest/new',
  component: IngestKeyNewPage,
})

const ingestDetailRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'ingest/$id',
  component: function IngestDetailRoute() {
    const { id } = ingestDetailRoute.useParams()
    return <IngestKeyDetailPage id={id} />
  },
})

const rulesRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'rules',
  component: RulesPage,
})

const ruleNewRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'rules/new',
  component: RuleNewPage,
})

const ruleDetailRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'rules/$id',
  component: function RuleDetailRoute() {
    const { id } = ruleDetailRoute.useParams()
    return <RuleDetailPage id={id} />
  },
})

const groupingRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'grouping',
  component: GroupingPage,
})

const rewriteRuleNewRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'grouping/rewrite/new',
  component: RewriteRuleNewPage,
})

const rewriteRuleDetailRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'grouping/rewrite/$id',
  component: function RewriteRuleDetailRoute() {
    const { id } = rewriteRuleDetailRoute.useParams()
    return <RewriteRuleDetailPage id={id} />
  },
})

const fingerprintRuleNewRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'grouping/fingerprint/new',
  component: FingerprintRuleNewPage,
})

const fingerprintRuleDetailRoute = createRoute({
  getParentRoute: () => settingsRoute,
  path: 'grouping/fingerprint/$id',
  component: function FingerprintRuleDetailRoute() {
    const { id } = fingerprintRuleDetailRoute.useParams()
    return <FingerprintRuleDetailPage id={id} />
  },
})

const routeTree = rootRoute.addChildren([
  setupRoute,
  loginRoute,
  inviteRoute,
  authedRoute.addChildren([
    indexRoute,
    dashboardRoute,
    issuesRoute,
    issueRoute,
    eventsRoute,
    eventRoute,
    projectListRoute,
    projectSettingsRoute.addChildren([
      projectIdentityRoute,
      projectGeneralRoute,
      projectIntegrationsRoute,
      projectIntegrationsLinearRoute,
      projectNotificationsRoute,
      projectNotificationsSlackRoute,
      projectSlackRedirect,
    ]),
    projectIssuesRoute,
    accountRoute.addChildren([accountIndexRoute, accountProfileRoute, accountAppearanceRoute, accountTokensRoute]),
    settingsRoute.addChildren([
      settingsIndexRoute,
      orgRoute,
      notificationsRoute,
      notificationsNewRoute,
      notificationsSlackRoute,
      integrationsRoute,
      integrationsNewRoute,
      integrationsLinearRoute,
      slackSettingsRedirect,
      teamsRoute,
      teamNewRoute,
      teamDetailRoute,
      peopleRoute,
      personNewRoute,
      personDetailRoute,
      ingestRoute,
      ingestNewRoute,
      ingestDetailRoute,
      rulesRoute,
      ruleNewRoute,
      ruleDetailRoute,
      groupingRoute,
      rewriteRuleNewRoute,
      rewriteRuleDetailRoute,
      fingerprintRuleNewRoute,
      fingerprintRuleDetailRoute,
    ]),
  ]),
])

const router = createRouter({ routeTree })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}

declare module '@tanstack/history' {
  interface HistoryState {
    fromProject?: string
  }
}

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  </StrictMode>,
)
