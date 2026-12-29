// Gift lists on the device (OpenSpec change gift-lists): what was bought from a
// project, and when the person it is for may see it. Server state, never ops: the
// last answer is kept in the device's meta table and read offline; every change
// needs a connection and answers with the whole list. Until the reveal the server
// sends the recipient's devices no purchases, so there is nothing here to hide.
import { useLiveQuery } from 'dexie-react-hooks'
import { useEffect } from 'react'
import { api, ApiError } from './api'
import { db, localEpoch, setMeta } from './db'
import { getDemo } from './demoState'

export interface GiftPerson { id: string; name: string; avatar_version?: number }

export interface GiftPurchase {
  task_id: string
  /** The item's name when it was marked: it stays when the item is deleted. */
  title: string
  /** Null once the buyer's account is gone. */
  buyer: GiftPerson | null
  mine: boolean
  created_at: number
}

export interface GiftList {
  active: boolean
  /** YYYY-MM-DD; empty for a project that never was a gift list. */
  reveal_on: string
  recipient: GiftPerson | null
  for_me: boolean
  /** Purchases are still secret for me. */
  hidden: boolean
  purchases: GiftPurchase[]
}

const key = (projectId: string) => `gifts:${projectId}`

/** Runs a request and keeps its list, unless the account changed meanwhile. */
async function keep(projectId: string, request: () => Promise<GiftList>): Promise<void> {
  const epoch = localEpoch()
  const list = await request()
  if (Array.isArray(list.purchases) && localEpoch() === epoch) await setMeta(key(projectId), list)
}

/** Reads the list again; offline, on a demo or an older server the last one stays. A project no longer shared with me is forgotten. */
export async function refreshGifts(projectId: string): Promise<void> {
  if (getDemo()) return
  try {
    await keep(projectId, () => api.getGifts(projectId))
  } catch (err) {
    if (err instanceof ApiError && err.status === 404) await db.meta.delete(key(projectId))
  }
}

/** The list as this device last read it, live: undefined while loading, null when it never did. */
export function useGiftList(projectId: string): GiftList | null | undefined {
  return useLiveQuery(async () => ((await db.meta.get(key(projectId)))?.value as GiftList | undefined) ?? null, [projectId])
}

const EVERY_MS = 60_000

/** Reads the list again while `on`: at once, when the app is looked at again and once a minute. The server sends no signal, since the recipient would get it too. */
export function useGiftRefresh(projectId: string, on = true, repeat = false): void {
  useEffect(() => {
    if (!on) return
    void refreshGifts(projectId)
    if (!repeat) return
    const look = () => { if (document.visibilityState !== 'hidden') void refreshGifts(projectId) }
    const timer = setInterval(look, EVERY_MS)
    document.addEventListener('visibilitychange', look)
    return () => { clearInterval(timer); document.removeEventListener('visibilitychange', look) }
  }, [projectId, on, repeat])
}

export const setGiftList = (projectId: string, active: boolean, revealOn: string) => keep(projectId, () => api.setGifts(projectId, active, revealOn))
export const returnGift = (projectId: string, taskId: string) => keep(projectId, () => api.returnGift(projectId, taskId))

/** Marks an item; when someone else was first, the list is read again so their name shows. */
export async function buyGift(projectId: string, taskId: string): Promise<void> {
  try {
    await keep(projectId, () => api.buyGift(projectId, taskId))
  } catch (err) {
    if (err instanceof ApiError && err.code === 'already_purchased') await refreshGifts(projectId)
    throw err
  }
}
