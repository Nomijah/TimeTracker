// Turns a color scheme (from Go, which owns the data) into CSS variables.
// app.css derives every other color from the --c-* variables set here.

import type { Scheme } from './api'

export type Mode = 'light' | 'dark'

type RGB = [number, number, number]

function parseHex(hex: string): RGB {
  const m = /^#([0-9a-f]{6})$/i.exec(hex)
  if (!m) throw new Error(`not a #rrggbb color: ${hex}`)
  const v = parseInt(m[1], 16)
  return [(v >> 16) & 255, (v >> 8) & 255, v & 255]
}

function toHex([r, g, b]: RGB): string {
  return '#' + [r, g, b].map((c) => Math.round(c).toString(16).padStart(2, '0')).join('')
}

/** WCAG relative luminance, 0 (black) to 1 (white). */
export function luminance(hex: string): number {
  const [r, g, b] = parseHex(hex).map((c) => {
    const s = c / 255
    return s <= 0.04045 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

/** WCAG contrast ratio between two colors, 1 to 21. */
export function contrast(a: string, b: string): number {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x)
  return (hi + 0.05) / (lo + 0.05)
}

/** `a` over `b` at weight `t` (0..1), blended in sRGB like CSS color-mix(in srgb). */
export function mix(a: string, b: string, t: number): string {
  const ca = parseHex(a)
  const cb = parseHex(b)
  return toHex(ca.map((c, i) => c * t + cb[i] * (1 - t)) as RGB)
}

/** How strongly muted text shows through; must match --muted in app.css. */
export const MUTED_WEIGHT = 0.7

/** Light schemes get dark-on-light native controls, and vice versa. */
export function modeOf(background: string): Mode {
  return luminance(background) > 0.5 ? 'light' : 'dark'
}

/**
 * The text color for things painted in the accent color (primary buttons, the
 * active tab): the scheme's own background if it reads well, otherwise
 * whichever of white or near-black reads best.
 */
export function onAccent(accent: string, background: string): string {
  const candidates = [background, '#ffffff', '#111111']
  const good = candidates.find((c) => contrast(c, accent) >= 4.5)
  if (good) return good
  return candidates.reduce((best, c) => (contrast(c, accent) > contrast(best, accent) ? c : best))
}

/** The CSS variables for a scheme. */
export function schemeVars(s: Scheme): Record<string, string> {
  return {
    '--c-background': s.colors.background,
    '--c-top-bar': s.colors.topBar,
    '--c-middle-bar': s.colors.middleBar,
    '--c-bottom-bar': s.colors.bottomBar,
    '--c-ring-track': s.colors.ringTrack,
    '--c-ring-progress': s.colors.ringProgress,
    '--c-hand': s.colors.hand,
    '--bar-opacity': String(s.barOpacity),
    '--on-accent': onAccent(s.colors.ringProgress, s.colors.background),
  }
}

/** Applies a scheme to the page. */
export function applyScheme(s: Scheme, root: HTMLElement = document.documentElement): void {
  for (const [name, value] of Object.entries(schemeVars(s))) {
    root.style.setProperty(name, value)
  }
  root.dataset.mode = modeOf(s.colors.background)
}
