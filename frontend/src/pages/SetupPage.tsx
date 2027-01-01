import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useMemo, useState } from 'react'
import { BrandMark } from '@/components/BrandMark'
import { ConditionsEditor, emptyCond } from '@/components/ConditionsEditor'
import { Field, SecretInput, SelectBox, SlackChannelInput } from '@/components/Field'
import { MultiSelect } from '@/components/MultiSelect'
import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { api, type Organisation, type RuleCondition, type UpdateOrgRequest, type User } from '@/lib/api'
import { errorMessage, passwordError, PROJECT_KEY_MESSAGE, PROJECT_KEY_RE } from '@/lib/errors'
import { useDebouncedValue } from '@/lib/use-debounced-value'
import { linearAdded } from '@/pages/IntegrationsPage'
import { slackAdded } from '@/pages/NotificationsPage'

const draftKey = 'bugdocket-setup-draft'
const dsnKey = 'bugdocket-setup-dsn'

const steps = [
  'you',
  'organisation',
  'team',
  'project',
  'dsn',
  'teams',
  'projects',
  'routing',
  'people',
  'notifications',
  'integrations',
  'later',
  'ready',
] as const

type Step = (typeof steps)[number]

const optional = new Set<Step>(['teams', 'projects', 'routing', 'people', 'notifications', 'integrations'])

type Draft = {
  name: string
  password: string
  confirm: string
  org_name: string
  team_name: string
  project_name: string
  project_key: string
  step: Step
}

const emptyDraft: Draft = {
  name: '',
  password: '',
  confirm: '',
  org_name: 'My team',
  team_name: 'Engineering',
  project_name: 'App',
  project_key: 'APP',
  step: 'you',
}

