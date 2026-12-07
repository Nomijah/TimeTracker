<script lang="ts">
  import { ProjectService } from './api'
  import type { Project } from './api'
  import { errorMessage } from './errors'
  import { nextColor, PALETTE } from './palette'

  let { projects, onchange }: { projects: Project[]; onchange: () => Promise<void> | void } =
    $props()

  let newName = $state('')
  let newColor = $state('')
  let showArchived = $state(false)
  let paletteFor = $state<number | null>(null)
  let renamingId = $state<number | null>(null)
  let renameValue = $state('')
  let error = $state('')

  const visible = $derived(projects.filter((p) => showArchived || !p.archived))
  const hasArchived = $derived(projects.some((p) => p.archived))
  const chosenColor = $derived(newColor || nextColor(projects.map((p) => p.color)))

  async function run(action: () => Promise<unknown>): Promise<boolean> {
    try {
      await action()
      error = ''
      await onchange()
      return true
    } catch (e) {
      error = errorMessage(e)
      return false
    }
  }

  async function add(event: SubmitEvent) {
    event.preventDefault()
    if (await run(() => ProjectService.Create(newName, chosenColor))) {
      newName = ''
      newColor = ''
    }
  }

  function startRename(p: Project) {
    renamingId = p.id
    renameValue = p.name
    paletteFor = null
  }

  async function finishRename(p: Project) {
    if (renameValue.trim() === p.name) {
      renamingId = null
      return
    }
    if (await run(() => ProjectService.Rename(p.id, renameValue))) renamingId = null
  }

  async function recolor(p: Project, color: string) {
    paletteFor = null
    await run(() => ProjectService.SetColor(p.id, color))
  }
</script>

<section>
  <form class="card row add-project" onsubmit={add}>
    <label class="field grow">
      <span>New project</span>
      <input type="text" bind:value={newName} placeholder="Project name" autocomplete="off" />
    </label>
    <div class="field">
      <span>Color</span>
      <div class="swatches">
        {#each PALETTE as c (c)}
          <button
            type="button"
            class="swatch"
            class:selected={c === chosenColor}
            style:background={c}
            aria-label={`Color ${c}`}
            aria-pressed={c === chosenColor}
            onclick={() => (newColor = c)}
          ></button>
        {/each}
      </div>
    </div>
    <button class="btn primary" type="submit">Add</button>
  </form>

  {#if error}<p class="error" role="alert">{error}</p>{/if}

  {#if projects.length === 0}
    <p class="muted empty">No projects yet. Add one above to start logging time.</p>
  {/if}

  <ul class="projects">
    {#each visible as p (p.id)}
      <li class="card project" class:archived={p.archived}>
        <button
          class="dot big"
          type="button"
          style:background={p.color}
          aria-label={`Change color of ${p.name}`}
          onclick={() => (paletteFor = paletteFor === p.id ? null : p.id)}
        ></button>

        {#if renamingId === p.id}
          <input
            class="grow"
            type="text"
            aria-label={`Rename ${p.name}`}
            bind:value={renameValue}
            onkeydown={(ev) => {
              if (ev.key === 'Enter') finishRename(p)
              if (ev.key === 'Escape') renamingId = null
            }}
          />
          <button class="btn primary" type="button" onclick={() => finishRename(p)}>Save</button>
          <button class="btn" type="button" onclick={() => (renamingId = null)}>Cancel</button>
        {:else}
          <span class="grow name">{p.name}{p.archived ? ' (archived)' : ''}</span>
          <button class="btn" type="button" onclick={() => startRename(p)}>Rename</button>
          <button
            class="btn"
            type="button"
            onclick={() => run(() => ProjectService.SetArchived(p.id, !p.archived))}
          >
            {p.archived ? 'Restore' : 'Archive'}
          </button>
        {/if}

        {#if paletteFor === p.id}
          <div class="swatches full">
            {#each PALETTE as c (c)}
              <button
                type="button"
                class="swatch"
                class:selected={c === p.color}
                style:background={c}
                aria-label={`Set ${p.name} to ${c}`}
                onclick={() => recolor(p, c)}
              ></button>
            {/each}
          </div>
        {/if}
      </li>
    {/each}
  </ul>

  {#if hasArchived}
    <label class="check">
      <input type="checkbox" bind:checked={showArchived} /> Show archived
    </label>
  {/if}
</section>
