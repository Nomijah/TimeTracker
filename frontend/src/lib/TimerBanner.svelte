<script lang="ts">
  import type { Running } from './api'
  import { describeStart, parseLocal } from './dates'
  import { formatElapsed } from './format'

  let {
    timer,
    onpause,
    onresume,
    onstop,
    ondiscard,
    onkeep,
    onstopmidnight,
  }: {
    timer: Running
    onpause: () => void
    onresume: () => void
    onstop: () => void
    ondiscard: () => void
    onkeep: () => void
    onstopmidnight: () => void
  } = $props()

  // The times come from Go and are what counts. This clock only redraws the
  // time worked every second; it never decides anything. While paused nothing
  // is counting, so it doesn't tick.
  let now = $state(Date.now())
  let confirmingDiscard = $state(false)

  $effect(() => {
    if (timer.paused) return
    now = Date.now() // catch up at once, e.g. right after resuming
    const id = setInterval(() => (now = Date.now()), 1000)
    return () => clearInterval(id)
  })

  // Time worked: the finished stretches, plus the one running now (if any).
  const worked = $derived(
    timer.workedSeconds * 1000 +
      (timer.paused ? 0 : Math.max(0, now - parseLocal(timer.runStartedAt).getTime())),
  )
  const elapsed = $derived(formatElapsed(worked))
  const since = $derived(describeStart(timer.startedAt, new Date(now)))
</script>

<div class="card timer" class:paused={timer.paused} role="group" aria-label="Running timer">
  <div class="timer-main">
    <span class="dot" class:pulse={!timer.paused} style:background={timer.projectColor}></span>
    <div class="grow">
      <div class="entry-top">
        <strong>{timer.projectName}</strong>
        <span class="muted">{timer.paused ? 'paused' : `since ${since}`}</span>
      </div>
      {#if timer.note}<div class="note">{timer.note}</div>{/if}
    </div>
    <div class="elapsed" role="timer" aria-label="Elapsed time">{elapsed}</div>
  </div>

  {#if timer.needsAnswer}
    <div class="timer-question" role="alert">
      <p>This timer has been running past midnight. Keep it running?</p>
      <div class="row">
        <button class="btn primary" type="button" onclick={onkeep}>Keep running</button>
        <button class="btn" type="button" onclick={onstopmidnight}>Stop at midnight</button>
      </div>
    </div>
  {/if}

  <div class="row actions">
    {#if timer.paused}
      <button class="btn primary" type="button" onclick={onresume}>Resume</button>
      <button class="btn" type="button" onclick={onstop}>Stop timer</button>
    {:else}
      <button class="btn" type="button" onclick={onpause}>Pause</button>
      <button class="btn primary" type="button" onclick={onstop}>Stop timer</button>
    {/if}
    {#if confirmingDiscard}
      <span class="muted">Throw it away?</span>
      <button class="btn danger" type="button" onclick={ondiscard}>Yes</button>
      <button class="btn" type="button" onclick={() => (confirmingDiscard = false)}>No</button>
    {:else}
      <button class="btn" type="button" onclick={() => (confirmingDiscard = true)}>Discard</button>
    {/if}
  </div>
</div>
