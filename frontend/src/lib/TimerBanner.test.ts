import { cleanup, fireEvent, render, screen, within } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Running } from './api'
import TimerBanner from './TimerBanner.svelte'

const running: Running = {
  projectId: 1,
  projectName: 'Website',
  projectColor: '#4f7cff',
  startedAt: '2026-12-01T09:00:12',
  paused: false,
  runStartedAt: '2026-12-01T09:00:12',
  workedSeconds: 0,
  note: 'planning',
  needsAnswer: false,
}

function props(extra: Partial<Running> = {}) {
  return {
    timer: { ...running, ...extra },
    onpause: vi.fn(),
    onresume: vi.fn(),
    onstop: vi.fn(),
    ondiscard: vi.fn(),
    onkeep: vi.fn(),
    onstopmidnight: vi.fn(),
  }
}

beforeEach(() => {
  vi.useFakeTimers({ toFake: ['Date', 'setInterval', 'clearInterval'] })
  vi.setSystemTime(new Date(2026, 11, 1, 9, 5, 15))
})
afterEach(() => {
  cleanup()
  vi.useRealTimers()
})

describe('TimerBanner', () => {
  it('shows the project, when it started, the note and the elapsed time', () => {
    render(TimerBanner, props())
    expect(screen.getByText('Website')).toBeInTheDocument()
    expect(screen.getByText('since 09:00')).toBeInTheDocument()
    expect(screen.getByText('planning')).toBeInTheDocument()
    expect(screen.getByRole('timer', { name: 'Elapsed time' })).toHaveTextContent('0:05:03')
  })

  it('counts up every second', async () => {
    render(TimerBanner, props())
    const clock = screen.getByRole('timer', { name: 'Elapsed time' })
    expect(clock).toHaveTextContent('0:05:03')
    await vi.advanceTimersByTimeAsync(1000)
    expect(clock).toHaveTextContent('0:05:04')
    await vi.advanceTimersByTimeAsync(59_000)
    expect(clock).toHaveTextContent('0:06:03')
  })

  it('keeps counting correctly over an hour', async () => {
    render(TimerBanner, props())
    await vi.advanceTimersByTimeAsync(55 * 60 * 1000)
    expect(screen.getByRole('timer', { name: 'Elapsed time' })).toHaveTextContent('1:00:03')
  })

  it('stops redrawing when it is removed', () => {
    const view = render(TimerBanner, props())
    expect(vi.getTimerCount()).toBeGreaterThan(0)
    view.unmount()
    expect(vi.getTimerCount()).toBe(0)
  })

  it('says "yesterday" for a timer that started before today', () => {
    render(TimerBanner, props({ startedAt: '2026-11-30T22:10:00' }))
    expect(screen.getByText('since yesterday 22:10')).toBeInTheDocument()
  })

  it('has no note line when there is no note', () => {
    render(TimerBanner, props({ note: '' }))
    expect(screen.queryByText('planning')).not.toBeInTheDocument()
  })

  it('stops the timer', async () => {
    const p = props()
    render(TimerBanner, p)
    await fireEvent.click(screen.getByRole('button', { name: 'Stop timer' }))
    expect(p.onstop).toHaveBeenCalledOnce()
  })

  it('asks before throwing a timer away, and can back out', async () => {
    const p = props()
    render(TimerBanner, p)
    await fireEvent.click(screen.getByRole('button', { name: 'Discard' }))
    expect(p.ondiscard).not.toHaveBeenCalled()

    await fireEvent.click(screen.getByRole('button', { name: 'No' }))
    expect(p.ondiscard).not.toHaveBeenCalled()
    expect(screen.getByRole('button', { name: 'Discard' })).toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: 'Discard' }))
    await fireEvent.click(screen.getByRole('button', { name: 'Yes' }))
    expect(p.ondiscard).toHaveBeenCalledOnce()
  })

  it('does not ask the midnight question while the timer is on its first day', () => {
    render(TimerBanner, props())
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('asks whether to keep running once it has run past midnight', async () => {
    const p = props({ startedAt: '2026-11-30T22:10:00', needsAnswer: true })
    render(TimerBanner, p)
    const question = screen.getByRole('alert')
    expect(question).toHaveTextContent('past midnight')

    await fireEvent.click(within(question).getByRole('button', { name: 'Keep running' }))
    expect(p.onkeep).toHaveBeenCalledOnce()
    await fireEvent.click(within(question).getByRole('button', { name: 'Stop at midnight' }))
    expect(p.onstopmidnight).toHaveBeenCalledOnce()
    expect(p.onstop).not.toHaveBeenCalled() // "stop at midnight" is not the same as stopping now
  })
})

