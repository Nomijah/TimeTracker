<script lang="ts">
  import { onMount } from 'svelte'
  import { NotifyService, ReminderService } from './api'
  import type { Kind, Reminder, Schedule } from './api'
  import { errorMessage } from './errors'
  import { formatMinutes } from './format'
  import { describeReminder, idleOptions, wontFireReason } from './reminders'
  import WeekdayPicker from './WeekdayPicker.svelte'

  // schedule is the saved working hours, used to warn about reminders that can't fire.
  let { schedule }: { schedule: Schedule | null } = $props()

  type Form = {
    id: number | null // null: a new reminder
    kind: 'scheduled' | 'idle'
    time: string
    weekdays: number[]
    idleMinutes: number
  }

  const blank = (): Form => ({
    id: null,
    kind: 'scheduled',
    time: '16:30',
    weekdays: schedule?.days?.length ? [...schedule.days] : [1, 2, 3, 4, 5],
    idleMinutes: 120,
  })

  let reminders = $state<Reminder[]>([])
  let loaded = $state(false)
  let error = $state('')
  let editing = $state(false)
  let form = $state<Form>(blank())
  let confirmingId = $state<number | null>(null)
  let testMessage = $state('')
  let testFailed = $state(false)

  onMount(() => {
    load()
  })

  async function load() {
    try {
      reminders = (await ReminderService.List()) ?? []
    } catch (e) {
      error = errorMessage(e)
    } finally {
      loaded = true
    }
  }

  function startAdd() {
    error = ''
    form = blank()
    editing = true
    confirmingId = null
  }

  function startEdit(r: Reminder) {
    error = ''
    form = {
      id: r.id,
      kind: r.kind === 'idle' ? 'idle' : 'scheduled',
      time: r.time || '16:30',
      weekdays: r.weekdays?.length ? [...r.weekdays] : [1, 2, 3, 4, 5],
      idleMinutes: r.idleMinutes || 120,
    }
    editing = true
    confirmingId = null
  }

  async function save(event: SubmitEvent) {
    event.preventDefault()
    const scheduled = form.kind === 'scheduled'
    const input = {
      kind: form.kind as Kind,
      time: scheduled ? form.time : '',
      weekdays: scheduled ? form.weekdays : [],
      idleMinutes: scheduled ? 0 : form.idleMinutes,
    }
    try {
      if (form.id === null) await ReminderService.Add(input)
      else await ReminderService.Update(form.id, input)
      editing = false
      error = ''
      await load()
    } catch (e) {
      error = errorMessage(e)
    }
  }

  async function setEnabled(r: Reminder, box: HTMLInputElement) {
    try {
      const updated = await ReminderService.SetEnabled(r.id, box.checked)
      reminders = reminders.map((x) => (x.id === r.id ? updated : x))
      error = ''
    } catch (e) {
      error = errorMessage(e)
      box.checked = r.enabled // Svelte can't know the box was clicked; put it back
    }
  }

  async function remove(id: number) {
    try {
      await ReminderService.Delete(id)
      confirmingId = null
      await load()
    } catch (e) {
      error = errorMessage(e)
    }
  }

  async function sendTest() {
    testMessage = ''
    try {
      await NotifyService.SendTestNotification()
      testFailed = false
      testMessage = "Sent. If nothing appeared, check TimeTracker's notification settings."
    } catch (e) {
      testFailed = true
      testMessage = errorMessage(e)
    }
  }
</script>

<section>
  <h2>Reminders</h2>
  <p class="muted">A nudge to log your time. They only appear during your work hours.</p>

  {#if error}<p class="error" role="alert">{error}</p>{/if}

  {#if loaded && reminders.length === 0 && !editing}
    <p class="muted empty">No reminders yet.</p>
  {/if}

  <ul class="reminder-list">
    {#each reminders as r (r.id)}
      {@const warning = wontFireReason(r, schedule)}
      <li class="card reminder" class:off={!r.enabled}>
        <input
          type="checkbox"
          checked={r.enabled}
          aria-label={`Enabled: ${describeReminder(r)}`}
          onchange={(e) => setEnabled(r, e.currentTarget)}
        />
        <div class="grow">
          <div>{describeReminder(r)}</div>
          {#if warning}<div class="muted warning">{warning}</div>{/if}
        </div>
        <div class="entry-actions">
          {#if confirmingId === r.id}
            <span class="muted">Delete?</span>
            <button class="btn danger" type="button" onclick={() => remove(r.id)}>Yes</button>
            <button class="btn" type="button" onclick={() => (confirmingId = null)}>No</button>
          {:else}
            <button class="btn" type="button" onclick={() => startEdit(r)}>Edit</button>
            <button class="btn" type="button" onclick={() => (confirmingId = r.id)}>Delete</button>
          {/if}
        </div>
      </li>
    {/each}
  </ul>

  {#if editing}
    <form class="card" onsubmit={save}>
      <fieldset class="kinds">
        <legend class="visually-hidden">Reminder type</legend>
        <label class="check">
          <input type="radio" name="reminder-kind" value="scheduled" bind:group={form.kind} />
          At a set time
        </label>
        <label class="check">
          <input type="radio" name="reminder-kind" value="idle" bind:group={form.kind} />
          When nothing is logged for a while
        </label>
      </fieldset>

      {#if form.kind === 'scheduled'}
        <label class="field">
          <span>Time</span>
          <input type="time" bind:value={form.time} />
        </label>
        <div class="field">
          <span>Days</span>
          <WeekdayPicker
            label="Reminder days"
            value={form.weekdays}
            onchange={(days) => (form.weekdays = days)}
          />
        </div>
      {:else}
        <label class="field">
          <span>Remind me after</span>
          <select bind:value={form.idleMinutes}>
            {#each idleOptions(form.idleMinutes) as m (m)}
              <option value={m}>{formatMinutes(m)} without logging</option>
            {/each}
          </select>
        </label>
      {/if}

      <div class="row actions">
        <button class="btn primary" type="submit">
          {form.id === null ? 'Add reminder' : 'Save'}
        </button>
        <button class="btn" type="button" onclick={() => (editing = false)}>Cancel</button>
      </div>
    </form>
  {:else}
    <button class="btn" type="button" onclick={startAdd}>Add a reminder</button>
  {/if}

  <div class="test">
    <button class="btn" type="button" onclick={sendTest}>Send a test notification</button>
    {#if testMessage}
      <p class={testFailed ? 'error' : 'muted'} role={testFailed ? 'alert' : 'status'}>
        {testMessage}
      </p>
    {/if}
  </div>
</section>
