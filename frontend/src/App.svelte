<script lang="ts">
  import { GreetService } from '../bindings/github.com/Nomijah/TimeTracker'

  let name = $state('')
  let greeting = $state('')

  async function greet() {
    greeting = await GreetService.Greet(name || 'anonymous')
  }
</script>

<main>
  <h1>TimeTracker</h1>
  <input bind:value={name} placeholder="Your name" />
  <button onclick={greet}>Greet</button>
  <p>{greeting}</p>
</main>
