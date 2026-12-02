import { Fragment } from 'react'
import { Link, useRouterState } from '@tanstack/react-router'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb'

type Crumb =
  | { label: string; to: '/projects' }
  | { label: string; to: '/projects/$key/detail'; key: string }
  | { label: string; to: '/projects/$key/detail/integrations'; key: string }
  | { label: string; to: '/projects/$key/detail/notifications'; key: string }

export function projectCrumbs(pathname: string, projectKey: string): Crumb[] {
  const root = `/projects/${projectKey}/detail`
  const crumbs: Crumb[] = [{ label: '← Projects', to: '/projects' }]
  if (pathname === root || pathname === `${root}/`) return crumbs
  crumbs.push({ label: projectKey, to: '/projects/$key/detail', key: projectKey })
  if (pathname.startsWith(`${root}/integrations/`)) {
    crumbs.push({ label: 'Integrations', to: '/projects/$key/detail/integrations', key: projectKey })
  } else if (pathname.startsWith(`${root}/notifications/`)) {
    crumbs.push({ label: 'Notifications', to: '/projects/$key/detail/notifications', key: projectKey })
  }
  return crumbs
}

function CrumbLink({ crumb }: { crumb: Crumb }) {
  if (crumb.to === '/projects') {
    return (
      <Link to="/projects" activeOptions={{ exact: true }}>
        {crumb.label}
      </Link>
    )
  }
  return (
    <Link to={crumb.to} params={{ key: crumb.key }} activeOptions={{ exact: true }}>
      {crumb.label}
    </Link>
  )
}

export function ProjectBreadcrumb({ projectKey }: { projectKey: string }) {
  const pathname = useRouterState({ select: (s) => s.location.pathname })
  const crumbs = projectCrumbs(pathname, projectKey)
  return (
    <Breadcrumb className="mb-3">
      <BreadcrumbList>
        {crumbs.map((item, i) => (
          <Fragment key={item.label}>
            {i > 0 ? <BreadcrumbSeparator /> : null}
            <BreadcrumbItem>
              <BreadcrumbLink asChild>
                <CrumbLink crumb={item} />
              </BreadcrumbLink>
            </BreadcrumbItem>
          </Fragment>
        ))}
      </BreadcrumbList>
    </Breadcrumb>
  )
}
