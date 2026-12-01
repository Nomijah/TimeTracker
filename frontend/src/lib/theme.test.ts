import { describe, expect, it } from 'vitest'
import file from '../../../internal/theme/schemes.json'
import appCss from '../app.css?raw'
import type { Scheme } from './api'
import {
  applyScheme,
  contrast,
  luminance,
  mix,
  modeOf,
  MUTED_WEIGHT,
  onAccent,
  schemeVars,
} from './theme'

const schemes = file.schemes as Scheme[]

describe('color math', () => {
  it('computes luminance and contrast', () => {
    expect(luminance('#000000')).toBe(0)
    expect(luminance('#ffffff')).toBeCloseTo(1, 5)
    expect(contrast('#000000', '#ffffff')).toBeCloseTo(21, 1)
    expect(contrast('#777777', '#777777')).toBeCloseTo(1, 5)
  })

  it('mixes like CSS color-mix in srgb', () => {
    expect(mix('#ffffff', '#000000', 0.5)).toBe('#808080')
    expect(mix('#ff0000', '#0000ff', 1)).toBe('#ff0000')
    expect(mix('#ff0000', '#0000ff', 0)).toBe('#0000ff')
  })

  it('rejects colors that are not #rrggbb', () => {
    expect(() => luminance('red')).toThrow()
  })
})

describe('mode', () => {
  it('treats only the paper scheme as light', () => {
    const light = schemes.filter((s) => modeOf(s.colors.background) === 'light').map((s) => s.id)
    expect(light).toEqual(['paper'])
  })
})

describe('onAccent', () => {
  it('prefers the scheme background when it reads well', () => {
    expect(onAccent('#ff6b6b', '#2d1b3d')).toBe('#2d1b3d')
  })

  it('falls back to the best of white and near-black', () => {
    // Light background on a mid accent: neither the background nor white reaches 4.5.
    expect(onAccent('#e4572e', '#f4f1ea')).toBe('#111111')
  })
})

describe.each(schemes)('scheme $id is readable', (s) => {
  const { background, hand, ringProgress } = s.colors

  it('has strong text contrast', () => {
    expect(contrast(hand, background)).toBeGreaterThanOrEqual(7)
  })

  it('keeps muted text legible', () => {
    expect(contrast(mix(hand, background, MUTED_WEIGHT), background)).toBeGreaterThanOrEqual(4.5)
  })

  it('keeps the accent visible against the background', () => {
    expect(contrast(ringProgress, background)).toBeGreaterThanOrEqual(3)
  })

  it('has readable text on accent-colored buttons', () => {
    expect(contrast(schemeVars(s)['--on-accent'], ringProgress)).toBeGreaterThanOrEqual(4.5)
  })
})

describe('app.css', () => {
  it('uses the same muted weight the contrast tests check', () => {
    expect(appCss).toContain(
      `--muted: color-mix(in srgb, var(--text) ${MUTED_WEIGHT * 100}%, var(--ink))`,
    )
  })
})

describe('applyScheme', () => {
  it('sets the variables and the mode on the root element', () => {
    const root = document.createElement('div')
    const paper = schemes.find((s) => s.id === 'paper')!
    applyScheme(paper, root)
    expect(root.style.getPropertyValue('--c-background')).toBe('#F4F1EA')
    expect(root.style.getPropertyValue('--c-ring-progress')).toBe('#E4572E')
    expect(root.dataset.mode).toBe('light')

    applyScheme(schemes[0], root)
    expect(root.style.getPropertyValue('--c-background')).toBe('#2D1B3D')
    expect(root.dataset.mode).toBe('dark')
  })
})
