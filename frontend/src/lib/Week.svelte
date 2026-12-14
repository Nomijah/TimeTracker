<script lang="ts">
  import { onMount } from 'svelte'
  import { EntryService, onTimerChanged } from './api'
  import type { Week } from './api'
  import { formatDay, shiftDate, todayISO } from './dates'
  import { errorMessage } from './errors'
  import { formatMinutes } from './format'

  // Any date inside the shown week; Go works out Monday to Sunday.
  let date = $state(todayISO())
  let week = $state<Week | null>(null)
  let error = $state('')
  let loadSeq = 0

  const thisWeek = $derived(week !== null && week.days.includes(todayISO()))

  async function load(forDate: string) {
    const seq = ++loadSeq
    try {
      const result = await EntryService.ListWeek(forDate)
      if (seq === loadSeq) {
        week = result
        error = ''
      }
    } catch (e) {
      if (seq === loadSeq) error = errorMessage(e)
    }
  }

  $effect(() => {
    load(date)
  })

  // A timer that stops by itself saves entries, so follow what Go says.
  onMount(() => onTimerChanged(() => load(date)))

  const cell = (minutes: number) => (minutes > 0 ? formatMinutes(minutes) : '–')
</script>

<section aria-label="Week summary">
  <div class="daynav">
    <button
      class="navbtn"
      type="button"
      aria-label="Previous week"
      onclick={() => (date = shiftDate(date, -7))}
    >
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M15 5l-7 7 7 7" /></svg>
    </button>
    <div class="daytitle">
      <h2>{thisWeek ? 'This week' : week ? `${formatDay(week.start)} –` : ''}</h2>
      {#if week && thisWeek}
        <span class="muted">{formatDay(week.start)} – {formatDay(week.end)}</span>
      {:else if week}
        <button class="linkbtn" type="button" onclick={() => (date = todayISO())}>
          Back to this week
        </button>
      {/if}
    </div>
    <button
      class="navbtn"
      type="button"
      aria-label="Next week"
      onclick={() => (date = shiftDate(date, 7))}
    >
      <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 5l7 7-7 7" /></svg>
    </button>
  </div>

  {#if error}<p class="error" role="alert">{error}</p>{/if}

  {#if week}
    {#if week.projects.length === 0}
      <p class="muted">Nothing logged this week.</p>
    {:else}
      {#each week.days as d, i (d)}
        <div class="card day" class:today={d === todayISO()} aria-label={formatDay(d)} role="group">
          <div class="dayhead">
            <h3>{formatDay(d)}</h3>
            <span class:muted={week.dayTotals[i] === 0}>{cell(week.dayTotals[i])}</span>
          </div>
          {#each week.projects.filter((p) => p.minutes[i] > 0) as p (p.projectId)}
            <div class="line">
              <span class="dot" style:background={p.projectColor}></span>
              <span class="label" title={p.projectName}>{p.projectName}</span>
              <span class="time">{formatMinutes(p.minutes[i])}</span>
            </div>
          {/each}
        </div>
      {/each}

      <div class="card weektotal" role="group" aria-label="Week total">
        <div class="dayhead">
          <h3>Week total</h3>
          <span>{formatMinutes(week.totalMinutes)}</span>
        </div>
        {#each week.projects as p (p.projectId)}
          <div class="line">
            <span class="dot" style:background={p.projectColor}></span>
            <span class="label" title={p.projectName}>{p.projectName}</span>
            <span class="time">{formatMinutes(p.totalMinutes)}</span>
          </div>
        {/each}
      </div>
    {/if}
  {/if}
</section>

<style>
  .day,
  .weektotal {
    font-variant-numeric: tabular-nums;
  }
  .day,
  .weektotal {
    padding: var(--s-2) calc(var(--s-2) + 0.25rem);
    margin-bottom: var(--s-2);
  }
  .day.today {
    border-color: var(--accent);
  }
  .dayhead {
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: var(--s-1);
    font-weight: 800;
    padding-bottom: 0.5rem;
  }
  .dayhead h3 {
    margin: 0;
    font-size: 1rem;
    font-weight: 800;
  }
  .line {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.45rem 0;
    border-top: 1px solid var(--glass-border);
  }
  .line:last-child {
    padding-bottom: 0;
  }
  .label {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .time {
    flex: none;
  }
  .weektotal {
    margin-top: calc(var(--s-2) * 1.5);
  }
</style>
