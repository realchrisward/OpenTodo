import type { Meta, StoryObj } from '@storybook/react-vite'
import { setMeta } from '../../lib/db'
import type { GiftList } from '../../lib/gifts'
import { createProject, createTask } from '../../lib/ops'
import { seeded, withSeed } from '../stories/fixtures'
import GiftsPage from './GiftsPage'

// A project's gift list (OpenSpec change gift-lists) on the frozen 14 October 2026: what
// a buyer sees, what the person it is for sees before the reveal, and turning it on.
const meta: Meta = { title: 'Screens/Gift list' }
export default meta

const base: GiftList = { active: true, reveal_on: '2026-12-25', recipient: { id: 'u-alex', name: 'Alex' }, for_me: false, hidden: false, purchases: [] }
const seed = (over: Partial<GiftList>, buy = false) => async () => {
  const id = await createProject({ name: 'Alex’s wishlist' })
  seeded.gifts = id
  const ids: string[] = []
  for (const title of ['Wool blanket, dark green', 'Cast iron pan', 'The Overstory, paperback', 'Bird feeder', 'Board game for four']) ids.push(await createTask({ title, project_id: id }))
  await setMeta(`gifts:${id}`, { ...base, ...over, purchases: buy ? [
    { task_id: ids[1], title: 'Cast iron pan', buyer: { id: 'u-sam', name: 'Sam' }, mine: false, created_at: 0 },
    { task_id: ids[2], title: 'The Overstory, paperback', buyer: { id: 'me', name: 'Kim' }, mine: true, created_at: 0 },
    { task_id: 'gone', title: 'Garden gloves', buyer: { id: 'u-sam', name: 'Sam' }, mine: false, created_at: 0 },
  ] : [] })
}
const render = () => <div className="-m-4 bg-canvas"><GiftsPage id={seeded.gifts} /></div>

/** A buyer: free items, one bought by Sam, one of mine, and one the recipient removed after it was bought. */
export const Buyer: StoryObj = { ...withSeed(seed({}, true)), render }
/** The person it is for, before the reveal: the date and nothing else. */
export const Recipient: StoryObj = { ...withSeed(seed({ for_me: true, hidden: true })), render }
/** The owner turns it on with a date. */
export const TurnOn: StoryObj = { ...withSeed(seed({ active: false, reveal_on: '', recipient: null })), render }
