// @vitest-environment happy-dom
// Gift lists in the app (OpenSpec change gift-lists).
import 'fake-indexeddb/auto'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { db, useDatabase } from '../../lib/db'
import type { GiftList } from '../../lib/gifts'
import { createProject, createTask, deleteTask, resetDeviceId } from '../../lib/ops'
import { click, mockFetch, render, type, waitFor } from '../../ui/test-utils'
import { parseRoute, routePath } from '../router'
import GiftsPage from './GiftsPage'

let n = 0
let server: GiftList
let sent: { method: string; path: string; body: unknown }[] = []
let project = '', pan = '', book = ''
beforeEach(async () => {
  vi.useFakeTimers({ toFake: ['Date'] })
  vi.setSystemTime(new Date(2026, 9, 14, 12, 0))
  useDatabase(`gifts-${Date.now()}-${n++}`)
  await db.meta.put({ key: 'userId', value: 'u1' })
  resetDeviceId()
  project = await createProject({ name: 'Wishlist' })
  pan = await createTask({ title: 'Pan', project_id: project })
  book = await createTask({ title: 'Book', project_id: project })
  server = { active: true, reveal_on: '2026-12-25', recipient: { id: 'alex', name: 'Alex' }, for_me: false, hidden: false, purchases: [] }
  sent = []
  mockFetch((method, path, init) => {
    if (!path.includes('/gifts')) return {}
    if (method !== 'GET') sent.push({ method, path, body: init?.body ? JSON.parse(String(init.body)) : undefined })
    return server
  })
})
afterEach(() => { vi.useRealTimers(); vi.unstubAllGlobals(); vi.restoreAllMocks() })

const $ = <E extends HTMLElement>(s: string) => document.querySelector<E>(s)
const buys = (task_id: string, title: string, name: string, mine = false) => ({ task_id, title, buyer: { id: name, name }, mine, created_at: 0 })

describe('the gift list page', () => {
  it('has an address of its own', () => {
    expect(parseRoute('/project/p1/gifts')).toEqual({ view: 'gifts', id: 'p1' })
    expect(routePath({ view: 'gifts', id: 'p1' })).toBe('/project/p1/gifts')
  })

  it('lets a buyer mark an item and take it back, and shows who bought another', async () => {
    server.purchases = [buys(book, 'Book', 'Sam')]
    const r = await render(<GiftsPage id={project} />)
    await waitFor(() => !!$(`[data-gift-by="${book}"]`), 'Sam bought the book')
    expect($(`[data-gift-buy="${book}"]`)).toBeNull()
    expect(document.body.textContent).toContain('Purchases stay hidden from Alex until')
    server = { ...server, purchases: [...server.purchases, buys(pan, 'Pan', 'Me', true)] }
    await click($(`[data-gift-buy="${pan}"]`)!)
    await waitFor(() => !!$(`[data-gift-return="${pan}"]`), 'marked by me')
    await click($(`[data-gift-return="${pan}"]`)!)
    await waitFor(() => sent.length === 2, 'taken back')
    expect(sent.map((x) => `${x.method} ${x.path}`)).toEqual([`PUT /api/v1/projects/${project}/gifts/${pan}`, `DELETE /api/v1/projects/${project}/gifts/${pan}`])
    await r.unmount()
  })

  it('keeps a bought item that was removed in sight of the buyers', async () => {
    server.purchases = [buys(pan, 'Pan', 'Sam')]
    await deleteTask(pan)
    const r = await render(<GiftsPage id={project} />)
    await waitFor(() => !!$('[data-gift-removed]'), 'the removed group')
    expect($('[data-gift-removed]')!.textContent).toContain('Pan')
    await r.unmount()
  })

  it('tells the person it is for the date and nothing else', async () => {
    server = { ...server, for_me: true, hidden: true }
    const r = await render(<GiftsPage id={project} />)
    await waitFor(() => !!$('[data-gift-date]'), 'the date')
    expect($('[data-gift-items]')).toBeNull()
    expect(document.body.textContent).toContain('Purchases are revealed on')
    await r.unmount()
  })

  it('is read only without a connection', async () => {
    server.purchases = [buys(book, 'Book', 'Sam')]
    let r = await render(<GiftsPage id={project} />)
    await waitFor(() => !!$(`[data-gift-by="${book}"]`), 'loaded')
    await r.unmount()
    vi.spyOn(navigator, 'onLine', 'get').mockReturnValue(false)
    mockFetch(() => { throw new TypeError('offline') })
    r = await render(<GiftsPage id={project} />)
    await waitFor(() => !!$(`[data-gift-by="${book}"]`), 'the last list')
    expect(document.body.textContent).toContain('You are offline')
    expect($<HTMLButtonElement>(`[data-gift-buy="${pan}"]`)!.disabled).toBe(true)
    await r.unmount()
  })

  it('turns on with a date', async () => {
    server = { active: false, reveal_on: '', recipient: null, for_me: false, hidden: false, purchases: [] }
    const r = await render(<GiftsPage id={project} />)
    await waitFor(() => !!$('[data-gift-form]'), 'the form')
    await type($<HTMLInputElement>('[data-gift-form] input')!, '2026-12-25')
    await click($('[data-gift-form] button[type=submit]')!)
    await waitFor(() => sent.length === 1, 'sent')
    expect(sent[0].body).toEqual({ active: true, reveal_on: '2026-12-25' })
    await r.unmount()
  })
})
