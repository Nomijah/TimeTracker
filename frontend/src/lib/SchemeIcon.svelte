<script lang="ts">
  import type { Scheme } from './api'

  let { scheme, size = 56 }: { scheme: Scheme; size?: number } = $props()

  // Unique per instance, so the clip paths of several icons don't collide.
  const uid = $props.id()
  const c = $derived(scheme.colors)
</script>

<!-- The app icon drawn from its geometry (icon kit README), in the scheme's colors. -->
<svg viewBox="0 0 100 100" width={size} height={size} aria-hidden="true">
  <defs>
    <clipPath id="{uid}-clip"><rect width="100" height="100" rx="22.4" /></clipPath>
  </defs>
  <rect width="100" height="100" rx="22.4" fill={c.background} />
  <g clip-path="url(#{uid}-clip)" fill-opacity={scheme.barOpacity}>
    <rect x="14" y="21" width="52" height="14" rx="7" fill={c.topBar} />
    <rect x="28" y="43" width="60" height="14" rx="7" fill={c.middleBar} />
    <rect x="16" y="65" width="68" height="14" rx="7" fill={c.bottomBar} />
  </g>
  <circle cx="50" cy="50" r="27" fill="none" stroke={c.ringTrack} stroke-width="10" />
  <circle
    cx="50"
    cy="50"
    r="27"
    fill="none"
    stroke={c.ringProgress}
    stroke-width="10"
    stroke-linecap="round"
    stroke-dasharray="141 170"
    transform="rotate(-90 50 50)"
  />
  <line x1="50" y1="50" x2="37" y2="42.5" stroke={c.hand} stroke-width="5" stroke-linecap="round" />
  <circle cx="50" cy="50" r="4.5" fill={c.hand} />
</svg>
