import { createRoot } from 'react-dom/client'
import { useState, useEffect, useRef, type ReactNode } from 'react'
import {
  Minus,
  PanelRight,
  LayoutGrid,
  Box,
  Layers,
  Network,
  Database,
  Hammer,
  TerminalSquare,
  Activity,
  Settings2,
  BookOpen,
  ChevronRight,
  ChevronDown,
  Search,
  RefreshCw,
  Play,
  Plus,
  ArrowDownToLine,
  Trash2,
  Square,
  Skull,
  ScrollText,
  Info,
  Tag,
  Upload,
  Monitor,
  Check,
  Cpu,
  MemoryStick,
  HardDrive,
  X,
  ExternalLink,
  ArrowRight,
  Plug,
  Zap,
  Server,
  LoaderCircle,
} from 'lucide-react'
import '@fontsource-variable/inter'
import '../../shared/tokens.css'
import './style.css'
import {
  api,
  uid,
  name,
  stats,
  tag,
  ports,
  size,
  bytes,
  type Entry,
  type State,
  type Row,
  type Request,
} from './api'
import { Form, Settings, title } from './Forms'
import { Console } from './Console'
const pages = {
  Overview: LayoutGrid,
  Containers: Box,
  Images: Layers,
  Networks: Network,
  Volumes: Database,
  Builds: Hammer,
  Terminal: TerminalSquare,
  Activity,
  Settings: Settings2,
  Documentation: BookOpen,
}
type Page = keyof typeof pages
const routes = Object.keys(pages) as Page[]
const actions = {
  Containers: 'run',
  Images: 'pull',
  Volumes: 'create-volume',
  Networks: 'create-network',
  Builds: 'build',
}
const running = (c: Row) => c.State === 'running'
const matches = (c: Row, n: string) => (c.Networks ?? []).includes(n)
const time = (t: string) =>
  new Date(t).toLocaleString(undefined, {
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
const pct = (a: number, b: number) =>
  Number.isFinite(a) && b > 0 ? Math.max(0, Math.min(100, (a * 100) / b)) : undefined
const Icon = ({ children, color = 'blue' }: { children: ReactNode; color?: string }) => (
  <span className={'icon ' + color}>{children}</span>
)
function History({ list, small = false }: { list: Entry[]; small?: boolean }) {
  return list.length ? (
    <div className="history">
      {list.map((r, i) => (
        <div key={i} className="event">
          <span className={r.Result === 'Succeeded' ? 'ok' : 'warn'}>
            {r.Result === 'Succeeded' ? <Check /> : <Info />}
          </span>
          <div className="min-w-0 grow">
            <strong>{title(r.Action)}</strong>
            <p className="truncate" title={r.Target}>
              {r.Target || r.Result}
            </p>
            {small && <small>{time(r.At)}</small>}
          </div>
          {!small && (
            <>
              <p>{r.Result}</p>
              <small>{time(r.At)}</small>
            </>
          )}
        </div>
      ))}
    </div>
  ) : (
    <p className="py-4">Completed operations will appear here.</p>
  )
}
function Resources({ s }: { s: State }) {
  const { Host: h, Store: d } = s.Info
  const cpu = s.Stats?.map((x) => parseFloat(x.cpu_percent ?? x.CPU ?? x.cpu))
  const total = cpu?.length
    ? cpu.reduce((a, b) => a + b, 0)
    : s.Containers && !s.Containers.some(running) && !s.Problem
      ? 0
      : NaN
  const rows: [
    [typeof Cpu, string, number | undefined, string],
    ...Array<[typeof Cpu, string, number | undefined, string]>,
  ] = [
    [Cpu, 'Container CPU', pct(total, 100 * h.CPUs), h.CPUs + ' cores'],
    [
      MemoryStick,
      'Runtime memory',
      pct(h.MemTotal - h.MemFree, h.MemTotal),
      size(h.MemTotal - h.MemFree) + ' / ' + size(h.MemTotal),
    ],
    [
      HardDrive,
      'Storage disk',
      pct(d.GraphRootUsed, d.GraphRootAllocated),
      size(d.GraphRootUsed) + ' / ' + size(d.GraphRootAllocated),
    ],
  ]
  return (
    <section>
      <h3>Resources</h3>
      {rows.map(([I, n, v, details]) => (
        <div key={n} className="meter">
          <div className="line">
            <span>
              <I />
              {n}
            </span>
            <b>{v === undefined ? '—' : v.toFixed(1) + '%'}</b>
          </div>
          <div className="track">{v !== undefined && <i style={{ width: v + '%' }} />}</div>
          <small>{v === undefined ? 'Metric unavailable' : details}</small>
        </div>
      ))}
    </section>
  )
}
function Topology({ s, inspect, focus }: { s: State; inspect: (q: Request) => void; focus?: string }) {
  const nets = s.Networks?.filter((n) => !focus || focus === name(n)) ?? []
  const cs = s.Containers ?? []
  const attached = nets.filter((n) => cs.some((c) => matches(c, name(n))))
  const visible = focus ? nets : attached.length ? attached : nets
  return (
    <div className="canvas">
      {visible.map((n) => {
        const nodes = cs.filter((c) => matches(c, name(n)))
        return (
          <div className="tree" key={name(n)}>
            <button
              className="node parent"
              onClick={() => inspect({ Action: 'inspect-network', Name: name(n) })}
            >
              <div className="eyebrow line">
                Network <span>{n.driver ?? n.Driver}</span>
              </div>
              <div>
                <Icon>
                  <Network />
                </Icon>
                <strong>{name(n)}</strong>
              </div>
              <p>
                {n.subnets?.[0]?.subnet ?? n.Subnets?.[0]?.Subnet ?? 'Runtime assigned'} · {nodes.length}{' '}
                attached
              </p>
            </button>
            {nodes.length > 0 && (
              <div className="children">
                {nodes.map((c) => (
                  <div className="branch" key={name(c)}>
                    <button
                      className="node"
                      onClick={() => inspect({ Action: 'inspect', Name: name(c) })}
                    >
                      <div className="eyebrow line">
                        Container <span className={running(c) ? 'ok' : ''}>{c.State}</span>
                      </div>
                      <div>
                        <Icon color="amber">
                          <Box />
                        </Icon>
                        <strong>{name(c)}</strong>
                      </div>
                      <p>{c.Image}</p>
                      {ports(c) && <small>{ports(c)}</small>}
                    </button>
                  </div>
                ))}
              </div>
            )}
          </div>
        )
      })}
      {!visible.length && <p>No network configurations found.</p>}
      {!focus && cs.some((c) => !nets.some((n) => matches(c, name(n)))) && (
        <p className="mt-4">
          Containers without a listed network ·{' '}
          {cs
            .filter((c) => !nets.some((n) => matches(c, name(n))))
            .map(name)
            .join(', ')}
        </p>
      )}
    </div>
  )
}
function Docs() {
  return (
    <div className="stack docs">
      <section className="panel stack">
        <h2>Run your first container</h2>
        <p>
          On Windows choose Set up Gocker. On Linux and macOS use Podman 4.9 or newer. Linux runs as your
          regular user. On macOS start the machine from Settings.
        </p>
        <h3>1. Pull an image</h3>
        <p>
          Open Images → Pull image. Enter docker.io/library/alpine:3.21 and wait for the registry to
          finish.
        </p>
        <h3>2. Add local resources</h3>
        <p>
          Create a network named lab and a volume named data. In Images, select Run, name the container
          demo, choose lab, and mount data at /data. Use the command below.
        </p>
        <pre>sh -c "echo ready &amp;&amp; sleep 3600"</pre>
        <h3>3. Inspect and connect</h3>
        <p>
          Open Containers → Logs to see ready. Choose Terminal for a shell inside demo. Ctrl+Shift+C/V
          copies and pastes. On macOS use Command+C/V.
        </p>
        <h3>4. Continue in the CLI</h3>
        <pre>{'gocker list\ngocker inspect demo\ngocker stop demo\ngocker rm demo'}</pre>
        <p>
          Named volumes persist after container removal. Back up important files before deleting a
          volume.
        </p>
      </section>
      <section className="panel stack">
        <h3>Build and publish</h3>
        <p>
          Open Builds, choose a trusted folder and a Dockerfile within it, and use a full repository name
          and tag. Add one KEY=value per line. Never pass secrets in build arguments. For private
          registries, sign in under Settings.
        </p>
        <button onClick={() => api.Open('github')}>
          Project on GitHub <ExternalLink />
        </button>
      </section>
    </div>
  )
}
type Job = { id: string; q: Request; text: string; pending: boolean; error?: string }
function WindowControls() {
  return (
    <div className="win-buttons">
      <button aria-label="Minimize" onClick={() => window.runtime.WindowMinimise()}>
        <Minus />
      </button>
      <button aria-label="Maximize or restore" onClick={() => window.runtime.WindowToggleMaximise()}>
        <Square />
      </button>
      <button aria-label="Close Gocker" onClick={() => window.runtime.Quit()}>
        <X />
      </button>
    </div>
  )
}
function App() {
  const [compact, collapse] = useState(false)
  const [term, find] = useState('')
  const palette = useRef<HTMLDialogElement>(null)
  const choices = routes.filter((p) => p.toLowerCase().includes(term.trim().toLowerCase()))
  function jump(p: Page) {
    palette.current?.close()
    go(p)
  }
  function openSearch() {
    find('')
    palette.current?.showModal()
    palette.current?.querySelector('input')?.focus()
  }

  const [s, set] = useState<State>(),
    [page, route] = useState<Page>('Overview'),
    [filter, setFilter] = useState('All'),
    [query, search] = useState(''),
    [form, edit] = useState<Request>(),
    [job, show] = useState<Job>(),
    [notice, notify] = useState(''),
    [loading, busy] = useState(false),
    [network, select] = useState(''),
    [sessions, tabs] = useState<{ id: string; name: string }[]>([]),
    [selected, activate] = useState('')
  const lock = useRef(false),
    checked = useRef(false),
    log = useRef<HTMLPreElement>(null)
  async function refresh() {
    if (lock.current) return
    lock.current = true
    busy(true)
    try {
      const state = await api.Snapshot()
      set(state)
      if (!checked.current && state.Config.Updates) {
        checked.current = true
        api
          .Update()
          .then((x) => {
            if (x.startsWith('Update')) notify(x)
          })
          .catch(() => {})
      }
    } catch (e) {
      notify(String(e))
    } finally {
      lock.current = false
      busy(false)
    }
  }
  useEffect(() => {
    refresh()
    const timer = setInterval(refresh, (s?.Config.Refresh || 5) * 1000)
    return () => clearInterval(timer)
  }, [s?.Config.Refresh])
  useEffect(() => {
    if (!notice) return
    const t = setTimeout(() => notify(''), 7000)
    return () => clearTimeout(t)
  }, [notice])
  useEffect(() => {
    if (log.current && job?.pending) log.current.scrollTop = log.current.scrollHeight
  }, [job?.text])
  useEffect(() => {
    const fn = (e: KeyboardEvent) => {
      if (
        (e.ctrlKey || e.metaKey) &&
        e.key.toLowerCase() === 'k' &&
        !form &&
        !job &&
        page !== 'Terminal'
      ) {
        e.preventDefault()
        openSearch()
      }
      if (e.key === 'Escape') {
        if (!job?.pending) show(undefined)
        edit(undefined)
      }
    }
    window.addEventListener('keydown', fn)
    return () => window.removeEventListener('keydown', fn)
  }, [job, form, page])
  function go(p: Page) {
    route(p)
    search('')
    setFilter('All')
    select('')
  }
  async function run(q: Request) {
    edit(undefined)
    const id = uid(),
      decoder = new TextDecoder()
    show({ id, q, text: '', pending: true })
    const off = window.runtime.EventsOn('output:' + id, (b) => {
      const text = decoder.decode(bytes(b), { stream: true })
      show((prev) => (prev?.id === id ? { ...prev, text: (prev.text + text).slice(-300000) } : prev))
    })
    let error = ''
    try {
      error = (await api.Execute(id, q))?.Message || ''
    } catch (e) {
      error = String(e)
    } finally {
      off()
      show((prev) => {
        if (prev?.id !== id) return prev
        let text = prev.text + decoder.decode()
        if (q.Action.startsWith('inspect')) {
          try {
            text = JSON.stringify(JSON.parse(text), null, 2)
          } catch {}
        }
        return { ...prev, text, pending: false, error }
      })
      refresh()
    }
  }
  function shell(name = '') {
    const id = uid()
    tabs((v) => [...v, { id, name }])
    activate(id)
    go('Terminal')
  }
  if (!s)
    return (
      <div className="ambient start">
        {navigator.userAgent.includes('Windows') && <WindowControls />}
        <div className="glass p-8">
          <h2>Gocker Desktop</h2>
          <p>{notice || 'Connecting to the local engine…'}</p>
        </div>
      </div>
    )
  const cs = s.Containers ?? [],
    images = s.Images ?? [],
    nets = s.Networks ?? [],
    vols = s.Volumes ?? [],
    history = s.History ?? [],
    online = !s.Problem
  const active = cs.filter(running),
    keys = ['Containers', 'Images', 'Networks', 'Volumes'] as const
  const items = { Containers: cs, Images: images, Networks: nets, Volumes: vols }
  const current = page in items ? (page as (typeof keys)[number]) : undefined
  const action = page in actions ? actions[page as keyof typeof actions] : ''
  const visible = current
    ? items[current].filter(
        (c) =>
          [name(c), c.Image, tag(c), c.Id, c.ID, ...(c.RepoTags ?? [])]
            .join(' ')
            .toLowerCase()
            .includes(query.toLowerCase()) &&
          (page !== 'Containers' || filter === 'All' || (filter === 'Running') === running(c)),
      )
    : []
  const setup = (
    <section className={'panel stack bootstrap' + (online ? '' : ' onboarding')}>
      {!online && (
        <>
          <img
            className="engine-art"
            src={new URL('../../shared/engine.svg', import.meta.url).href}
            alt=""
          />
          <span className="eyebrow">Getting started</span>
        </>
      )}
      <div className="line">
        <h3>{online ? 'Runtime connection' : 'Set up the local engine'}</h3>
      </div>
      {s.Problem && !s.Problem.startsWith('Podman is missing') && (
        <p className="error break-words">{s.Problem}</p>
      )}
      <p>
        {s.Platform === 'linux'
          ? 'Use rootless Podman 4.9+ with subordinate user IDs and cgroups v2. The Linux package installs the runtime dependency.'
          : s.Platform === 'windows'
            ? 'Gocker uses WSL2 to run Linux containers. Setup downloads a verified Podman client if needed. If Windows requests approval or a restart, finish installation and run setup again.'
            : 'Install Podman 4.9+ and enable ' +
              'virtualization' +
              '. Setup creates the rootless gocker machine if needed, starts it and checks the connection. The first run downloads a Linux image.'}
      </p>
      <div className="flex gap-2 flex-wrap">
        {s.Platform !== 'windows' && (
          <button onClick={() => api.Open('podman')}>
            Install Podman <ExternalLink />
          </button>
        )}
        {s.Platform === 'windows' && <button onClick={() => api.Open('wsl')}>WSL2 guide</button>}
        {s.Platform !== 'linux' &&
          (!online ? (
            <button className="primary" onClick={() => run({ Action: 'setup' })}>
              {s.Platform === 'windows' ? 'Set up Gocker' : 'Set up and start VM'}
            </button>
          ) : (
            <button onClick={() => edit({ Action: 'stop-vm' })}>Stop VM</button>
          ))}
        <button onClick={refresh}>Test connection</button>
      </div>
    </section>
  )
  function row(r: Row) {
    const n = page === 'Images' ? tag(r) : name(r),
      metric = stats(s!, r)
    const op = (a: string, I: typeof Box, desc = title(a), direct = false) => {
      const q: Request =
        page === 'Networks' && ['connect', 'disconnect'].includes(a)
          ? { Action: a, Network: n }
          : ['push', 'run'].includes(a)
            ? { Action: a, Image: n }
            : { Action: a, Name: n }
      return (
        <button title={desc} aria-label={desc} onClick={() => (direct ? run(q) : edit(q))}>
          <I />
        </button>
      )
    }
    const I = pages[page]
    const linked = cs.filter((c) => (page === 'Networks' ? matches(c, n) : (c.Mounts ?? []).includes(n)))
    return (
      <article key={n} className="resource">
        <div className="line">
          <div className="flex gap-3 items-center min-w-0">
            <Icon>
              <I />
            </Icon>
            <div className="min-w-0">
              <strong className="truncate block" title={n}>
                {n}
              </strong>
              <p className="truncate">
                {page === 'Containers'
                  ? r.Image
                  : page === 'Images'
                    ? size(r.Size)
                    : page === 'Networks'
                      ? (r.driver ?? r.Driver)
                      : (r.Usage ?? 'Usage unavailable')}
              </p>
            </div>
          </div>
          <div className="buttons">
            {page === 'Containers' && (
              <>
                {running(r) ? (
                  <>
                    {op('stop', Square)}
                    {op('restart', RefreshCw)}
                    {op('kill', Skull)}
                    <button title="Open terminal" onClick={() => shell(n)}>
                      <TerminalSquare />
                    </button>
                  </>
                ) : (
                  op('start', Play, 'Start', true)
                )}
                {op('logs', ScrollText, 'Logs', true)}
                {op('inspect', Info, 'Inspect', true)}
                {!running(r) && op('rm', Trash2)}
              </>
            )}
            {page === 'Images' && (
              <>
                {op('run', Play)}
                {op('tag', Tag)}
                {op('push', Upload)}
                {op('inspect-image', Info, 'Inspect layers', true)}
                {op('remove-image', Trash2)}
              </>
            )}
            {page === 'Networks' && (
              <>
                {op('connect', Plug)}
                {linked.length > 0 && op('disconnect', X)}
                {op('inspect-network', Info, 'Inspect network', true)}
                {!linked.length && op('remove-network', Trash2)}
              </>
            )}
            {page === 'Volumes' && (
              <>
                {op('inspect-volume', Info, 'Inspect volume', true)}
                {!linked.length && op('remove-volume', Trash2)}
              </>
            )}
          </div>
        </div>
        {page === 'Containers' && (
          <div className="meta">
            <span className={running(r) ? 'ok' : ''}>{r.State}</span>
            <span>{ports(r)}</span>
            {running(r) && (
              <span>
                CPU {metric?.cpu_percent ?? metric?.CPU ?? '—'} · RAM{' '}
                {metric?.mem_usage ?? metric?.MemUsage ?? '—'}
              </span>
            )}
          </div>
        )}
        {page === 'Images' && (
          <p className="mono break-all">{r.RepoTags?.join(' · ') || String(r.Id).slice(0, 20)}</p>
        )}
        {page === 'Networks' && (
          <>
            <button onClick={() => select(n)} className="link">
              View topology <ArrowRight />
            </button>
            {linked.map((c) => (
              <p key={name(c)}>
                {name(c)} · {c.Addresses?.[n] || 'No assigned IP'} {ports(c)}
              </p>
            ))}
          </>
        )}
        {page === 'Volumes' && <p>Attached to {linked.map(name).join(', ') || 'no containers'}</p>}
      </article>
    )
  }
  return (
    <div className={'ambient desktop ' + s.Config.Appearance}>
      <div className="shell">
        <nav>
          <div className="brand">
            <img src={new URL('../../shared/mark.svg', import.meta.url).href} width="31" />
            Gocker
          </div>
          <div className="navlist">
            {routes.map((p, i) => {
              const I = pages[p]
              return (
                <div key={p} className={i === 8 ? 'mt-auto' : ''}>
                  {[0, 5].includes(i) && <div className="eyebrow">{i ? 'Developer' : 'Workspace'}</div>}
                  <button className={p === page ? 'active' : ''} onClick={() => go(p)}>
                    <I />
                    {p}
                    {p === 'Containers' && online && <small>{cs.length}</small>}
                  </button>
                </div>
              )
            })}
          </div>
          <button className="profile" onClick={() => go('Settings')}>
            <Icon>
              <Server />
            </Icon>
            <div>
              <b>Local engine</b>
              <p>v{s.Version}</p>
            </div>
            <ChevronRight />
          </button>
        </nav>
        <main>
          <header className={'line bar ' + s.Platform}>
            <div className="crumb">
              <Monitor /> Local <ChevronRight /> <b>{page}</b>
            </div>
            <div className="flex items-center gap-3">
              <button className="jump" onClick={openSearch} title="Go to a page">
                <Search /> <span>Jump to</span>
                {page !== 'Terminal' && <kbd>Ctrl K</kbd>}
              </button>
              <span className={'status ' + (online ? 'good' : '')}>
                {online ? 'Connected' : 'Offline'}
              </span>
              <button title="Refresh" onClick={refresh}>
                <RefreshCw className={loading ? 'spin' : ''} />
              </button>
              <button
                className="inspect-toggle"
                title="Toggle engine details"
                aria-pressed={!compact}
                onClick={() => collapse(!compact)}
              >
                <PanelRight />
              </button>
              {s.Platform === 'windows' && <WindowControls />}
            </div>
          </header>
          <div className={compact ? 'content compact' : 'content'}>
            <section className="workspace">
              <div key={page} className="line heading">
                <h1>{page}</h1>
                {action && online && (
                  <button className="primary" onClick={() => edit({ Action: action })}>
                    <Plus />
                    {title(action)}
                  </button>
                )}
              </div>
              {!online &&
                page !== 'Documentation' &&
                page !== 'Terminal' &&
                page !== 'Activity' &&
                page !== 'Settings' &&
                setup}
              {!online && page === 'Overview' && (
                <div className="learn">
                  <button onClick={() => go('Documentation')}>
                    <BookOpen />
                    <span>
                      First container<small>From image to running app</small>
                    </span>
                    <ChevronRight />
                  </button>
                  <button onClick={() => go('Settings')}>
                    <Settings2 />
                    <span>
                      Engine settings<small>Resources and diagnostics</small>
                    </span>
                    <ChevronRight />
                  </button>
                </div>
              )}
              {s.Warnings?.length && (
                <details className="warning">
                  <summary>Some runtime data is unavailable</summary>
                  {s.Warnings.map((w) => (
                    <p key={w}>{w}</p>
                  ))}
                </details>
              )}
              {page === 'Overview' && online && (
                <>
                  <div className="quick">
                    {[
                      ['run', Play],
                      ['pull', ArrowDownToLine],
                      ['build', Hammer],
                    ].map(([a, I]) => (
                      <button key={String(a)} onClick={() => edit({ Action: String(a) })}>
                        <I />
                        {title(String(a))}
                      </button>
                    ))}
                  </div>
                  <div className="counts">
                    {keys.map((k, i) => {
                      const I = pages[k]
                      return (
                        <button key={k} onClick={() => go(k)}>
                          <span>
                            <I />
                            {k}
                          </span>
                          <b>{s[k]?.length ?? '—'}</b>
                          <small>
                            {
                              [
                                active.length +
                                  ' running · ' +
                                  cs.filter((c) => ['stopped', 'exited'].includes(c.State)).length +
                                  ' stopped',
                                'Local images',
                                nets.filter((n) => cs.some((c) => matches(c, name(n)) && running(c)))
                                  .length + ' active',
                                'Persistent',
                              ][i]
                            }
                          </small>
                        </button>
                      )
                    })}
                  </div>
                  <div className="line section-title">
                    <h3>
                      <Network /> Network topology
                    </h3>
                    <button className="link" onClick={() => go('Networks')}>
                      Manage <ChevronRight />
                    </button>
                  </div>
                  {cs.length ? (
                    <Topology s={s} inspect={run} />
                  ) : (
                    <div className="empty canvas">
                      <Icon>
                        <Box />
                      </Icon>
                      <h3>No containers yet</h3>
                      <p>
                        {images.length
                          ? 'Run a local image to see its network connections.'
                          : 'Pull your first image to start a local container.'}
                      </p>
                      <button onClick={() => edit({ Action: images.length ? 'run' : 'pull' })}>
                        {images.length ? 'Run container' : 'Pull image'} <ArrowRight />
                      </button>
                    </div>
                  )}
                </>
              )}
              {current && online && (
                <>
                  <div className="toolbar">
                    <label className="find">
                      <Search />
                      <input
                        placeholder={'Search ' + page.toLowerCase()}
                        value={query}
                        onChange={(e) => search(e.target.value)}
                      />
                    </label>
                    {page === 'Containers' && (
                      <select
                        aria-label="Filter containers"
                        value={filter}
                        onChange={(e) => setFilter(e.target.value)}
                      >
                        <option>All</option>
                        <option>Running</option>
                        <option>Not running</option>
                      </select>
                    )}
                  </div>
                  {visible.length ? (
                    visible.map(row)
                  ) : (
                    <div className="empty">
                      <p>
                        {query || filter !== 'All'
                          ? 'No matching resources.'
                          : s[current]
                            ? 'No local ' + page.toLowerCase() + ' yet.'
                            : 'Unable to list resources.'}
                      </p>
                    </div>
                  )}
                  {page === 'Networks' && nets.length > 0 && (
                    <>
                      <div className="line section-title">
                        <h3>Topology</h3>
                        <select
                          className="compact"
                          value={network}
                          onChange={(e) => select(e.target.value)}
                        >
                          <option value="">Connected networks</option>
                          {nets.map((n) => (
                            <option key={name(n)}>{name(n)}</option>
                          ))}
                        </select>
                      </div>
                      <Topology s={s} inspect={run} focus={network} />
                    </>
                  )}
                </>
              )}
              {page === 'Builds' && (
                <section className="panel">
                  <h3>Build history</h3>
                  <History list={history.filter((x) => x.Action === 'build')} />
                </section>
              )}
              {page === 'Activity' && (
                <section className="panel">
                  <h3>Desktop and CLI operations</h3>
                  <History list={history} />
                </section>
              )}
              <div className="terminals" hidden={page !== 'Terminal'}>
                <div className="flex gap-2 flex-wrap">
                  <button onClick={() => shell()}>
                    <Plus /> Gocker CLI
                  </button>
                  {active.map((c) => (
                    <button key={name(c)} onClick={() => shell(name(c))}>
                      <Box />
                      {name(c)}
                    </button>
                  ))}
                </div>
                {!sessions.length && (
                  <div className="empty">
                    <TerminalSquare />
                    <p>Start a CLI session or choose a running container.</p>
                  </div>
                )}
                <div className="tabs">
                  {sessions.map((t) => (
                    <div key={t.id} className={selected === t.id ? 'active' : ''}>
                      <button onClick={() => activate(t.id)}>{t.name || 'Gocker CLI'}</button>
                      <button
                        aria-label="End session"
                        onClick={() => {
                          const rest = sessions.filter((x) => x !== t)
                          tabs(rest)
                          if (selected === t.id) activate(rest[0]?.id ?? '')
                        }}
                      >
                        <X />
                      </button>
                    </div>
                  ))}
                </div>
                {sessions.map((t) => (
                  <Console key={t.id} {...t} active={t.id === selected} font={s.Config.Font} />
                ))}
              </div>
              {page === 'Settings' && (
                <>
                  {setup}
                  <Settings s={s} refresh={refresh} notify={notify} />
                </>
              )}
              {page === 'Documentation' && <Docs />}
            </section>
            <aside>
              <section>
                <h3>
                  <Activity /> Engine details
                </h3>
                <div className="flex gap-3 items-center mt-4">
                  <Icon color={online ? 'mint' : 'amber'}>
                    <Zap />
                  </Icon>
                  <div>
                    <strong>{online ? 'Rootless Podman' : 'Not connected'}</strong>
                    <p>
                      {online ? s.Info.Version.Version + ' · ' : ''}
                      {s.Platform} {s.Info.Host.Arch}
                    </p>
                  </div>
                </div>
              </section>
              {online && <Resources s={s} />}
              <section>
                <div className="line">
                  <h3>Recent activity</h3>
                  <button className="link" onClick={() => go('Activity')}>
                    View all
                  </button>
                </div>
                <History small list={history.slice(0, 4)} />
              </section>
              <button className="foot" onClick={() => go('Documentation')}>
                <BookOpen />
                Documentation
                <ChevronRight />
              </button>
            </aside>
          </div>
        </main>
      </div>
      <dialog
        ref={palette}
        className="palette glass"
        aria-label="Go to a page"
        onClick={(e) => {
          if (e.target === palette.current) palette.current?.close()
        }}
      >
        <div>
          <input
            placeholder="Find a workspace or tool…"
            aria-label="Search pages"
            value={term}
            onChange={(e) => find(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === 'Enter' && choices[0]) {
                e.preventDefault()
                jump(choices[0])
              }
            }}
          />
          {choices.map((p) => {
            const I = pages[p]
            return (
              <button key={p} onClick={() => jump(p)}>
                <I />
                {p}
                <ChevronRight />
              </button>
            )
          })}
          {!choices.length && <p>No matching pages</p>}
        </div>
      </dialog>
      {form && <Form s={s} q={form} run={run} close={() => edit(undefined)} />}
      {job && (
        <div className="overlay">
          <div className="dialog glass stack wide" role="dialog">
            <div className="line">
              <h2>{title(job.q.Action)}</h2>
              {job.pending ? (
                <LoaderCircle className="spin" />
              ) : (
                <button onClick={() => show(undefined)}>
                  <X />
                </button>
              )}
            </div>
            <p>{job.q.Name || job.q.Image}</p>
            <pre ref={log}>
              {job.text ||
                (job.pending ? 'Waiting for runtime output…' : job.error ? '' : 'Operation completed.')}
            </pre>
            {job.error && <p className="error">{job.error}</p>}
            <div className="line">
              <span>{job.pending ? 'In progress' : job.error ? 'Stopped' : 'Completed'}</span>
              {job.pending ? (
                <button onClick={() => api.Cancel(job.id)}>
                  {job.q.Action === 'logs' ? 'Stop following' : 'Cancel'}
                </button>
              ) : (
                <button onClick={() => show(undefined)}>Done</button>
              )}
            </div>
          </div>
        </div>
      )}
      {notice && (
        <button className="toast" onClick={() => notify('')}>
          {notice}
          <X />
        </button>
      )}
    </div>
  )
}
createRoot(document.getElementById('root')!).render(<App />)
