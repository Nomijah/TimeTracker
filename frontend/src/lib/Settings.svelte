<script lang="ts">
  import { onMount } from 'svelte'
  import { SettingsService } from './api'
  import type { Scheme } from './api'
  import { errorMessage } from './errors'
  import SchemeIcon from './SchemeIcon.svelte'
  import { applyScheme } from './theme'

  let schemes = $state<Scheme[]>([])
  let current = $state('')
  let error = $state('')

  onMount(async () => {
    try {
      const [list, id] = await Promise.all([
        SettingsService.ListColorSchemes(),
        SettingsService.GetColorScheme(),
      ])
      schemes = list ?? []
      current = id
    } catch (e) {
      error = errorMessage(e)
    }
  })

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

<section class="settings">
  <h2>Color scheme</h2>
  <p class="muted">Applies to the whole app and is remembered.</p>

  {#if error}<p class="error" role="alert">{error}</p>{/if}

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
