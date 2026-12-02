import { describe, expect, it } from 'vitest'
import { projectCrumbs } from './ProjectBreadcrumb'

describe('projectCrumbs', () => {
  it('keeps the hub to Projects', () => {
    expect(projectCrumbs('/projects/PRD/detail', 'PRD').map((c) => c.label)).toEqual(['← Projects'])
  })

  it('adds the project on a section page', () => {
    expect(projectCrumbs('/projects/PRD/detail/integrations', 'PRD').map((c) => c.label)).toEqual([
      '← Projects',
      'PRD',
    ])
    expect(projectCrumbs('/projects/PRD/detail/settings', 'PRD').map((c) => c.label)).toEqual([
      '← Projects',
      'PRD',
    ])
  })

  it('adds Integrations on the Linear page', () => {
    const crumbs = projectCrumbs('/projects/PRD/detail/integrations/linear', 'PRD')
    expect(crumbs.map((c) => c.label)).toEqual(['← Projects', 'PRD', 'Integrations'])
    expect(crumbs[2]?.to).toBe('/projects/$key/detail/integrations')
  })

  it('adds Notifications on the Slack page', () => {
    expect(projectCrumbs('/projects/PRD/detail/notifications/slack', 'PRD').map((c) => c.label)).toEqual([
      '← Projects',
      'PRD',
      'Notifications',
    ])
  })
})
