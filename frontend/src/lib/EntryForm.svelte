<script lang="ts">
  import { EntryService } from './api'
  import type { Entry, Project } from './api'
  import { errorMessage } from './errors'

  let {
    projects,
    date,
    entry = null,
    onsaved,
    oncancel,
    onneedproject,
    timer,
  }: {
    projects: Project[]
    date: string
    entry?: Entry | null
    onsaved: (saved: Entry) => void
    oncancel?: () => void
    onneedproject: () => void
    // Shows a Start timer button (on the new-entry form only). startAt is what is
    // typed in When: empty to start now, or a time like "9" to start from then.
    // onstart may throw; its message is shown here.
    timer?: {
      running: boolean
      onstart: (projectId: number, note: string, startAt: string) => Promise<void>
    }
  } = $props()

  // Archived projects can't take new entries, but an entry being edited may
  // keep the project it already has.
  const options = $derived(projects.filter((p) => !p.archived || p.id === entry?.projectId))

  // The parent re-creates this form (via {#key}) when the entry changes, so
  // these only need their initial values from props.
  // svelte-ignore state_referenced_locally
  let projectId = $state(entry?.projectId ?? 0)
  // svelte-ignore state_referenced_locally
  let when = $state(entry ? `${entry.start}–${entry.end}` : '')
  // svelte-ignore state_referenced_locally
  let note = $state(entry?.note ?? '')
  let error = $state('')
  let saving = $state(false)
  let whenInput: HTMLInputElement | undefined = $state()

  $effect(() => {
    if (!options.some((p) => p.id === projectId)) projectId = options[0]?.id ?? 0
  })

  /** Puts the cursor in the When field, ready to type. */
  export function focus() {
    whenInput?.focus()
  }

  async function startTimer() {
    try {
      await timer?.onstart(projectId, note, when)
      error = ''
      note = ''
      when = ''
    } catch (e) {
      error = errorMessage(e)
    }
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault()
    saving = true
    try {
      const input = { projectId, date, when, note }
      const saved = entry
        ? await EntryService.Update(entry.id, input)
        : await EntryService.Add(input)
      error = ''
      if (!entry) {
        when = ''
        note = ''
      }
      onsaved(saved)
      whenInput?.focus()
    } catch (e) {
      error = errorMessage(e)
    } finally {
      saving = false
    }
  }
</script>

{#if options.length === 0}
  <div class="card">
    <p class="muted">Add a project before logging time.</p>
    <button class="btn" type="button" onclick={onneedproject}>Add a project</button>
  </div>
{:else}
  <form class="card entry-form" onsubmit={submit}>
    <div class="row">
      <label class="field">
        <span>Project</span>
        <select bind:value={projectId}>
          {#each options as p (p.id)}
            <option value={p.id}>{p.name}{p.archived ? ' (archived)' : ''}</option>
          {/each}
        </select>
      </label>
      <label class="field grow">
        <span>When</span>
        <input
          type="text"
          bind:this={whenInput}
          bind:value={when}
          placeholder="09:00–11:30, 2h 30m or 1,45"
          autocomplete="off"
        />
      </label>
    </div>
    <label class="field">
      <span>Note</span>
      <input type="text" bind:value={note} placeholder="Optional" autocomplete="off" />
    </label>
    {#if error}<p class="error" role="alert">{error}</p>{/if}
    {#if timer && !entry}
      <p class="muted hint">
        Start timer begins now, or from an earlier time if you type it in When first (like 9 or
        09:30).
      </p>
    {/if}
    <div class="row actions">
      <button class="btn primary" type="submit" disabled={saving}>
        {entry ? 'Save changes' : 'Add entry'}
      </button>
      {#if oncancel}
        <button class="btn" type="button" onclick={oncancel}>Cancel</button>
      {/if}
      {#if timer && !entry}
        <button
          class="btn"
          type="button"
          disabled={timer.running}
          title={timer.running
            ? 'A timer is already running'
            : 'Start now, or from the time typed in When (like 9 or 09:30)'}
          onclick={startTimer}
        >
          ▶ Start timer
        </button>
      {/if}
    </div>
  </form>
{/if}
