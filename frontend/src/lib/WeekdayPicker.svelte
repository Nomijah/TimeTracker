<script lang="ts">
  import { WEEKDAYS } from './reminders'

  let {
    value,
    label,
    onchange,
  }: { value: number[]; label: string; onchange: (days: number[]) => void } = $props()

  function toggle(n: number) {
    onchange(value.includes(n) ? value.filter((d) => d !== n) : [...value, n].sort((a, b) => a - b))
  }
</script>

<div class="days" role="group" aria-label={label}>
  {#each WEEKDAYS as d (d.n)}
    <button
      type="button"
      class="day"
      class:on={value.includes(d.n)}
      aria-pressed={value.includes(d.n)}
      aria-label={d.name}
      title={d.name}
      onclick={() => toggle(d.n)}
    >
      {d.short}
    </button>
  {/each}
</div>
