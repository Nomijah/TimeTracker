<script lang="ts">
  import { onMount, tick } from 'svelte'
  import { onShowToday, onWindowShown, ProjectService } from './lib/api'
  import type { Project } from './lib/api'
  import { errorMessage } from './lib/errors'
  import Projects from './lib/Projects.svelte'
  import Settings from './lib/Settings.svelte'
  import Today from './lib/Today.svelte'
  import Week from './lib/Week.svelte'

  type View = 'today' | 'week' | 'projects' | 'settings'

  let view = $state<View>('today')
  let projects = $state<Project[]>([])
  let error = $state('')

  async function loadProjects() {
    try {
      projects = (await ProjectService.List(true)) ?? []
      error = ''
    } catch (e) {
      error = errorMessage(e)
    }
  }

  let today: ReturnType<typeof Today> | undefined = $state()

  onMount(() => {
    loadProjects()
    // A clicked reminder: show today's entry form. The window being shown:
    // focus the form so logging is open, type, enter.
    const offShowToday = onShowToday(async () => {
      view = 'today'
      await tick()
      await today?.showToday()
    })
    const offShown = onWindowShown(() => {
      if (view === 'today') today?.shown()
    })
    return () => {
      offShowToday()
      offShown()
    }
  })
</script>

<main class="app">
  <header class="topbar">
    <h1>TimeTracker</h1>
    <nav aria-label="Views">
      <button
        class="tab"
        class:active={view === 'today'}
        type="button"
        aria-current={view === 'today' ? 'page' : undefined}
        onclick={() => (view = 'today')}
      >
        Day
      </button>
      <button
        class="tab"
        class:active={view === 'week'}
        type="button"
        aria-current={view === 'week' ? 'page' : undefined}
        onclick={() => (view = 'week')}
      >
        Week
      </button>
      <button
        class="tab"
        class:active={view === 'projects'}
        type="button"
        aria-current={view === 'projects' ? 'page' : undefined}
        onclick={() => (view = 'projects')}
      >
        Projects
      </button>
      <button
        class="tab"
        class:active={view === 'settings'}
        type="button"
        aria-current={view === 'settings' ? 'page' : undefined}
        onclick={() => (view = 'settings')}
      >
        Settings
      </button>
    </nav>
  </header>

  {#if error}<p class="error" role="alert">{error}</p>{/if}

  {#if view === 'today'}
    <Today bind:this={today} {projects} onneedproject={() => (view = 'projects')} />
  {:else if view === 'week'}
    <Week />
  {:else if view === 'projects'}
    <Projects {projects} onchange={loadProjects} />
  {:else}
    <Settings />
  {/if}
</main>
