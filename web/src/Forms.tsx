import { useState, type FormEvent } from 'react'
import { FolderOpen, Plus, Trash2, X, ArrowUpRight, ShieldCheck } from 'lucide-react'
import { api, cmd, name, tag, type State, type Request, type Config, type Mount } from './api'
const lines = (v: string) => v.split('\n').filter((v) => v.trim())
const field = (f: FormData, k: string) => String(f.get(k) ?? '').trim()
export const title = (a: string) =>
  (
    ({
      run: 'Run container',
      create: 'Create container',
      pull: 'Pull image',
      build: 'Build image',
      tag: 'Tag image',
      push: 'Push image',
      'create-volume': 'Create volume',
      'create-network': 'Create network',
      rm: 'Remove container',
      connect: 'Connect network',
      disconnect: 'Disconnect network',
      'stop-vm': 'Stop virtual machine',
    }) as Record<string, string>
  )[a] ?? a.replaceAll('-', ' ').replace(/^./, (s) => s.toUpperCase())
export function Path({
  file = false,
  value,
  change,
  label,
}: {
  file?: boolean
  value: string
  change: (s: string) => void
  label: string
}) {
  const [error, set] = useState('')
  return (
    <label>
      {label}
      <div className="line">
        <input
          value={value}
          onChange={(e) => change(e.target.value)}
          placeholder={file ? 'Dockerfile' : 'Choose a directory'}
        />
        <button
          type="button"
          aria-label={'Browse ' + label}
          onClick={() =>
            api
              .Pick(file)
              .then((p) => p && change(p))
              .catch((e) => set(String(e)))
          }
        >
          <FolderOpen />
        </button>
      </div>
      {error && <p className="error">{error}</p>}
    </label>
  )
}
export function Form({
  s,
  q,
  close,
  run,
}: {
  s: State
  q: Request
  close: () => void
  run: (r: Request) => void
}) {
  const [mounts, change] = useState<Mount[]>([]),
    [dir, setDir] = useState(''),
    [file, setFile] = useState(''),
    [err, error] = useState('')
  const a = q.Action,
    isRun = a === 'run' || a === 'create',
    danger = [
      'rm',
      'kill',
      'remove-network',
      'remove-image',
      'remove-volume',
      'stop-vm',
      'disconnect',
      'stop',
      'restart',
    ].includes(a)
  function patch(i: number, m: Partial<Mount>) {
    change(mounts.map((v, n) => (n === i ? { ...v, ...m } : v)))
  }
  function submit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault()
    const data = new FormData(e.currentTarget),
      v = (k: string) => field(data, k)
    try {
      const r = { ...q }
      if (data.has('name')) r.Name = v('name')
      if (data.has('image')) r.Image = v('image')
      if (data.has('network')) r.Network = v('network')
      if (isRun)
        Object.assign(r, {
          Action: data.has('create') ? 'create' : 'run',
          Mounts: mounts,
          Env: lines(v('env')),
          Ports: lines(v('ports')),
          Command: cmd(v('command')),
          CPUs: Number(v('cpus')),
          Memory: Number(v('memory')),
        })
      if (a === 'build') Object.assign(r, { Directory: dir, File: file, Args: lines(v('args')) })
      run(r)
    } catch (e) {
      error(String(e))
    }
  }
  return (
    <div className="overlay">
      <form
        onSubmit={submit}
        className="dialog glass stack"
        role="dialog"
        aria-modal="true"
        aria-label={title(a)}
      >
        <header className="line">
          <h2>{title(a)}</h2>
          <button type="button" aria-label="Close" onClick={close}>
            <X />
          </button>
        </header>
        {q.Name && <p className="mono break-all">{q.Name}</p>}
        {danger && (
          <p>
            {a === 'remove-volume'
              ? 'This permanently deletes the volume and its contents. Back up any data you need first.'
              : a === 'rm'
                ? 'The writable layer will be deleted. Named volumes stay on disk.'
                : a === 'kill'
                  ? 'This immediately terminates the process. Unsaved work may be lost.'
                  : a === 'disconnect'
                    ? 'This interrupts traffic on the selected network.'
                    : 'This changes local resources and may interrupt workloads. Continue?'}
          </p>
        )}
        {['create-network', 'create-volume'].includes(a) && (
          <label>
            Name
            <input name="name" required autoFocus pattern="[A-Za-z0-9][A-Za-z0-9_.\-]*" />
          </label>
        )}
        {['pull', 'push', 'tag', 'build', 'run', 'create'].includes(a) && (
          <label>
            {a === 'tag' ? 'New image name and tag' : 'Image reference'}
            <input
              name="image"
              autoFocus
              required
              list="images"
              defaultValue={q.Image}
              placeholder={isRun ? 'Choose a local image' : 'docker.io/library/alpine:latest'}
            />
            <datalist id="images">
              {s.Images?.map((r) => (
                <option key={tag(r)}>{tag(r)}</option>
              ))}
            </datalist>
          </label>
        )}
        {a === 'push' && (
          <p>
            Push this local tag to its registry. Check the namespace and repository visibility before
            continuing.
          </p>
        )}
        {isRun && (
          <>
            <div className="two">
              <label>
                Container name
                <input name="name" placeholder="Auto-generated" />
              </label>
              <label>
                Network
                <select name="network">
                  <option value="">Runtime default</option>
                  <option value="none">None</option>
                  {s.Networks?.map((r) => (
                    <option key={name(r)}>{name(r)}</option>
                  ))}
                </select>
              </label>
            </div>
            <label>
              Command and arguments
              <input name="command" placeholder="Use image defaults" />
            </label>
            <div className="two">
              <label>
                Ports · one per line
                <textarea name="ports" placeholder="8080:80" />
              </label>
              <label>
                Environment · one per line
                <textarea name="env" placeholder="MODE=local" />
              </label>
            </div>
            <div className="two">
              <label>
                CPU cores
                <input type="number" min="0" step=".01" name="cpus" defaultValue={s.Config.CPUs} />
              </label>
              <label>
                Memory · MiB
                <input type="number" min="0" name="memory" defaultValue={s.Config.Memory} />
              </label>
            </div>
            <div className="line">
              <span>Mounts</span>
              <button
                type="button"
                onClick={() =>
                  change([...mounts, { Bind: false, ReadOnly: true, Source: '', Target: '' }])
                }
              >
                <Plus /> Add mount
              </button>
            </div>
            {mounts.map((m, i) => (
              <div key={i} className="box stack">
                <div className="line">
                  <label className="check">
                    <input
                      type="checkbox"
                      checked={m.Bind}
                      onChange={(e) => patch(i, { Bind: e.target.checked, Source: '' })}
                    />{' '}
                    Bind local directory
                  </label>
                  <button
                    aria-label="Remove mount"
                    type="button"
                    onClick={() => change(mounts.filter((_, n) => i !== n))}
                  >
                    <Trash2 />
                  </button>
                </div>
                {m.Bind ? (
                  <Path
                    label="Host directory"
                    value={m.Source}
                    change={(Source) => patch(i, { Source })}
                  />
                ) : (
                  <label>
                    Named volume
                    <select
                      required
                      value={m.Source}
                      onChange={(e) => patch(i, { Source: e.target.value })}
                    >
                      <option value="">Choose a volume</option>
                      {s.Volumes?.map((r) => (
                        <option key={name(r)}>{name(r)}</option>
                      ))}
                    </select>
                  </label>
                )}
                <label>
                  Container path
                  <input
                    required
                    placeholder="/data"
                    value={m.Target}
                    onChange={(e) => patch(i, { Target: e.target.value })}
                  />
                </label>
                <label className="check">
                  <input
                    type="checkbox"
                    checked={m.ReadOnly}
                    onChange={(e) => patch(i, { ReadOnly: e.target.checked })}
                  />{' '}
                  Read only
                </label>
                {m.Bind && (
                  <p>The container can access this directory. Only mount trusted project files.</p>
                )}
              </div>
            ))}
            <label className="check">
              <input type="checkbox" name="create" /> Create without starting
            </label>
          </>
        )}
        {a === 'build' && (
          <>
            <Path label="Project directory" value={dir} change={setDir} />
            <Path file label="Build file inside project" value={file} change={setFile} />
            <label>
              Build arguments
              <textarea name="args" placeholder="VERSION=1" />
            </label>
            <p>Only build trusted projects. Exclude secrets with .containerignore or .dockerignore.</p>
          </>
        )}
        {['connect', 'disconnect'].includes(a) && (
          <label>
            Container
            <select name="name" required defaultValue="">
              <option value="">Select container</option>
              {s.Containers?.filter(
                (c) => (c.Networks ?? []).includes(q.Network) === (a === 'disconnect'),
              ).map((r) => (
                <option key={name(r)}>{name(r)}</option>
              ))}
            </select>
          </label>
        )}
        {q.Network && <p>Network · {q.Network}</p>}
        {err && <p className="error">{err}</p>}
        <footer className="flex justify-end gap-2">
          <button type="button" onClick={close}>
            Cancel
          </button>
          <button className={danger ? 'danger' : 'primary'}>{title(a)}</button>
        </footer>
      </form>
    </div>
  )
}
export function Settings({
  s,
  refresh,
  notify,
}: {
  s: State
  refresh: () => void
  notify: (m: string) => void
}) {
  const [c, set] = useState<Config>(s.Config)
  const update = (patch: Partial<Config>) => set({ ...c, ...patch })
  function guard(p: Promise<unknown>, message: string) {
    p.then(() => {
      notify(message)
      refresh()
    }).catch((e) => notify(String(e)))
  }
  return (
    <div className="stack settings">
      <form
        className="panel stack"
        onSubmit={(e) => {
          e.preventDefault()
          guard(api.Configure(c), 'Preferences saved')
        }}
      >
        <h3>Runtime defaults</h3>
        {s.Platform === 'linux' ? (
          <>
            <Path label="Storage root" value={c.Storage} change={(Storage) => update({ Storage })} />
            <p>
              Leave blank to use Podman storage. Switching roots changes the visible resources. Existing
              data stays at the old location. Stop workloads first.
            </p>
          </>
        ) : (
          <p>Storage is managed inside the gocker virtual machine. Use a bind mount for host files.</p>
        )}
        <div className="two">
          {(['CPUs', 'Memory', 'Refresh', 'Font'] as const).map((k, i) => (
            <label key={k}>
              {['CPU cores', 'Memory · MiB', 'Refresh · seconds', 'Terminal font · px'][i]}
              <input
                type="number"
                required
                step={i === 0 ? 0.01 : 1}
                value={c[k]}
                onChange={(e) => update({ [k]: Number(e.target.value) })}
              />
            </label>
          ))}
        </div>
        <p>Zero uses the runtime limit for CPU or memory. Refresh every 2–60 seconds.</p>
        <div className="two">
          <label>
            Appearance
            <select value={c.Appearance} onChange={(e) => update({ Appearance: e.target.value })}>
              <option>Ocean</option>
              <option>Graphite</option>
            </select>
          </label>
          <label>
            Container shell
            <select value={c.Shell} onChange={(e) => update({ Shell: e.target.value })}>
              <option>/bin/sh</option>
              <option>/bin/bash</option>
              <option>/bin/ash</option>
            </select>
          </label>
        </div>
        <label>
          Default registry
          <input required value={c.Registry} onChange={(e) => update({ Registry: e.target.value })} />
        </label>
        <label className="check">
          <input
            type="checkbox"
            checked={c.Updates}
            onChange={(e) => update({ Updates: e.target.checked })}
          />{' '}
          Check GitHub for stable updates on launch
        </label>
        <div className="line">
          <button
            type="button"
            onClick={() =>
              api
                .Update()
                .then(notify)
                .catch((e) => notify(String(e)))
            }
          >
            Check for updates
          </button>
          <button className="primary">Save settings</button>
        </div>
      </form>
      <form
        className="panel stack"
        onSubmit={(e) => {
          e.preventDefault()
          const f = new FormData(e.currentTarget)
          guard(
            api.Registry(field(f, 'host'), field(f, 'user'), String(f.get('password')), false),
            'Credentials verified and saved',
          )
          e.currentTarget.reset()
        }}
      >
        <h3 className="flex items-center gap-2">
          <ShieldCheck /> Registry credentials
        </h3>
        <p>Verify the token and store it in your operating system’s keychain.</p>
        <label>
          Registry
          <input required name="host" defaultValue={s.Config.Registry} />
        </label>
        <div className="two">
          <label>
            Username
            <input required name="user" />
          </label>
          <label>
            Access token
            <input required type="password" name="password" autoComplete="off" />
          </label>
        </div>
        <div className="line">
          <button
            type="button"
            onClick={(e) => {
              const host = field(new FormData(e.currentTarget.form!), 'host')
              if (confirm('Forget credentials for ' + host + '?'))
                guard(api.Registry(host, '', '', true), 'Credentials removed')
            }}
          >
            Forget credentials
          </button>
          <button>Sign in</button>
        </div>
      </form>
      <details className="panel">
        <summary>Diagnostics</summary>
        <pre>
          {JSON.stringify(
            {
              platform: s.Platform,
              version: s.Version,
              runtime: s.Info,
              problem: s.Problem,
              warnings: s.Warnings,
            },
            null,
            2,
          )}
        </pre>
      </details>
      <button onClick={() => api.Open('releases')}>
        Release history <ArrowUpRight />
      </button>
    </div>
  )
}
