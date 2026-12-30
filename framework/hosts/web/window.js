// Blood's page host opens the app through this file. It gives the app what the browser has: saved
// state, the clipboard and the files in `assets/`. It also keeps the browser's own text fields, which
// draw what people type, in the app's light or dark theme.
import { openWindow as open } from './blood_window.js'

const key = `fast:${document.documentElement.dataset.app}`
const SAVE_MS = 500
const utf8 = new TextEncoder(), text = new TextDecoder()

export async function openWindow(...args) {
  const app = await open(...args)
  const step = app.step, close = app.close
  let saving = 0, waiting = 0

  function save() {
    clearTimeout(saving)
    saving = 0
    if (app.dead) return
    const bytes = app.take('page_save')
    // A browser may refuse, for example when its storage is full. The app goes on.
    if (bytes.length) try { localStorage.setItem(key, text.decode(bytes)) } catch (e) { console.warn("Can't save", e) }
  }

  async function asset(name) {
    waiting++
    let ok = false, bytes = new Uint8Array(0)
    try {
      const path = name.split('/').map(encodeURIComponent).join('/')
      const answer = app.good(name) && await fetch(`assets/${path}`)
      if (answer.ok) { bytes = new Uint8Array(await answer.arrayBuffer()); ok = true }
    } catch {}
    waiting--
    if (app.dead) return
    const head = utf8.encode(`${name}\n`), all = new Uint8Array(head.length + bytes.length)
    all.set(head)
    all.set(bytes, head.length)
    app.give('page_answer', all, ok ? 1 : 0)
  }

  function wishes() {
    for (let i = 0; i < 100; i++) {
      const wish = text.decode(app.take('page_ask'))
      if (!wish) return
      const at = wish.indexOf('\n'), kind = wish.slice(0, at), rest = wish.slice(at + 1)
      if (kind === 'clip') navigator.clipboard?.writeText(rest).catch(e => console.warn("Can't copy", e))
      if (kind === 'asset') asset(rest)
    }
  }

  app.good = name => !!name && !/[\\:]/.test(name) && name.split('/').every(p => p && p !== '.' && p !== '..')
  app.step = (...event) => {
    const frame = step(...event)
    if (frame.quit) return frame
    document.documentElement.classList.toggle('dark', !!app.ask('page_dark'))
    wishes()
    if (!saving && app.ask('page_dirty')) saving = setTimeout(save, SAVE_MS)
    // An answer comes without an event, so look again soon while one is on its way.
    if (waiting && frame.wakeup.kind !== 'now') frame.wakeup = { kind: 'at', deadline: performance.now() + 30 }
    return frame
  }
  addEventListener('pagehide', save)
  app.close = () => { save(); removeEventListener('pagehide', save); close.call(app) }

  let saved = ''
  try { saved = localStorage.getItem(key) ?? '' } catch {}
  app.give('page_begin', utf8.encode(saved))
  return app
}
