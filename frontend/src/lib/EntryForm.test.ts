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
