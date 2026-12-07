<script lang="ts">
  import { onMount } from 'svelte'
  import { LaunchService, onLaunchAtLoginChanged, SettingsService } from './api'
  import type { Scheme, Schedule } from './api'
  import { errorMessage } from './errors'
  import Reminders from './Reminders.svelte'
  import SchemeIcon from './SchemeIcon.svelte'
  import { applyScheme } from './theme'
  import WorkSchedule from './WorkSchedule.svelte'

  let schemes = $state<Scheme[]>([])
  let current = $state('')
  // The saved working hours, shared with the reminder list (it warns about
  // reminders that fall outside them).
  let schedule = $state<Schedule | null>(null)
  let launchAtLogin = $state(false)
  // The checkbox stays disabled until the saved state has loaded, so a late
  // load can't overwrite a click or an event that came first.
  let loaded = $state(false)
  let error = $state('')

  onMount(() => {
    // Follow launch-at-login changes made from the tray menu while this is open.
    const unsubscribe = onLaunchAtLoginChanged((enabled) => (launchAtLogin = enabled))
    load()
    return unsubscribe
  })

  async function load() {
    try {
      const [list, id, launch] = await Promise.all([
        SettingsService.ListColorSchemes(),
        SettingsService.GetColorScheme(),
        LaunchService.LaunchAtLogin(),
      ])
      schemes = list ?? []
      current = id
      launchAtLogin = launch
    } catch (e) {
      error = errorMessage(e)
    } finally {
      loaded = true
    }
  }

  async function toggleLaunch(event: Event & { currentTarget: HTMLInputElement }) {
    const enabled = event.currentTarget.checked
    launchAtLogin = enabled
    try {
      await LaunchService.SetLaunchAtLogin(enabled)
      error = ''
    } catch (e) {
      launchAtLogin = !enabled
      error = errorMessage(e)
    }
  }

  // Apply right away so the page previews the choice, then save it; if saving
  // fails, go back to the previous scheme.
  async function choose(scheme: Scheme) {
    const previous = schemes.find((s) => s.id === current)
    current = scheme.id
    applyScheme(scheme)
    try {
      await SettingsService.SetColorScheme(scheme.id)
      error = ''
    } catch (e) {
      error = errorMessage(e)
      if (previous) {
        current = previous.id
        applyScheme(previous)
      }
    }
  }
</script>

<div class="settings">
  {#if error}<p class="error" role="alert">{error}</p>{/if}

  <section>
    <h2>Startup</h2>
    <label class="check startup">
      <input type="checkbox" checked={launchAtLogin} disabled={!loaded} onchange={toggleLaunch} />
      Launch at login
    </label>
    <p class="muted">Starts TimeTracker in the menu bar when you log in.</p>
  </section>

  <WorkSchedule onchange={(s) => (schedule = s)} />

  <Reminders {schedule} />

  <section>
    <h2>Color scheme</h2>
    <p class="muted">Applies to the whole app and is remembered.</p>

    <fieldset class="schemes">
      <legend class="visually-hidden">Color scheme</legend>
      {#each schemes as s (s.id)}
        <label class="scheme" class:selected={s.id === current}>
          <input
            type="radio"
            name="color-scheme"
            value={s.id}
            checked={s.id === current}
            onchange={() => choose(s)}
          />
          <SchemeIcon scheme={s} />
          <span class="scheme-name">{s.name}</span>
          <span class="muted">{s.description}</span>
        </label>
      {/each}
    </fieldset>
  </section>
</div>