export function SetupPage() {
  const navigate = useNavigate()
  const qc = useQueryClient()
  const boot = useQuery({ queryKey: ['bootstrap'], queryFn: api.bootstrap })
  const [draft, setDraft] = useState<Draft>(() => readDraft())
  const [dsn, setDsn] = useState(() => sessionStorage.getItem(dsnKey) ?? '')
  const [created, setCreated] = useState(() => Boolean(sessionStorage.getItem(dsnKey)))
  const [error, setError] = useState('')
  const needsSetup = (boot.data?.needs_setup ?? true) && !created
  const step = currentStep(draft.step, needsSetup, boot.data?.onboarding_step)

  function set<K extends keyof Draft>(k: K, v: Draft[K]) {
    setDraft((d) => {
      const next = { ...d, [k]: v }
      writeDraft(next)
      return next
    })
  }

  async function go(next: Step) {
    setError('')
    try {
      if (!needsSetup && next !== 'you') {
        await api.setOnboardingStep(next)
        await qc.invalidateQueries({ queryKey: ['bootstrap'] })
      }
      set('step', next)
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Could not save this step')
    }
  }

  const setup = useMutation({
    mutationFn: () => {
      const passwordIssue = passwordError(draft.password)
      if (passwordIssue) {
        return Promise.reject(new Error(passwordIssue))
      }
      if (draft.password !== draft.confirm) {
        return Promise.reject(new Error('Passwords do not match.'))
      }
      if (draft.project_key && !PROJECT_KEY_RE.test(draft.project_key)) {
        return Promise.reject(new Error(PROJECT_KEY_MESSAGE))
      }
      return api.setup({
        name: draft.name,
        password: draft.password,
        org_name: draft.org_name,
        team_name: draft.team_name,
        project_name: draft.project_name,
        project_key: draft.project_key,
      })
    },
    onSuccess: async (res) => {
      sessionStorage.setItem(dsnKey, res.dsn)
      setDsn(res.dsn)
      setCreated(true)
      await qc.invalidateQueries({ queryKey: ['bootstrap'] })
      setDraft((d) => {
        const next = { ...d, step: 'dsn' as const, password: '', confirm: '', project_key: res.project_key || d.project_key }
        writeDraft(next)
        return next
      })
    },
  })

  const finish = useMutation({
    mutationFn: () => api.completeOnboarding(),
    onSuccess: async () => {
      sessionStorage.removeItem(dsnKey)
      await qc.invalidateQueries({ queryKey: ['bootstrap'] })
      navigate({ to: '/issues' })
    },
  })

  const index = steps.indexOf(step) + 1
  const canFinish = steps.indexOf(step) >= steps.indexOf('dsn')

  if (boot.isLoading) {
    return (
      <div className="mx-auto flex min-h-screen max-w-xl flex-col justify-center px-4">
        <p className="text-center text-sm text-muted-foreground">Loading…</p>
      </div>
    )
  }

  return (
    <div className="mx-auto flex min-h-screen max-w-xl flex-col justify-center px-4 py-8">
      <div className="mb-2 flex items-center justify-center gap-1.5 text-primary dark:text-foreground">
        <BrandMark tone="page" />
        <h1 className="text-[22px] leading-7 font-semibold tracking-tight">bugdocket</h1>
      </div>
      <p className="text-center text-sm text-muted-foreground">
        Step {index} of {steps.length} · {optional.has(step) ? 'Optional' : 'Required'}
      </p>
      <div className="mx-auto mt-2 mb-6 h-1 w-full max-w-xs overflow-hidden rounded-full bg-muted">
        <div className="h-full bg-primary" style={{ width: `${(index / steps.length) * 100}%` }} />
      </div>
      <Card>
        {step === 'you' ? (
          <YouStep draft={draft} set={set} error={error} onContinue={() => {
            const passwordIssue = passwordError(draft.password)
            if (passwordIssue) {
              setError(passwordIssue)
              return
            }
            if (draft.password !== draft.confirm) {
              setError('Passwords do not match.')
              return
            }
            void go('organisation')
          }} />
        ) : null}
        {step === 'organisation' ? (
          <OrganisationStep draft={draft} set={set} onBack={() => void go('you')} onContinue={() => void go('team')} />
        ) : null}
        {step === 'team' ? (
          <TeamStep draft={draft} set={set} onBack={() => void go('organisation')} onContinue={() => void go('project')} />
        ) : null}
        {step === 'project' ? (
          <ProjectStep
            draft={draft}
            set={set}
            pending={setup.isPending}
            error={setup.error ? errorMessage(setup.error, 'Could not create the install. Try again.') : undefined}
            onBack={() => void go('team')}
            onCreate={() => setup.mutate()}
          />
        ) : null}
        {step === 'dsn' ? (
          <DSNStep dsn={dsn} projectKey={draft.project_key} onContinue={() => void go('teams')} />
        ) : null}
        {step === 'teams' ? <TeamsStep onBack={() => void go('dsn')} onContinue={() => void go('projects')} onSkip={() => void go('projects')} /> : null}
        {step === 'projects' ? (
          <ProjectsStep onBack={() => void go('teams')} onContinue={() => void go('routing')} onSkip={() => void go('routing')} />
        ) : null}
        {step === 'routing' ? (
          <RoutingStep
            projectKey={draft.project_key}
            onBack={() => void go('projects')}
            onContinue={() => void go('people')}
            onSkip={() => void go('people')}
          />
        ) : null}
        {step === 'people' ? (
          <PeopleStep onBack={() => void go('routing')} onContinue={() => void go('notifications')} onSkip={() => void go('notifications')} />
        ) : null}
        {step === 'notifications' ? (
          <NotificationsStep
            onBack={() => void go('people')}
            onContinue={() => void go('integrations')}
            onSkip={() => void go('integrations')}
          />
        ) : null}
        {step === 'integrations' ? (
          <IntegrationsStep onBack={() => void go('notifications')} onContinue={() => void go('later')} onSkip={() => void go('later')} />
        ) : null}
        {step === 'later' ? <LaterStep onBack={() => void go('integrations')} onContinue={() => void go('ready')} /> : null}
        {step === 'ready' ? (
          <ReadyStep
            draft={draft}
            pending={finish.isPending}
            error={finish.error ? errorMessage(finish.error, 'Could not finish setup. Try again.') : undefined}
            onBack={() => void go('later')}
            onFinish={() => finish.mutate()}
          />
        ) : null}
      </Card>
      {error && step !== 'you' ? <p className="mt-3 text-center text-sm text-destructive">{error}</p> : null}
      {canFinish && step !== 'ready' ? (
        <div className="mt-4 grid gap-2">
          <button
            type="button"
            className="text-center text-sm text-muted-foreground underline-offset-4 hover:underline"
            disabled={finish.isPending}
            onClick={() => finish.mutate()}
          >
            Finish and go to Issues
          </button>
          {finish.error ? (
            <p className="text-center text-sm text-destructive">
              {errorMessage(finish.error, 'Could not finish setup. Try again.')}
            </p>
          ) : null}
        </div>
      ) : null}
    </div>
  )
}

function YouStep({
  draft,
  set,
  error,
  onContinue,
}: {
  draft: Draft
  set: <K extends keyof Draft>(k: K, v: Draft[K]) => void
  error: string
  onContinue: () => void
}) {
  return (
    <form
      className="grid gap-3"
      onSubmit={(e) => {
        e.preventDefault()
        onContinue()
      }}
    >
      <Header
        title="You"
        body="This account is the organisation owner. Choose a name and a password of at least 10 characters. The sign-in email stays admin@bugdocket until you change it in Account."
      />
      <Field label="Name">
        <Input required value={draft.name} onChange={(e) => set('name', e.target.value)} autoComplete="name" />
      </Field>
      <Field label="New password">
        <Input
          type="password"
          required
          minLength={10}
          value={draft.password}
          onChange={(e) => set('password', e.target.value)}
          autoComplete="new-password"
        />
      </Field>
      <Field label="Confirm password">
        <Input
          type="password"
          required
          minLength={10}
          value={draft.confirm}
          onChange={(e) => set('confirm', e.target.value)}
          autoComplete="new-password"
        />
      </Field>
      {error ? <p className="text-sm text-destructive">{error}</p> : null}
      <Button type="submit">Continue</Button>
    </form>
  )
}

