import { Link } from '@tanstack/react-router'
import { Bell, FolderKanban, Plug, type LucideIcon } from 'lucide-react'
import { Card } from '@/components/ui/card'

export function ProjectHub({ projectKey }: { projectKey: string }) {
  const cards = [
    {
      to: '/projects/$key/detail/settings',
      title: 'Project settings',
      subtitle: 'Name, team, and key.',
      icon: FolderKanban,
    },
    {
      to: '/projects/$key/detail/integrations',
      title: 'Integrations',
      subtitle: 'Where this project files an issue.',
      icon: Plug,
    },
    {
      to: '/projects/$key/detail/notifications',
      title: 'Notifications',
      subtitle: 'Where this project posts when issues are created or change.',
      icon: Bell,
    },
  ] as const satisfies readonly { to: string; title: string; subtitle: string; icon: LucideIcon }[]

  return (
    <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-3">
      {cards.map((item) => (
        <Link
          key={item.to}
          to={item.to}
          params={{ key: projectKey }}
          className="block rounded-lg focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
        >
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
  )
}
