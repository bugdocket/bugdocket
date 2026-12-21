import { Link } from '@tanstack/react-router'
import { Bell, Building2, GitBranch, Group, KeyRound, Plug, UserRound, UsersRound, type LucideIcon } from 'lucide-react'
import { Card } from '@/components/ui/card'

const catalog = [
  {
    title: 'Workspace',
    items: [
      {
        to: '/settings/organisation',
        title: 'Organisation',
        subtitle: 'Name and the default project for unmatched events.',
        icon: Building2,
      },
      {
        to: '/settings/notifications',
        title: 'Notifications',
        subtitle: 'Where bugdocket posts when issues are created or change.',
        icon: Bell,
      },
      {
        to: '/settings/integrations',
        title: 'Integrations',
        subtitle: 'Where bugdocket files an issue.',
        icon: Plug,
      },
    ],
  },
  {
    title: 'Directory',
    items: [
      {
        to: '/settings/teams',
        title: 'Teams',
        subtitle: 'Squads that own projects.',
        icon: UsersRound,
      },
      {
        to: '/settings/people',
        title: 'People',
        subtitle: 'Invite members, assign teams, and set roles.',
        icon: UserRound,
      },
    ],
  },
  {
    title: 'Ingest',
    items: [
      {
        to: '/settings/ingest',
        title: 'Ingest keys',
        subtitle: 'Organisation DSNs to paste into a Sentry SDK.',
        icon: KeyRound,
      },
      {
        to: '/settings/rules',
        title: 'Routing',
        subtitle: 'Rules that send incoming events to a project.',
        icon: GitBranch,
      },
      {
        to: '/settings/grouping',
        title: 'Grouping',
        subtitle: 'Rewrite and fingerprint rules for how events become issues.',
        icon: Group,
      },
    ],
  },
] as const satisfies readonly {
  title: string
  items: readonly { to: string; title: string; subtitle: string; icon: LucideIcon }[]
}[]

export function SettingsHub() {
  return (
    <div>
      <h1 className="text-xl font-semibold tracking-tight">Settings</h1>
      <p className="mt-1 text-sm text-muted-foreground">Organisation-wide configuration.</p>
      <div className="mt-8 grid gap-8">
        {catalog.map((group) => (
          <section key={group.title} className="grid gap-3">
            <h2 className="text-sm font-medium text-muted-foreground">{group.title}</h2>
            <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
              {group.items.map((item) => (
                <Link key={item.to} to={item.to} className="block rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring">
                  <Card className="h-full p-4 transition-colors hover:bg-muted/40">
                    <div className="flex items-start gap-3">
                      <div className="flex size-8 shrink-0 items-center justify-center rounded-md bg-muted">
                        <item.icon className="size-4" aria-hidden />
                      </div>
                      <div className="min-w-0">
                        <p className="font-medium">{item.title}</p>
                        <p className="mt-0.5 text-sm text-muted-foreground">{item.subtitle}</p>
                      </div>
                    </div>
                  </Card>
                </Link>
              ))}
            </div>
          </section>
        ))}
      </div>
    </div>
  )
}