function OrganisationStep({
  draft,
  set,
  onBack,
  onContinue,
}: {
  draft: Draft
  set: <K extends keyof Draft>(k: K, v: Draft[K]) => void
  onBack: () => void
  onContinue: () => void
}) {
  return (
    <form
      className="grid gap-3"
      onSubmit={(e) => {
        e.preventDefault()
        onContinue()
      }}
    >
      <Header
        title="Organisation"
        body="One install is one organisation. The name is only a label in the UI. You can rename it later in Settings → Organisation."
      />
      <Field label="Name">
        <Input required value={draft.org_name} onChange={(e) => set('org_name', e.target.value)} />
      </Field>
      <Nav onBack={onBack} />
    </form>
  )
}

function TeamStep({
  draft,
  set,
  onBack,
  onContinue,
}: {
  draft: Draft
  set: <K extends keyof Draft>(k: K, v: Draft[K]) => void
  onBack: () => void
  onContinue: () => void
}) {
  return (
    <form
      className="grid gap-3"
      onSubmit={(e) => {
        e.preventDefault()
        onContinue()
      }}
    >
      <Header
        title="First team"
        body="A team is a squad that owns projects and sees those issues. You need one now. This first team will own the first project. You can add more teams in a later step, or skip that and do it in Settings."
      />
      <Field label="Name">
        <Input required value={draft.team_name} onChange={(e) => set('team_name', e.target.value)} />
      </Field>
      <Nav onBack={onBack} />
    </form>
  )
}

function ProjectStep({
  draft,
  set,
  pending,
  error,
  onBack,
  onCreate,
}: {
  draft: Draft
  set: <K extends keyof Draft>(k: K, v: Draft[K]) => void
  pending: boolean
  error?: string
  onBack: () => void
  onCreate: () => void
}) {
  const [keyError, setKeyError] = useState('')
  return (
    <form
      className="grid gap-3"
      onSubmit={(e) => {
        e.preventDefault()
        if (!PROJECT_KEY_RE.test(draft.project_key)) {
          setKeyError(PROJECT_KEY_MESSAGE)
          return
        }
        setKeyError('')
        onCreate()
      }}
    >
      <Header
        title="First project"
        body="A project is a destination for issues. This first project is the default: every event lands here until a routing rule says otherwise. The key is the issue prefix, like APP-12. A Default ingest key is created with this install. You will copy its DSN on the next screen."
      />
      <Field label="Name">
        <Input required value={draft.project_name} onChange={(e) => set('project_name', e.target.value)} />
      </Field>
      <Field label="Project key">
        <Input
          required
          maxLength={6}
          value={draft.project_key}
          onChange={(e) => set('project_key', e.target.value.toUpperCase())}
        />
      </Field>
      <p className="text-sm text-muted-foreground">Team · {draft.team_name}</p>
      {keyError || error ? <p className="text-sm text-destructive">{keyError || error}</p> : null}
      <div className="flex gap-2">
        <Button type="button" variant="outline" onClick={onBack}>
          Back
        </Button>
        <Button type="submit" disabled={pending}>
          {pending ? 'Creating…' : 'Create install'}
        </Button>
      </div>
    </form>
  )
}

function DSNStep({ dsn, projectKey, onContinue }: { dsn: string; projectKey: string; onContinue: () => void }) {
  const keys = useQuery({ queryKey: ['ingest-keys'], queryFn: api.ingestKeys })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const value = keys.data?.[0]?.dsn || dsn || ''
  const key = projects.data?.find((p) => p.is_default)?.key || projectKey
  const loading = keys.isLoading || projects.isLoading
  return (
    <div className="grid gap-3">
      <Header
        title="Organisation DSN"
        body={`Paste this DSN into a Sentry SDK. The DSN does not choose a project. Events arrive on ${key} until a rule matches. You can copy it again later in Settings → Ingest keys → Default. Extra keys, internal reach, and key rotation stay in Settings → Ingest keys.`}
      />
      {keys.error || projects.error ? (
        <p className="text-sm text-destructive">
          {errorMessage(keys.error ?? projects.error, 'Could not load the organisation DSN. Try again.')}
        </p>
      ) : loading ? (
        <p className="text-sm text-muted-foreground">Loading DSN…</p>
      ) : value ? (
        <DSNBlock dsn={value} />
      ) : (
        <p className="text-sm text-destructive">The organisation DSN is missing. Copy it later from Settings → Ingest keys.</p>
      )}
      <Button type="button" onClick={onContinue}>
        Continue
      </Button>
    </div>
  )
}

