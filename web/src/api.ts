export type Row = Record<string, any>
export type Config = {
  Storage: string
  Registry: string
  Appearance: string
  Shell: string
  CPUs: number
  Memory: number
  Font: number
  Refresh: number
  Updates: boolean
}
export type Entry = { At: string; Action: string; Target: string; Result: string }
export type State = {
  Version: string
  Platform: string
  Config: Config
  Problem: string
  Warnings: string[] | null
  History: Entry[] | null
  Info: {
    Host: { CPUs: number; MemTotal: number; MemFree: number; Arch: string; CgroupVersion: string }
    Version: { Version: string }
    Store: { GraphRoot: string; GraphRootAllocated: number; GraphRootUsed: number }
  }
  Containers: Row[] | null
  Images: Row[] | null
  Volumes: Row[] | null
  Networks: Row[] | null
  Stats: Row[] | null
  Disk: Row[] | null
}
export type Mount = { Bind: boolean; Source: string; Target: string; ReadOnly: boolean }
export type Request = {
  Action: string
  Name?: string
  Image?: string
  Command?: string[]
  Ports?: string[]
  Mounts?: Mount[]
  Env?: string[]
  CPUs?: number
  Memory?: number
  Network?: string
  Directory?: string
  File?: string
  Args?: string[]
}
interface Bridge {
  Snapshot(): Promise<State>
  Execute(id: string, q: Request): Promise<{ Message: string } | null>
  Cancel(id: string): Promise<void>
  Configure(c: Config): Promise<void>
  Registry(host: string, user: string, token: string, forget: boolean): Promise<void>
  Pick(file: boolean): Promise<string>
  Open(page: string): Promise<void>
  Update(): Promise<string>
  StartTerminal(id: string, name: string, c: number, r: number): Promise<void>
  Input(id: string, text: string): Promise<void>
  CloseTerminal(id: string): Promise<void>
  Resize(id: string, c: number, r: number): Promise<void>
}
declare global {
  interface Window {
    go: { main: { Desktop: Bridge } }
    runtime: {
      WindowMinimise(): void
      WindowToggleMaximise(): void
      Quit(): void
      EventsOn: (key: string, fn: (message: string) => void) => () => void
      ClipboardSetText: (v: string) => Promise<void>
      ClipboardGetText: () => Promise<string>
    }
  }
}
export const api = window.go?.main?.Desktop
export const uid = () => crypto.getRandomValues(new Uint32Array(3)).join('-')
export const bytes = (s: string) => Uint8Array.from(atob(s), (c) => c.charCodeAt(0))
export const size = (b: number) =>
  !Number.isFinite(b) || b < 0
    ? '—'
    : b >= 1073741824
      ? (b / 1073741824).toFixed(2) + ' GiB'
      : b >= 1048576
        ? (b / 1048576).toFixed(1) + ' MiB'
        : b >= 1024
          ? (b / 1024).toFixed(1) + ' KiB'
          : b + ' B'
export const name = (row: Row) =>
  String(row.Names?.[0] ?? row.Name ?? row.name ?? row.Id ?? row.ID ?? '')
export const tag = (r: Row) => String(r.RepoTags?.[0] ?? r.Names?.[0] ?? r.Id ?? r.ID)
export const ports = (r: Row) =>
  (r.Ports ?? [])
    .map((p: Row) => (p.host_ip || '') + ':' + p.host_port + ' → ' + p.container_port + '/' + p.protocol)
    .join(', ')
export const stats = (s: State, c: Row) =>
  s.Stats?.find((r) => r.name === name(c) || r.Name === name(c) || (r.id && c.Id?.startsWith(r.id)))
export function cmd(value: string) {
  const result: string[] = []
  let word = '',
    quote = '',
    escape = false,
    seen = false
  for (const ch of value) {
    if (escape) {
      word += ch
      escape = false
      continue
    }
    if (ch === '\\' && quote !== "'") {
      escape = true
      continue
    }
    if (quote) {
      if (ch === quote) quote = ''
      else word += ch
      continue
    }
    if (ch === '"' || ch === "'") {
      quote = ch
      seen = true
      continue
    }
    if (/\s/.test(ch)) {
      if (seen) result.push(word)
      word = ''
      seen = false
      continue
    }
    word += ch
    seen = true
  }
  if (quote || escape) throw Error('Close the quoted command or escape.')
  if (seen) result.push(word)
  return result
}
