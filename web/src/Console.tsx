import { useEffect, useRef } from 'react'
import { Terminal } from '@xterm/xterm'
import { FitAddon } from '@xterm/addon-fit'
import '@xterm/xterm/css/xterm.css'
import { api, bytes } from './api'

export function Console({
  id,
  name,
  font,
  active,
}: {
  id: string
  name: string
  font: number
  active: boolean
}) {
  const root = useRef<HTMLDivElement>(null),
    term = useRef<Terminal | null>(null)
  useEffect(() => {
    const node = root.current!,
      x = new Terminal({
        fontSize: font,
        cursorBlink: true,
        scrollback: 5000,
        fontFamily: 'Consolas, monospace',
        theme: { background: '#0c0f14', foreground: '#e5edf6', cursor: '#98cbff' },
      })
    term.current = x
    const fit = new FitAddon()
    x.loadAddon(fit)
    x.open(node)
    fit.fit()
    let alive = true,
      ready = false,
      queue = Promise.resolve()
    const off = window.runtime.EventsOn('pty:' + id, (b) => x.write(bytes(b)))
    const exit = window.runtime.EventsOn('exit:' + id, () => {
      ready = false
      x.writeln('\r\n[Session ended]')
    })
    const input = x.onData((v) => {
      if (ready) queue = queue.then(() => api.Input(id, v)).catch(() => {})
    })
    const resize = x.onResize(({ cols, rows }) => {
      if (ready) void api.Resize(id, cols, rows)
    })
    const ro = new ResizeObserver(() => {
      if (node.clientWidth > 0) fit.fit()
    })
    ro.observe(node)
    x.attachCustomKeyEventHandler((e) => {
      if (!(e.metaKey || (e.ctrlKey && e.shiftKey)) || !['c', 'v'].includes(e.key.toLowerCase()))
        return true
      if (e.type === 'keydown') {
        e.preventDefault()
        if (e.key.toLowerCase() === 'c') void window.runtime.ClipboardSetText(x.getSelection())
        else void window.runtime.ClipboardGetText().then((t) => x.paste(t))
      }
      return false
    })
    api
      .StartTerminal(id, name, x.cols, x.rows)
      .then(() => {
        if (!alive) return api.CloseTerminal(id)
        ready = true
        fit.fit()
        x.focus()
      })
      .catch((e) => x.writeln(String(e)))
    return () => {
      alive = false
      off()
      exit()
      resize.dispose()
      input.dispose()
      ro.disconnect()
      x.dispose()
      void api.CloseTerminal(id)
    }
  }, [id])
  useEffect(() => {
    if (term.current) {
      term.current.options.fontSize = font
      if (active) term.current.focus()
    }
  }, [font, active])
  return <div ref={root} className="console" hidden={!active} />
}