function TeamsStep({ onBack, onContinue, onSkip }: StepNav) {
  const qc = useQueryClient()
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const [name, setName] = useState('')
  const create = useMutation({
    mutationFn: () => api.createTeam(name),
    onSuccess: () => {
      setName('')
      qc.invalidateQueries({ queryKey: ['teams'] })
    },
  })
  return (
    <div className="grid gap-3">
      <Header
        title="More teams"
        body="Add another squad if a second group should own its own projects. Skip if the first team is enough for now. Teams live in Settings → Teams."
      />
      <ItemList items={(teams.data ?? []).map((t) => t.name)} empty="No teams yet." />
      <form
        className="grid gap-3"
        onSubmit={(e) => {
          e.preventDefault()
          create.mutate()
        }}
      >
        <Field label="Name">
          <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Platform" />
        </Field>
        {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
        <Button type="submit" variant="outline" disabled={create.isPending || !name.trim()}>
          Add team
        </Button>
      </form>
      <OptionalNav onBack={onBack} onContinue={onContinue} onSkip={onSkip} />
    </div>
  )
}

function ProjectsStep({ onBack, onContinue, onSkip }: StepNav) {
  const qc = useQueryClient()
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const [name, setName] = useState('')
  const [key, setKey] = useState('')
  const [teamID, setTeamID] = useState('')
  const create = useMutation({
    mutationFn: () => api.createProject({ name, key, team_id: teamID || teams.data?.[0]?.id || '' }),
    onSuccess: () => {
      setName('')
      setKey('')
      qc.invalidateQueries({ queryKey: ['projects'] })
    },
  })
  return (
    <div className="grid gap-3">
      <Header
        title="More projects"
        body="Add a project when issues should land in a different bucket, for example Payments vs App. A second project does not receive events until a routing rule sends them there. Skip if the first project is enough. Projects live under Projects in the app."
      />
      <ItemList
        items={(projects.data ?? []).map((p) => `${p.key} · ${p.name}`)}
        empty="No projects yet."
      />
      <form
        className="grid gap-3"
        onSubmit={(e) => {
          e.preventDefault()
          create.mutate()
        }}
      >
        <Field label="Name">
          <Input value={name} onChange={(e) => setName(e.target.value)} placeholder="Payments" />
        </Field>
        <Field label="Key">
          <Input value={key} onChange={(e) => setKey(e.target.value.toUpperCase())} placeholder="PAY" maxLength={6} />
        </Field>
        <Field label="Team">
          <SelectBox
            value={teamID}
            onValueChange={setTeamID}
            options={[
              { value: '', label: 'First team' },
              ...(teams.data ?? []).map((t) => ({ value: t.id, label: t.name })),
            ]}
          />
        </Field>
        {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
        <Button type="submit" variant="outline" disabled={create.isPending || !name.trim() || !key.trim()}>
          Add project
        </Button>
      </form>
      <OptionalNav onBack={onBack} onContinue={onContinue} onSkip={onSkip} />
    </div>
  )
}

function RoutingStep({
  projectKey,
  onBack,
  onContinue,
  onSkip,
}: StepNav & { projectKey: string }) {
  const qc = useQueryClient()
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const rules = useQuery({ queryKey: ['routing-rules'], queryFn: api.routingRules })
  const [name, setName] = useState('')
  const [projectID, setProjectID] = useState('')
  const [conditions, setConditions] = useState<RuleCondition[]>([emptyCond()])
  const create = useMutation({
    mutationFn: () =>
      api.createRoutingRule({
        name,
        project_id: projectID,
        enabled: true,
        conditions: { all: conditions },
      }),
    onSuccess: () => {
      setName('')
      setProjectID('')
      setConditions([emptyCond()])
      qc.invalidateQueries({ queryKey: ['routing-rules'] })
    },
  })
  const oneProject = (projects.data ?? []).length <= 1
  return (
    <div className="grid gap-3">
      <Header
        title="Routing"
        body={
          oneProject
            ? `There is still only one project. Every event already lands on ${projectKey}. Skip this unless you add another project. Rules live in Settings → Routing.`
            : `First matching rule wins. No match goes to ${projectKey}. Rules apply to new events only. Production is already loud on the issue list; you do not need a rule to hide staging. You can skip this and write rules later in Settings → Routing.`
        }
      />
      <ItemList items={(rules.data ?? []).map((r) => r.name)} empty="No rules yet." />
      {oneProject ? null : (
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            create.mutate()
          }}
        >
          <Field label="Name">
            <Input value={name} onChange={(e) => setName(e.target.value)} />
          </Field>
          <Field label="Destination">
            <SelectBox
              aria-label="Destination"
              value={projectID}
              onValueChange={setProjectID}
              placeholder="Choose a project"
              options={[
                { value: '', label: 'Choose a project' },
                ...(projects.data ?? []).map((p) => ({ value: p.id, label: `${p.key} · ${p.name}` })),
              ]}
            />
          </Field>
          <ConditionsEditor conditions={conditions} onChange={setConditions} />
          {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
          <Button type="submit" variant="outline" disabled={create.isPending || !name.trim() || !projectID}>
            Add rule
          </Button>
        </form>
      )}
      <OptionalNav onBack={onBack} onContinue={onContinue} onSkip={onSkip} />
    </div>
  )
}

function PeopleStep({ onBack, onContinue, onSkip }: StepNav) {
  const qc = useQueryClient()
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const invites = useQuery({ queryKey: ['invites'], queryFn: api.invites })
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<User['role']>('member')
  const [teamIDs, setTeamIDs] = useState<string[]>([])
  const [inviteURL, setInviteURL] = useState<string | null>(null)
  const create = useMutation({
    mutationFn: () => {
      if (role === 'member' && teamIDs.length === 0) {
        return Promise.reject(new Error('Choose at least one team for this member.'))
      }
      return api.createInvite({ email, role, team_ids: teamIDs })
    },
    onSuccess: (inv) => {
      setInviteURL(`${window.location.origin}/invite/${inv.token}`)
      setEmail('')
      qc.invalidateQueries({ queryKey: ['invites'] })
    },
  })
  return (
    <div className="grid gap-3">
      <Header
        title="People"
        body="Invite teammates with a link. SMTP is not required: copy the link and send it yourself. Members see issues for their teams. Skip if you are the only person for now. Invites live in Settings → People."
      />
      <ItemList items={(invites.data ?? []).map((i) => i.email)} empty="No invites yet." />
      {inviteURL ? (
        <div className="grid gap-3">
          <p className="text-sm text-muted-foreground">Copy this now. We only show the token once.</p>
          <code className="break-all rounded-md bg-muted px-2 py-1 font-mono text-xs">{inviteURL}</code>
          <div className="flex gap-2">
            <Button type="button" variant="outline" onClick={() => navigator.clipboard.writeText(inviteURL)}>
              Copy link
            </Button>
            <Button type="button" variant="outline" onClick={() => setInviteURL(null)}>
              Invite another
            </Button>
          </div>
        </div>
      ) : (
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            create.mutate()
          }}
        >
          <Field label="Email">
            <Input type="email" value={email} onChange={(e) => setEmail(e.target.value)} />
          </Field>
          <Field label="Role">
            <SelectBox
              value={role}
              onValueChange={(v) => setRole(v as User['role'])}
              options={[
                { value: 'member', label: 'Member' },
                { value: 'owner', label: 'Owner' },
              ]}
            />
          </Field>
          <Field label="Teams">
            <MultiSelect
              placeholder="Select"
              options={(teams.data ?? []).map((t) => ({ value: t.id, label: t.name }))}
              value={teamIDs}
              onChange={setTeamIDs}
            />
          </Field>
          {create.error ? <p className="text-sm text-destructive">{create.error.message}</p> : null}
          <Button type="submit" variant="outline" disabled={create.isPending || !email.trim()}>
            Create invite
          </Button>
        </form>
      )}
      <OptionalNav onBack={onBack} onContinue={onContinue} onSkip={onSkip} />
    </div>
  )
}

