// Blood's page host opens the app through this file. It also keeps the browser's own text fields,
// which draw what people type, in the app's light or dark theme.
import { openWindow as open } from './blood_window.js'

export async function openWindow(...args) {
  const app = await open(...args)
  const step = app.step
  app.step = (...event) => {
    const frame = step(...event)
    if (!frame.quit) document.documentElement.classList.toggle('dark', !!app.ask('page_dark'))
    return frame
  }
  return app
}
