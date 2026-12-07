import { cleanup, fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { Entry, Project } from './api'
import { EntryService } from './api'
import EntryForm from './EntryForm.svelte'

vi.mock('./api', () => ({
  EntryService: { Add: vi.fn(), Update: vi.fn(), Delete: vi.fn(), ListDay: vi.fn() },
  ProjectService: {},
}))

const work: Project = { id: 1, name: 'Work', color: '#4f7cff', archived: false }
const home: Project = { id: 2, name: 'Home', color: '#ff5a4d', archived: false }
const old: Project = { id: 3, name: 'Old', color: '#9aa6c0', archived: true }

const saved: Entry = {
  id: 10,
  projectId: 1,
  projectName: 'Work',
  projectColor: '#4f7cff',
  date: '2026-12-01',
  start: '09:00',
  end: '11:30',
  minutes: 150,
  note: 'standup',
}

const add = vi.mocked(EntryService.Add)
const update = vi.mocked(EntryService.Update)

beforeEach(() => vi.clearAllMocks())
afterEach(cleanup)

function props(extra: Record<string, unknown> = {}) {
  return {
    projects: [work, home, old],
    date: '2026-12-01',
    onsaved: vi.fn(),
    onneedproject: vi.fn(),
    ...extra,
  }
}

describe('EntryForm', () => {
  it('asks for a project first when none is usable', async () => {
    const p = props({ projects: [old] })
    render(EntryForm, p)
    await fireEvent.click(screen.getByRole('button', { name: 'Add a project' }))
    expect(p.onneedproject).toHaveBeenCalled()
  })

  it('does not offer archived projects for new entries', () => {
    render(EntryForm, props())
    const names = screen.getAllByRole('option').map((o) => o.textContent)
    expect(names).toEqual(['Work', 'Home'])
  })

  it('submits the typed values, then clears the form and reports the saved entry', async () => {
    add.mockResolvedValue(saved)
    const p = props()
    render(EntryForm, p)

    await fireEvent.input(screen.getByLabelText('When'), { target: { value: '09:00–11:30' } })
    await fireEvent.input(screen.getByLabelText('Note'), { target: { value: 'standup' } })
    await fireEvent.click(screen.getByRole('button', { name: 'Add entry' }))

    await waitFor(() => expect(p.onsaved).toHaveBeenCalledWith(saved))
    expect(add).toHaveBeenCalledWith({
      projectId: 1,
      date: '2026-12-01',
      when: '09:00–11:30',
      note: 'standup',
    })
    expect(screen.getByLabelText('When')).toHaveValue('')
    expect(screen.getByLabelText('Note')).toHaveValue('')
  })

  it('shows the error from Go and keeps what was typed', async () => {
    add.mockRejectedValue(new Error('the end time must be after the start time'))
    const p = props()
    render(EntryForm, p)

    await fireEvent.input(screen.getByLabelText('When'), { target: { value: '11-9' } })
    await fireEvent.click(screen.getByRole('button', { name: 'Add entry' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('after the start')
    expect(screen.getByLabelText('When')).toHaveValue('11-9')
    expect(p.onsaved).not.toHaveBeenCalled()
  })

  it('prefills when editing and updates by id', async () => {
    update.mockResolvedValue(saved)
    const p = props({ entry: saved })
    render(EntryForm, p)

    expect(screen.getByLabelText('When')).toHaveValue('09:00–11:30')
    expect(screen.getByLabelText('Note')).toHaveValue('standup')

    await fireEvent.click(screen.getByRole('button', { name: 'Save changes' }))
    await waitFor(() => expect(p.onsaved).toHaveBeenCalled())
    expect(update).toHaveBeenCalledWith(10, {
      projectId: 1,
      date: '2026-12-01',
      when: '09:00–11:30',
      note: 'standup',
    })
    expect(add).not.toHaveBeenCalled()
  })

  it('keeps an archived project selectable for the entry being edited', () => {
    render(EntryForm, props({ entry: { ...saved, projectId: 3, projectName: 'Old' } }))
    const names = screen.getAllByRole('option').map((o) => o.textContent)
    expect(names).toContain('Old (archived)')
  })
})

describe('EntryForm start timer button', () => {
  const timerProp = (extra: Record<string, unknown> = {}) => ({
    running: false,
    onstart: vi.fn().mockResolvedValue(undefined),
    ...extra,
  })

  it('is not there unless the page offers a timer', () => {
    render(EntryForm, props())
    expect(screen.queryByRole('button', { name: /Start timer/ })).not.toBeInTheDocument()
  })

  it('starts a timer on the chosen project with the note, then clears the note', async () => {
    const timer = timerProp()
    render(EntryForm, props({ timer }))
    await fireEvent.change(screen.getByLabelText('Project'), { target: { value: '2' } })
    await fireEvent.input(screen.getByLabelText('Note'), { target: { value: 'standup' } })

    await fireEvent.click(screen.getByRole('button', { name: /Start timer/ }))

    await waitFor(() => expect(timer.onstart).toHaveBeenCalledWith(2, 'standup', ''))
    await waitFor(() => expect(screen.getByLabelText('Note')).toHaveValue(''))
    expect(add).not.toHaveBeenCalled() // starting a timer is not adding an entry
  })

  it('is disabled while a timer is already running', () => {
    render(EntryForm, props({ timer: timerProp({ running: true }) }))
    const button = screen.getByRole('button', { name: /Start timer/ })
    expect(button).toBeDisabled()
    expect(button).toHaveAttribute('title', 'A timer is already running')
  })

  it('shows why a timer could not be started and keeps the note', async () => {
    const timer = timerProp({
      onstart: vi.fn().mockRejectedValue(new Error('that project is archived')),
    })
    render(EntryForm, props({ timer }))
    await fireEvent.input(screen.getByLabelText('Note'), { target: { value: 'keep me' } })
    await fireEvent.click(screen.getByRole('button', { name: /Start timer/ }))

    expect(await screen.findByRole('alert')).toHaveTextContent('archived')
    expect(screen.getByLabelText('Note')).toHaveValue('keep me')
  })

  it('is not offered when editing an existing entry', () => {
    render(EntryForm, props({ timer: timerProp(), entry: saved }))
    expect(screen.queryByRole('button', { name: /Start timer/ })).not.toBeInTheDocument()
  })

  it('starts the timer from the time typed in When, then clears it', async () => {
    const timer = timerProp()
    render(EntryForm, props({ timer }))
    await fireEvent.input(screen.getByLabelText('When'), { target: { value: '9' } })

    await fireEvent.click(screen.getByRole('button', { name: /Start timer/ }))

    await waitFor(() => expect(timer.onstart).toHaveBeenCalledWith(1, '', '9'))
    await waitFor(() => expect(screen.getByLabelText('When')).toHaveValue(''))
    expect(add).not.toHaveBeenCalled() // "9" is a start time here, not nine hours
  })

  it('keeps what was typed in When if Go refuses the start time', async () => {
    const timer = timerProp({
      onstart: vi.fn().mockRejectedValue(new Error("09:00 hasn't happened yet (it is 08:12)")),
    })
    render(EntryForm, props({ timer }))
    await fireEvent.input(screen.getByLabelText('When'), { target: { value: '9' } })
    await fireEvent.click(screen.getByRole('button', { name: /Start timer/ }))

    expect(await screen.findByRole('alert')).toHaveTextContent("hasn't happened yet")
    expect(screen.getByLabelText('When')).toHaveValue('9')
  })

  it('explains that When sets the start time, on the new-entry form only', () => {
    const { unmount } = render(EntryForm, props({ timer: timerProp() }))
    expect(screen.getByText(/type it in When first/)).toBeInTheDocument()
    unmount()
    render(EntryForm, props())
    expect(screen.queryByText(/type it in When first/)).not.toBeInTheDocument()
  })
})