function NotificationsStep({ onBack, onContinue, onSkip }: StepNav) {
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const [view, setView] = useState<'list' | 'picker' | 'slack'>('list')
  const added = slackAdded(org.data?.slack_bot_token)
  if (view === 'picker') {
    return (
      <div className="grid gap-3">
        <Header title="Notifications" body="Add a notification service. More services can land here later." />
        <PickerRow
          title="Slack"
          subtitle={added ? 'Already added' : 'Post to a channel on new issues and regressions.'}
          disabled={added}
          onClick={() => setView('slack')}
        />
        <p className="pt-1 text-xs text-muted-foreground">Coming later</p>
        <PickerRow title="Email" subtitle="Not available yet" disabled />
        <PickerRow title="Microsoft Teams" subtitle="Not available yet" disabled />
        <Button type="button" variant="outline" className="w-fit" onClick={() => setView('list')}>
          Back
        </Button>
      </div>
    )
  }
  if (view === 'slack' && org.data) {
    return <SlackSetup org={org.data} onDone={() => setView('list')} />
  }
  return (
    <div className="grid gap-3">
      <Header
        title="Notifications"
        body="Optional. Where bugdocket posts when issues are created or change. Skip to stay quiet. More services can land here later. Services live in Settings → Notifications. Per-project destinations and quiet environments are set later on each project."
      />
      <ItemList
        items={added ? [`Slack${org.data?.slack_channel_id ? ` · ${org.data.slack_channel_id}` : ''}`] : []}
        empty="No notification services yet."
      />
      <Button type="button" variant="outline" className="w-fit" onClick={() => setView('picker')}>
        Add service
      </Button>
      <OptionalNav onBack={onBack} onContinue={onContinue} onSkip={onSkip} />
    </div>
  )
}

