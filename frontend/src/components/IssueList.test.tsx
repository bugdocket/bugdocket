import { describe, expect, it } from 'vitest'
import { projectKeyFromPath } from './IssueList'

describe('projectKeyFromPath', () => {
  it('reads the project key from a project issues URL', () => {
    expect(projectKeyFromPath('/projects/PRD')).toBe('PRD')
  })

  it('ignores other project and issues URLs', () => {
    expect(projectKeyFromPath('/projects')).toBeUndefined()
    expect(projectKeyFromPath('/projects/PRD/detail')).toBeUndefined()
    expect(projectKeyFromPath('/issues')).toBeUndefined()
    expect(projectKeyFromPath('/issues/PRD-1')).toBeUndefined()
  })
})
