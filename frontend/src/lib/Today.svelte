<script lang="ts">
  import { onMount, tick } from 'svelte'
  import { EntryService, onTimerChanged, TimerService } from './api'
  import type { Day, Entry, Project, Running } from './api'
  import EntryForm from './EntryForm.svelte'
  import { formatDay, shiftDate, todayISO } from './dates'
  import { errorMessage } from './errors'
  import { formatMinutes } from './format'
  import TimerBanner from './TimerBanner.svelte'

  let { projects, onneedproject }: { projects: Project[]; onneedproject: () => void } = $props()

  // The day "today" meant when we last looked. The app can stay open across
  // midnight, so this is refreshed whenever the window is shown (see rollover).
  let lastToday = $state(todayISO())
  let date = $state(todayISO())
  let form: ReturnType<typeof EntryForm> | undefined = $state()
  let day = $state<Day | null>(null)
  let error = $state('')
  let status = $state('')
  let timer = $state<Running | null>(null)
  let editing = $state<Entry | null>(null)
  let confirmingId = $state<number | null>(null)
  let loadSeq = 0

  const isToday = $derived(date === lastToday)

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

  async function loadTimer() {
    try {
      timer = await TimerService.Current()
    } catch (e) {
      error = errorMessage(e)
    }
  }

  onMount(() => {
    loadTimer()
    // The timer can start, stop or ask a question by itself (the auto-stop, a
    // notification button), so follow what Go says.
    return onTimerChanged(() => {
      loadTimer()
      load(date)
    })
  })

  async function startTimer(projectId: number, note: string, startAt: string) {
    status = ''
    await TimerService.Start(projectId, note, startAt) // a failure is shown by the form
    await loadTimer()
  }

  // Runs one of the timer's actions, then shows the timer and the day as they are now.
  async function timerAction(action: () => Promise<unknown>) {
    status = ''
    try {
      const result = await action()
      if ((result as { discarded?: boolean } | undefined)?.discarded) {
        status = 'Less than a minute was recorded, so nothing was saved.'
      }
      error = ''
    } catch (e) {
      error = errorMessage(e)
    } finally {
      await loadTimer()
      await load(date)
    }
  }

  function go(days: number) {
    date = shiftDate(date, days)
    editing = null
    confirmingId = null
  }

  // If midnight has passed, move "today" forward, and the view with it when
  // it was showing the old today.
  function rollover() {
    const now = todayISO()
    if (now === lastToday) return
    if (date === lastToday) date = now
    lastToday = now
  }

  function goToday() {
    rollover()
    date = lastToday
    editing = null
    confirmingId = null
  }

  /** The window was shown: catch up with midnight and focus the entry form. */
  export function shown() {
    rollover()
    form?.focus()
  }

  /** A reminder was clicked: show today and focus the entry form. */
  export async function showToday() {
    goToday()
    await tick()
    form?.focus()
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
  <!-- The running timer comes first, right under the top bar. -->
  {#if timer}
    <TimerBanner
      {timer}
      onpause={() => timerAction(() => TimerService.Pause())}
      onresume={() => timerAction(() => TimerService.Resume())}
      onstop={() => timerAction(() => TimerService.Stop())}
      ondiscard={() => timerAction(() => TimerService.Discard())}
      onkeep={() => timerAction(() => TimerService.KeepRunning())}
      onstopmidnight={() => timerAction(() => TimerService.StopAtMidnight())}
    />
  {/if}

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
      bind:this={form}
      {projects}
      {date}
      entry={editing}
      timer={{ running: timer !== null, onstart: startTimer }}
      onsaved={saved}
      oncancel={editing ? () => (editing = null) : undefined}
      {onneedproject}
    />
  {/key}

  {#if error}<p class="error" role="alert">{error}</p>{/if}
  {#if status}<p class="muted" role="status">{status}</p>{/if}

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