function SlackSetup({ org, onDone }: { org: Organisation; onDone: () => void }) {
  const qc = useQueryClient()
  const [token, setToken] = useState(org.slack_bot_token ?? '')
  const [channel, setChannel] = useState(org.slack_channel_id ?? '')
  const lookup = useDebouncedValue(token.trim(), 300)
  const channels = useQuery({
    queryKey: ['slack-channels', lookup],
    queryFn: () => api.previewSlackChannels(lookup),
    enabled: lookup.startsWith('xoxb-'),
  })
  const save = useMutation({
    mutationFn: () => api.updateOrg(orgPatch(org, { slack_bot_token: token, slack_channel_id: channel })),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['org'] })
      onDone()
    },
  })
  return (
    <form
      className="grid gap-3"
      onSubmit={(e) => {
        e.preventDefault()
        save.mutate()
      }}
    >
      <Header title="Notifications" body="Paste the bot token and the default destination. Extra notify flags and message fields stay in Settings → Notifications." />
      <Field label="Bot token">
        <SecretInput secret="bot token" value={token} onChange={setToken} placeholder="xoxb-…" />
      </Field>
      <Field label="Default channel">
        <SlackChannelInput
          value={channel}
          onChange={setChannel}
          placeholder="C… or #alerts"
          channels={channels.data ?? []}
          listId="setup-slack-channels"
        />
      </Field>
      {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
      <div className="flex gap-2">
        <Button type="button" variant="outline" onClick={onDone}>
          Back
        </Button>
        <Button type="submit" disabled={save.isPending}>
          Save
        </Button>
      </div>
    </form>
  )
}

function IntegrationsStep({ onBack, onContinue, onSkip }: StepNav) {
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const [view, setView] = useState<'list' | 'picker' | 'linear'>('list')
  const added = linearAdded(org.data?.linear_api_key)
  if (view === 'picker') {
    return (
      <div className="grid gap-3">
        <Header title="Integrations" body="Add an issue tracker. More trackers can land here later." />
        <PickerRow
          title="Linear"
          subtitle={added ? 'Already added' : 'File a bugdocket issue into a tracker team. Uses a personal API key.'}
          disabled={added}
          onClick={() => setView('linear')}
        />
        <p className="pt-1 text-xs text-muted-foreground">Coming later</p>
        <PickerRow title="Jira" subtitle="Not available yet" disabled />
        <PickerRow title="GitHub" subtitle="Not available yet" disabled />
        <Button type="button" variant="outline" className="w-fit" onClick={() => setView('list')}>
          Back
        </Button>
      </div>
    )
  }
  if (view === 'linear' && org.data) {
    return <LinearSetup org={org.data} onDone={() => setView('list')} />
  }
  return (
    <div className="grid gap-3">
      <Header
        title="Integrations"
        body="Optional. Where bugdocket files an issue. Skip if you do not file issues out of bugdocket. More trackers can land here later. Trackers live in Settings → Integrations. Mapping a project to a tracker happens later on that project. File stays hidden until that mapping exists."
      />
      <ItemList
        items={added ? [`Linear${org.data?.linear_team_name ? ` · ${org.data.linear_team_name}` : ''}`] : []}
        empty="No issue trackers yet."
      />
      <Button type="button" variant="outline" className="w-fit" onClick={() => setView('picker')}>
        Add integration
      </Button>
      <OptionalNav onBack={onBack} onContinue={onContinue} onSkip={onSkip} />
    </div>
  )
}

