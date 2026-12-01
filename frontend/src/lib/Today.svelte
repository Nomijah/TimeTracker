<script lang="ts">
  import { EntryService } from './api'
  import type { Day, Entry, Project } from './api'
  import EntryForm from './EntryForm.svelte'
  import { formatDay, shiftDate, todayISO } from './dates'
  import { errorMessage } from './errors'
  import { formatMinutes } from './format'

  let { projects, onneedproject }: { projects: Project[]; onneedproject: () => void } = $props()

  let date = $state(todayISO())
  let day = $state<Day | null>(null)
  let error = $state('')
  let editing = $state<Entry | null>(null)
  let confirmingId = $state<number | null>(null)
  let loadSeq = 0

  const isToday = $derived(date === todayISO())

  async function load(forDate: string) {
    const seq = ++loadSeq
    try {
      const result = await EntryService.ListDay(forDate)
      if (seq === loadSeq) {
        day = result
        error = ''
      }
    } catch (e) {
      if (seq === loadSeq) error = errorMessage(e)
    }
  }

  $effect(() => {
    load(date)
  })

  function go(days: number) {
    date = shiftDate(date, days)
    editing = null
    confirmingId = null
  }

  function goToday() {
    date = todayISO()
    editing = null
    confirmingId = null
  }

  async function saved() {
    editing = null
    await load(date)
  }

  async function remove(id: number) {
    try {
      await EntryService.Delete(id)
      confirmingId = null
      await load(date)
    } catch (e) {
      error = errorMessage(e)
    }
  }
</script>

<section>
  <div class="daynav">
    <button class="navbtn" type="button" aria-label="Previous day" onclick={() => go(-1)}>
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M15 5l-7 7 7 7" /></svg>
    </button>
    <div class="daytitle">
      <h2>{isToday ? 'Today' : formatDay(date)}</h2>
      {#if isToday}
        <span class="muted">{formatDay(date)}</span>
      {:else}
        <button class="linkbtn" type="button" onclick={goToday}>Back to today</button>
      {/if}
    </div>
    <button class="navbtn" type="button" aria-label="Next day" onclick={() => go(1)}>
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7" /></svg>
    </button>
  </div>

  {#key editing?.id ?? 0}
    <EntryForm
      {projects}
      {date}
      entry={editing}
      onsaved={saved}
      oncancel={editing ? () => (editing = null) : undefined}
      {onneedproject}
    />
  {/key}

  {#if error}<p class="error" role="alert">{error}</p>{/if}

  <div class="total">
    <span class="muted">Total</span>
    <strong data-testid="day-total">{formatMinutes(day?.totalMinutes ?? 0)}</strong>
  </div>

  {#if day && (day.entries ?? []).length === 0}
    <p class="muted empty">Nothing logged on this day.</p>
  {/if}

  <ul class="entries">
    {#each day?.entries ?? [] as e (e.id)}
      <li class="card entry">
        <span class="dot" style:background={e.projectColor}></span>
        <div class="entry-main">
          <div class="entry-top">
            <strong>{e.projectName}</strong>
            <span class="muted">{e.start}–{e.end}</span>
            <span class="duration">{formatMinutes(e.minutes)}</span>
          </div>
          {#if e.note}<div class="note">{e.note}</div>{/if}
        </div>
        <div class="entry-actions">
          {#if confirmingId === e.id}
            <span class="muted">Delete?</span>
            <button class="btn danger" type="button" onclick={() => remove(e.id)}>Yes</button>
            <button class="btn" type="button" onclick={() => (confirmingId = null)}>No</button>
          {:else}
            <button
              class="btn"
              type="button"
              onclick={() => {
                editing = e
                confirmingId = null
              }}
            >
              Edit
            </button>
            <button class="btn" type="button" onclick={() => (confirmingId = e.id)}>Delete</button>
          {/if}
        </div>
      </li>
    {/each}
  </ul>
</section>
