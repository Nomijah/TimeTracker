import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import file from '../../../internal/theme/schemes.json'
import type { Scheme } from './api'
import { LaunchService, onLaunchAtLoginChanged, SettingsService } from './api'
import Settings from './Settings.svelte'

vi.mock('./api', () => ({
  SettingsService: {
    ListColorSchemes: vi.fn(),
    GetColorScheme: vi.fn(),
    SetColorScheme: vi.fn(),
  },
  LaunchService: { LaunchAtLogin: vi.fn(), SetLaunchAtLogin: vi.fn() },
  onLaunchAtLoginChanged: vi.fn(),
}))
// Settings also shows the work hours and reminders; those have their own tests,
// so here they are stubbed out.
vi.mock('./WorkSchedule.svelte', async () => ({
  default: (await import('../test-stub.svelte')).default,
}))
vi.mock('./Reminders.svelte', async () => ({
  default: (await import('../test-stub.svelte')).default,
}))

const schemes = file.schemes as Scheme[]
const list = vi.mocked(SettingsService.ListColorSchemes)
const get = vi.mocked(SettingsService.GetColorScheme)
const set = vi.mocked(SettingsService.SetColorScheme)
const launchGet = vi.mocked(LaunchService.LaunchAtLogin)
const launchSet = vi.mocked(LaunchService.SetLaunchAtLogin)
const subscribe = vi.mocked(onLaunchAtLoginChanged)

// The bindings return Wails' CancellablePromise; a plain Promise is enough here.
const resolved = <T>(v: T) => Promise.resolve(v) as never
const rejected = (e: Error) => Promise.reject(e) as never

const root = document.documentElement

beforeEach(() => {
  vi.clearAllMocks()
  root.removeAttribute('style')
  root.removeAttribute('data-mode')
  list.mockImplementation(() => resolved(schemes))
  get.mockImplementation(() => resolved('plum-coral'))
  set.mockImplementation(() => resolved(undefined))
  launchGet.mockImplementation(() => resolved(false))
  launchSet.mockImplementation(() => resolved(undefined))
  subscribe.mockImplementation(() => () => {})
})
afterEach(cleanup)

describe('Settings', () => {
  it('lists every scheme and marks the saved one', async () => {
    render(Settings)
    const radios = await screen.findAllByRole('radio')
    expect(radios).toHaveLength(6)
    expect(screen.getByRole('radio', { name: /Plum & coral/ })).toBeChecked()
    expect(screen.getByRole('radio', { name: /Ocean/ })).not.toBeChecked()
  })

  it('applies a chosen scheme immediately and saves it', async () => {
    render(Settings)
    await fireEvent.click(await screen.findByRole('radio', { name: /Ocean/ }))

    expect(root.style.getPropertyValue('--c-background')).toBe('#0B3C5D')
    expect(root.dataset.mode).toBe('dark')
    await waitFor(() => expect(set).toHaveBeenCalledWith('ocean'))
    expect(screen.getByRole('radio', { name: /Ocean/ })).toBeChecked()
  })

  it('switches the page to light mode for the paper scheme', async () => {
    render(Settings)
    await fireEvent.click(await screen.findByRole('radio', { name: /Paper/ }))
    expect(root.dataset.mode).toBe('light')
  })

  it('goes back to the previous scheme and says so when saving fails', async () => {
    set.mockImplementation(() => rejected(new Error('database is locked')))
    render(Settings)
    await fireEvent.click(await screen.findByRole('radio', { name: /Forest/ }))

    expect(await screen.findByRole('alert')).toHaveTextContent('database is locked')
    expect(screen.getByRole('radio', { name: /Plum & coral/ })).toBeChecked()
    expect(root.style.getPropertyValue('--c-background')).toBe('#2D1B3D')
  })

  it('shows a load error', async () => {
    list.mockImplementation(() => rejected(new Error('no connection')))
    render(Settings)
    expect(await screen.findByRole('alert')).toHaveTextContent('no connection')
  })
})

describe('Launch at login', () => {
  // Wait until the checkbox is enabled, i.e. the saved state has loaded.
  const box = async () => {
    const checkbox = await screen.findByRole('checkbox', { name: 'Launch at login' })
    await waitFor(() => expect(checkbox).toBeEnabled())
    return checkbox
  }

  it('shows the current state', async () => {
    launchGet.mockImplementation(() => resolved(true))
    render(Settings)
    expect(await box()).toBeChecked()
  })

  it('turns it on and off through Go', async () => {
    render(Settings)
    const checkbox = await box()
    expect(checkbox).not.toBeChecked()

    await fireEvent.click(checkbox)
    await waitFor(() => expect(launchSet).toHaveBeenLastCalledWith(true))

    await fireEvent.click(checkbox)
    await waitFor(() => expect(launchSet).toHaveBeenLastCalledWith(false))
  })

  it('puts the checkbox back and shows the error when it fails', async () => {
    launchSet.mockImplementation(() => rejected(new Error('permission denied')))
    render(Settings)
    const checkbox = await box()
    await fireEvent.click(checkbox)

    expect(await screen.findByRole('alert')).toHaveTextContent('permission denied')
    await waitFor(() => expect(checkbox).not.toBeChecked())
  })

  it('follows changes made elsewhere, like the tray menu, and stops listening when closed', async () => {
    let notify: (enabled: boolean) => void = () => {}
    const unsubscribe = vi.fn()
    subscribe.mockImplementation((cb) => {
      notify = cb
      return unsubscribe
    })
    const view = render(Settings)
    const checkbox = await box()
    expect(checkbox).not.toBeChecked()

    notify(true)
    await waitFor(() => expect(checkbox).toBeChecked())

    view.unmount()
    expect(unsubscribe).toHaveBeenCalled()
  })
})
