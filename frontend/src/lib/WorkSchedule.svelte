<script lang="ts">
  import { onMount } from 'svelte'
  import { SettingsService } from './api'
  import type { Schedule } from './api'
  import { errorMessage } from './errors'
  import WeekdayPicker from './WeekdayPicker.svelte'

  // onchange lets the page know the saved hours (the reminder list warns about
  // reminders that fall outside them).
  let { onchange }: { onchange?: (schedule: Schedule) => void } = $props()

  let schedule = $state<Schedule | null>(null)
  let error = $state('')
  // Bumped after a rejected save: re-creating the inputs is the only way to put
  // back the saved value, because Svelte doesn't know the DOM input was changed.
  let version = $state(0)

  onMount(() => {
    load()
  })

  async function load() {
    try {
      schedule = await SettingsService.GetWorkSchedule()
      onchange?.(schedule)
    } catch (e) {
      error = errorMessage(e)
    }
  }

  // Saves right away. If Go rejects it (e.g. the end is before the start), say
  // why and show what's actually saved again.
  async function save(next: Schedule) {
    try {
      schedule = await SettingsService.SetWorkSchedule(next)
      onchange?.(schedule)
      error = ''
    } catch (e) {
      const message = errorMessage(e)
      await load()
      version++
      error = message
    }
  }
</script>

<section>
  <h2>Work hours</h2>
  <p class="muted">Reminders only appear during these hours, on these days.</p>

  {#if error}<p class="error" role="alert">{error}</p>{/if}

  {#if schedule}
    {@const current = schedule}
    {#key version}
      <div class="card">
        <div class="row">
          <label class="field">
            <span>From</span>
            <input
              type="time"
              value={current.start}
              onchange={(e) => save({ ...current, start: e.currentTarget.value })}
            />
          </label>
          <label class="field">
            <span>To</span>
            <input
              type="time"
              value={current.end}
              onchange={(e) => save({ ...current, end: e.currentTarget.value })}
            />
          </label>
        </div>
        <div class="field">
          <span>Days</span>
          <WeekdayPicker
            label="Working days"
            value={current.days ?? []}
            onchange={(days) => save({ ...current, days })}
          />
        </div>
      </div>
    {/key}
  {/if}
</section>
