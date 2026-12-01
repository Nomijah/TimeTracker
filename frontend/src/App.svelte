<script lang="ts">
  import { onMount } from 'svelte'
  import { ProjectService } from './lib/api'
  import type { Project } from './lib/api'
  import { errorMessage } from './lib/errors'
  import Projects from './lib/Projects.svelte'
  import Settings from './lib/Settings.svelte'
  import Today from './lib/Today.svelte'

  type View = 'today' | 'projects' | 'settings'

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

  onMount(loadProjects)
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
        class:active={view === 'projects'}
        type="button"
        aria-current={view === 'projects' ? 'page' : undefined}
        onclick={() => (view = 'projects')}
      >
        Projects
      </button>
    </nav>
  </header>

  {#if error}<p class="error" role="alert">{error}</p>{/if}

  {#if view === 'today'}
    <Today {projects} onneedproject={() => (view = 'projects')} />
  {:else if view === 'projects'}
    <Projects {projects} onchange={loadProjects} />
  {:else}
    <Settings />
  {/if}
</main>