function LinearSetup({ org, onDone }: { org: Organisation; onDone: () => void }) {
  const qc = useQueryClient()
  const [key, setKey] = useState(org.linear_api_key ?? '')
  const [team, setTeam] = useState(org.linear_team_id ?? '')
  const lookup = useDebouncedValue(key.trim(), 300)
  const teams = useQuery({
    queryKey: ['linear-teams', lookup],
    queryFn: () => api.previewLinearTeams(lookup),
    enabled: lookup !== '',
  })
  const save = useMutation({
    mutationFn: () => api.updateOrg(orgPatch(org, { linear_api_key: key, linear_team_id: team })),
    onSuccess: () => {
      qc.invalidateQueries({ queryKey: ['org'] })
      onDone()
    },
  })
  const teamsReady = lookup !== '' && key.trim() === lookup && teams.isSuccess
  return (
    <form
      className="grid gap-3"
      onSubmit={(e) => {
        e.preventDefault()
        save.mutate()
      }}
    >
      <Header
        title="Integrations"
        body="Paste the API key, then pick the default team. Comment sync and project mapping stay in Settings."
      />
      <Field label="API key">
        <SecretInput
          secret="API key"
          value={key}
          onChange={(value) => {
            setKey(value)
            if (value.trim() !== key.trim()) setTeam('')
          }}
          placeholder="lin_api_…"
        />
      </Field>
      <Field label="Default team">
        <SelectBox
          aria-label="Default team"
          value={team}
          onValueChange={setTeam}
          disabled={!teamsReady}
          options={[
            { value: '', label: 'None' },
            ...(teams.data ?? []).map((t) => ({ value: t.id, label: t.name })),
          ]}
        />
      </Field>
      {save.error ? <p className="text-sm text-destructive">{save.error.message}</p> : null}
      <div className="flex gap-2">
        <Button type="button" variant="outline" onClick={onDone}>
          Back
        </Button>
        <Button type="submit" disabled={save.isPending}>
          Save
        </Button>
      </div>
    </form>
  )
}

function LaterStep({ onBack, onContinue }: { onBack: () => void; onContinue: () => void }) {
  return (
    <div className="grid gap-3">
      <Header
        title="Later in Settings"
        body="The install works with what you have set. These stay in Settings whenever you want them."
      />
      <ul className="grid gap-2 text-sm text-muted-foreground">
        <li>Extra ingest keys, reach, and revoke · Settings → Ingest keys</li>
        <li>Grouping rewrite and fingerprint rules · Settings → Grouping</li>
        <li>Extra notify flags and message fields · Settings → Notifications</li>
        <li>Per-project notification destination and quiet environments · Project → Notifications</li>
        <li>Comment sync, team override, and project mapping for an issue tracker · Settings → Integrations, Team, Project</li>
        <li>Personal API tokens · Account → API tokens</li>
        <li>Your sign-in email · Account → Profile</li>
      </ul>
      <div className="flex gap-2">
        <Button type="button" variant="outline" onClick={onBack}>
          Back
        </Button>
        <Button type="button" onClick={onContinue}>
          Continue
        </Button>
      </div>
    </div>
  )
}

function ReadyStep({
  draft,
  pending,
  error,
  onBack,
  onFinish,
}: {
  draft: Draft
  pending: boolean
  error?: string
  onBack: () => void
  onFinish: () => void
}) {
  const org = useQuery({ queryKey: ['org'], queryFn: api.org })
  const teams = useQuery({ queryKey: ['teams'], queryFn: api.teams })
  const projects = useQuery({ queryKey: ['projects'], queryFn: api.projects })
  const invites = useQuery({ queryKey: ['invites'], queryFn: api.invites })
  const first = projects.data?.find((p) => p.is_default) ?? projects.data?.find((p) => p.key === draft.project_key) ?? projects.data?.[0]
  const projectKey = first?.key ?? draft.project_key
  return (
    <div className="grid gap-3">
      <Header
        title="Ready"
        body={`${projectKey} is the default project. Paste the DSN if you have not already. The issue list opens on production.`}
      />
      <dl className="grid gap-1 text-sm">
        <Summary label="Organisation" value={org.data?.name ?? draft.org_name} />
        <Summary label="Team" value={(teams.data ?? []).map((t) => t.name).join(', ') || draft.team_name} />
        <Summary label="Project" value={first ? `${first.key} · ${first.name}` : `${draft.project_key} · ${draft.project_name}`} />
        <Summary label="DSN" value="Default key created" />
        <Summary label="Notifications" value={slackAdded(org.data?.slack_bot_token) ? 'Added' : 'Skipped'} />
        <Summary label="Integrations" value={linearAdded(org.data?.linear_api_key) ? 'Added' : 'Skipped'} />
        <Summary label="People" value={invites.data?.length ? `${invites.data.length} invite${invites.data.length === 1 ? '' : 's'}` : 'Skipped'} />
      </dl>
      {error ? <p className="text-sm text-destructive">{error}</p> : null}
      <div className="flex gap-2">
        <Button type="button" variant="outline" onClick={onBack}>
          Back
        </Button>
        <Button type="button" disabled={pending} onClick={onFinish}>
          Go to Issues
        </Button>
      </div>
    </div>
  )
}

type StepNav = { onBack: () => void; onContinue: () => void; onSkip: () => void }

function Header({ title, body }: { title: string; body: string }) {
  return (
    <div className="grid gap-2">
      <h2 className="text-xl font-semibold tracking-tight">{title}</h2>
      <p className="text-sm text-muted-foreground">{body}</p>
    </div>
  )
}