describe('TimerBanner with pauses', () => {
  // Paused at 10:00:30 after the first stretch (09:00:12 to 10:00:30 = 3618 s).
  const paused = {
    paused: true,
    runStartedAt: '',
    workedSeconds: 3618,
  }

  it('counts the finished stretches plus the running one', () => {
    // 1 hour already worked, and a new stretch that started 5 min 3 s ago.
    render(TimerBanner, props({ workedSeconds: 3600, runStartedAt: '2026-12-01T09:00:12' }))
    expect(screen.getByRole('timer', { name: 'Elapsed time' })).toHaveTextContent('1:05:03')
  })

  it('offers Pause while running, and no Resume', async () => {
    const p = props()
    render(TimerBanner, p)
    expect(screen.queryByRole('button', { name: 'Resume' })).not.toBeInTheDocument()
    await fireEvent.click(screen.getByRole('button', { name: 'Pause' }))
    expect(p.onpause).toHaveBeenCalledOnce()
  })

  it('shows a paused timer as paused, with the time worked so far and a Resume button', async () => {
    const p = props(paused)
    render(TimerBanner, p)
    expect(screen.getByText('paused')).toBeInTheDocument()
    expect(screen.queryByText(/^since /)).not.toBeInTheDocument()
    expect(screen.getByRole('timer', { name: 'Elapsed time' })).toHaveTextContent('1:00:18')
    expect(screen.queryByRole('button', { name: 'Pause' })).not.toBeInTheDocument()

    await fireEvent.click(screen.getByRole('button', { name: 'Resume' }))
    expect(p.onresume).toHaveBeenCalledOnce()
  })

  it('does not count while paused, and does not tick at all', async () => {
    render(TimerBanner, props(paused))
    expect(vi.getTimerCount()).toBe(0)
    await vi.advanceTimersByTimeAsync(10 * 60 * 1000)
    expect(screen.getByRole('timer', { name: 'Elapsed time' })).toHaveTextContent('1:00:18')
  })

  it('can still be stopped or discarded while paused', async () => {
    const p = props(paused)
    render(TimerBanner, p)
    await fireEvent.click(screen.getByRole('button', { name: 'Stop timer' }))
    expect(p.onstop).toHaveBeenCalledOnce()
    await fireEvent.click(screen.getByRole('button', { name: 'Discard' }))
    await fireEvent.click(screen.getByRole('button', { name: 'Yes' }))
    expect(p.ondiscard).toHaveBeenCalledOnce()
  })

  it('freezes when paused and picks up again, from now, when resumed', async () => {
    const view = render(TimerBanner, props({ workedSeconds: 0 }))
    const clock = screen.getByRole('timer', { name: 'Elapsed time' })
    await vi.advanceTimersByTimeAsync(2000)
    expect(clock).toHaveTextContent('0:05:05')

    // Go says: paused, 5 min 5 s worked.
    await view.rerender({
      ...props(),
      timer: { ...running, ...{ paused: true, runStartedAt: '', workedSeconds: 305 } },
    })
    expect(vi.getTimerCount()).toBe(0)
    await vi.advanceTimersByTimeAsync(10 * 60 * 1000) // a ten minute break
    expect(clock).toHaveTextContent('0:05:05')

    // Resumed: a new stretch begins now (09:15:20 on the fake clock).
    const now = new Date()
    const resumedAt = `2026-12-01T${String(now.getHours()).padStart(2, '0')}:${String(now.getMinutes()).padStart(2, '0')}:${String(now.getSeconds()).padStart(2, '0')}`
    await view.rerender({
      ...props(),
      timer: { ...running, ...{ paused: false, runStartedAt: resumedAt, workedSeconds: 305 } },
    })
    expect(clock).toHaveTextContent('0:05:05')
    await vi.advanceTimersByTimeAsync(3000)
    expect(clock).toHaveTextContent('0:05:08')
  })
})
