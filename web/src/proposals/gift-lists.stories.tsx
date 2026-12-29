import type { Meta, StoryObj } from '@storybook/react-vite'
import { useState } from 'react'
import { ActionMenu, Avatar, Button, Checkbox, Icon, ListGroupHeader, ListRow, Notice, PageBody, PageHeader } from '../ui'

// OpenSpec change gift-lists, tasks 2.2-2.3: the page the members of a gift list mark
// purchases on. A keeps the list's own order, B groups what is left to buy. The person
// the list is for sees the third story until the reveal date.
interface Gift { id: string; title: string; link?: string; by?: string }
const GIFTS: Gift[] = [
  { id: '1', title: 'Wool blanket, dark green' },
  { id: '2', title: 'Cast iron pan', link: 'example.com', by: 'Sam' },
  { id: '3', title: 'The Overstory, paperback', by: 'You' },
  { id: '4', title: 'Bird feeder', link: 'example.com' },
  { id: '5', title: 'Board game for four' },
]

function useGifts() {
  const [gifts, set] = useState(GIFTS)
  return [gifts, (id: string) => set(gifts.map((g) => (g.id === id ? { ...g, by: g.by ? undefined : 'You' } : g)))] as const
}

const menu = <ActionMenu label="Gift list actions" groups={[{ items: [{ kind: 'action', id: 'download', label: 'Download purchases', icon: 'download', onSelect: () => {} }] }]} />
const back = { label: 'Alex’s wishlist', onClick: () => {} }

function Warning() {
  return <Notice>Purchases stay hidden from Alex until 25 December. Alex can still see ticks and comments.</Notice>
}

function Page({ children }: { children: React.ReactNode }) {
  return (
    <PageBody width="form">
      <PageHeader title="Gifts for Alex" back={back} menu={menu} />
      <div className="max-w-[42rem] space-y-4"><Warning />{children}</div>
    </PageBody>
  )
}

function OneList() {
  const [gifts, toggle] = useGifts()
  return (
    <Page>
      <div>
        {gifts.map((g) => (
          <ListRow key={g.id} label={g.title} meta={g.link}
            menu={!g.by ? <Button size="sm" onClick={() => toggle(g.id)}>Mark purchased</Button>
              : g.by === 'You' ? <Button size="sm" variant="ghost" icon="check" onClick={() => toggle(g.id)}>By you</Button>
                : <span className="flex items-center gap-2 px-2 text-meta text-muted"><Avatar id={g.by} name={g.by} />{g.by}</span>} />
        ))}
      </div>
    </Page>
  )
}

function Grouped() {
  const [gifts, toggle] = useGifts()
  const left = gifts.filter((g) => !g.by)
  const bought = gifts.filter((g) => g.by)
  const row = (g: Gift) => g.by && g.by !== 'You'
    ? <ListRow key={g.id} leading={<Icon name="check" size="sm" />} label={g.title} meta={`Purchased by ${g.by}`} />
    : <div key={g.id} className="px-3 py-2"><Checkbox className="w-full" checked={!!g.by} onChange={() => toggle(g.id)} label={g.title} description={g.by ? 'Purchased by you' : g.link} /></div>
  return (
    <Page>
      <div>
        <ListGroupHeader title="Still to buy" count={left.length} />
        {left.map(row)}
      </div>
      <div>
        <ListGroupHeader title="Purchased" count={bought.length} />
        {bought.map(row)}
      </div>
    </Page>
  )
}

function ForMe() {
  return (
    <PageBody width="form">
      <PageHeader title="Gift list" back={back} />
      <div className="max-w-[42rem]"><Notice action={<Button size="sm">Change date</Button>}>Purchases are revealed on 25 December.</Notice></div>
    </PageBody>
  )
}

const meta: Meta = { title: 'Proposals/gift-lists', tags: ['no-visual', '!autodocs'], parameters: { layout: 'fullscreen' } }
export default meta
export const AOneList: StoryObj = { name: 'A: One list', render: () => <OneList /> }
export const BGrouped: StoryObj = { name: 'B: Grouped', render: () => <Grouped /> }
export const TheirOwnView: StoryObj = { name: 'The person it is for', render: () => <ForMe /> }
