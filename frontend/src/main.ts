import { mount } from 'svelte'
import './app.css'
import App from './App.svelte'
import { SettingsService } from './lib/api'
import { applyScheme } from './lib/theme'

// Apply the saved color scheme before the first render so there's no flash of
// the default one. If anything fails, the CSS defaults (plum & coral) stay.
async function applySavedScheme() {
  try {
    const [list, id] = await Promise.all([
      SettingsService.ListColorSchemes(),
      SettingsService.GetColorScheme(),
    ])
    const scheme = list?.find((s) => s.id === id)
    if (scheme) applyScheme(scheme)
  } catch {
    // keep the CSS defaults
  }
}

applySavedScheme().finally(() => mount(App, { target: document.getElementById('app')! }))