function Nav({ onBack }: { onBack: () => void }) {
  return (
    <div className="flex gap-2">
      <Button type="button" variant="outline" onClick={onBack}>
        Back
      </Button>
      <Button type="submit">Continue</Button>
    </div>
  )
}

function OptionalNav({ onBack, onContinue, onSkip }: StepNav) {
  return (
    <div className="flex flex-wrap gap-2">
      <Button type="button" variant="outline" onClick={onSkip}>
        Skip for now
      </Button>
      <Button type="button" variant="outline" onClick={onBack}>
        Back
      </Button>
      <Button type="button" onClick={onContinue}>
        Continue
      </Button>
    </div>
  )
}

function ItemList({ items, empty }: { items: string[]; empty: string }) {
  if (!items.length) return <p className="text-sm text-muted-foreground">{empty}</p>
  return (
    <ul className="grid gap-1 text-sm">
      {items.map((item) => (
        <li key={item}>{item}</li>
      ))}
    </ul>
  )
}

function PickerRow({
  title,
  subtitle,
  disabled,
  onClick,
}: {
  title: string
  subtitle: string
  disabled?: boolean
  onClick?: () => void
}) {
  return (
    <button
      type="button"
      disabled={disabled}
      onClick={onClick}
      className="rounded-md border border-border px-3 py-2 text-left text-sm hover:bg-muted disabled:pointer-events-none disabled:opacity-50"
    >
      <span className="block font-medium">{title}</span>
      <span className="block text-xs text-muted-foreground">{subtitle}</span>
    </button>
  )
}

function Summary({ label, value }: { label: string; value: string }) {
  return (
    <div className="flex justify-between gap-3">
      <dt className="text-muted-foreground">{label}</dt>
      <dd>{value}</dd>
    </div>
  )
}

function DSNBlock({ dsn }: { dsn: string }) {
  const [copied, setCopied] = useState(false)
  const snippets = useMemo(
    () => [
      { label: 'Python', text: `import sentry_sdk\nsentry_sdk.init(dsn="${dsn}")` },
      { label: 'JavaScript', text: `Sentry.init({ dsn: "${dsn}" })` },
      { label: 'Go', text: `sentry.Init(sentry.ClientOptions{\n    Dsn: "${dsn}",\n})` },
    ],
    [dsn],
  )
  return (
    <div className="grid gap-2">
      <p className="text-sm font-medium">DSN</p>
      <code className="break-all rounded-md bg-muted px-2 py-1 font-mono text-xs">{dsn}</code>
      <Button
        size="sm"
        variant="outline"
        className="w-fit"
        type="button"
        onClick={async () => {
          await navigator.clipboard.writeText(dsn)
          setCopied(true)
        }}
      >
        {copied ? 'Copied' : 'Copy DSN'}
      </Button>
      {snippets.map((s) => (
        <div key={s.label} className="grid gap-1">
          <p className="text-sm font-medium">{s.label}</p>
          <pre className="overflow-auto rounded-md bg-muted p-3 font-mono text-xs">{s.text}</pre>
        </div>
      ))}
    </div>
  )
}

function orgPatch(org: Organisation, patch: Partial<UpdateOrgRequest>): UpdateOrgRequest {
  return {
    name: org.name,
    default_project_id: org.default_project_id,
    linear_api_key: org.linear_api_key,
    linear_team_id: org.linear_team_id ?? '',
    slack_bot_token: org.slack_bot_token,
    slack_channel_id: org.slack_channel_id,
    slack_notify_resolved: org.slack_notify_resolved,
    slack_notify_assigned: org.slack_notify_assigned,
    slack_notify_muted: org.slack_notify_muted,
    slack_notify_commented: org.slack_notify_commented,
    slack_message_fields: org.slack_message_fields,
    linear_sync_comments: org.linear_sync_comments,
    linear_poll_interval_seconds: org.linear_poll_interval_seconds,
    ...patch,
  }
}

function isStep(value: string): value is Step {
  return (steps as readonly string[]).includes(value)
}

function currentStep(draft: Step, needsSetup: boolean, saved?: string): Step {
  if (needsSetup) return draft === 'dsn' || steps.indexOf(draft) > steps.indexOf('project') ? 'you' : draft
  if (saved && isStep(saved)) return saved
  return steps.indexOf(draft) >= steps.indexOf('dsn') ? draft : 'dsn'
}

function readDraft(): Draft {
  try {
    const raw = sessionStorage.getItem(draftKey)
    if (!raw) return emptyDraft
    return { ...emptyDraft, ...(JSON.parse(raw) as Partial<Draft>) }
  } catch {
    return emptyDraft
  }
}

function writeDraft(draft: Draft) {
  const { password: _password, confirm: _confirm, ...safe } = draft
  sessionStorage.setItem(draftKey, JSON.stringify(safe))
}
