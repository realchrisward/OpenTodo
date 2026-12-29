// A project's gift list at /project/<id>/gifts (OpenSpec change gift-lists, D8): its
// members mark what they bought, and the person it is for sees it from the reveal date.
// A page of its own, because the phone apps draw some task lists natively, and marks on
// those rows would need new app releases.
import { useState } from 'react'
import { avatarUrl } from '../../lib/avatars'
import { addDaysISO, formatDate, logicalDay, logicalToday } from '../../lib/dates'
import { errorText } from '../../lib/errorText'
import { buyGift, returnGift, setGiftList, useGiftList, useGiftRefresh, type GiftList, type GiftPurchase } from '../../lib/gifts'
import { t } from '../../lib/i18n'
import { useProjectLiveSections } from '../../lib/liveData'
import { useMembership, useProjects, useProjectTaskRows } from '../../lib/localData'
import { useOnline } from '../../lib/online'
import { toCsv } from '../../lib/readableExport'
import type { Project, Task } from '../../lib/types'
import { useAction } from '../../lib/useAction'
import { ActionMenu, Avatar, Button, EmptyState, ErrorText, Field, Input, ListGroupHeader, ListRow, Notice, PageBody, PageHeader, Skeleton, type ActionItem } from '../../ui'
import { navigate } from '../router'

export default function GiftsPage({ id }: { id: string }) {
  useGiftRefresh(id, true, true)
  const gifts = useGiftList(id)
  const project = useProjects().find((p) => p.id === id)
  const online = useOnline()
  if (!project || gifts === undefined) return <PageBody width="form"><div className="py-6"><Skeleton shape="line" count={4} label={t('Loading gift list')} /></div></PageBody>
  return <Gifts key={id} project={project} gifts={gifts} online={online} />
}

function Gifts({ project, gifts, online }: { project: Project; gifts: GiftList | null; online: boolean }) {
  const membership = useMembership(project.id)
  const [dating, setDating] = useState(false)
  const { busy, error, run } = useAction({ describe: (err) => errorText(err, { offline: t('Gift lists need a connection.') }) })
  const back = { label: project.name, onClick: () => navigate({ view: 'project', id: project.id }) }
  const name = gifts?.recipient?.name ?? ''
  const mayStart = gifts ? gifts.for_me || (!gifts.recipient && (membership?.role ?? 'owner') === 'owner') : false
  const off = !gifts?.active
  const day = gifts?.reveal_on ? formatDate(gifts.reveal_on, 'long') : ''

  const items: ActionItem[] = gifts && !gifts.hidden && gifts.purchases.length > 0
    ? [{ kind: 'action', id: 'download', label: t('Download purchases'), icon: 'download', onSelect: () => void download(gifts.purchases) }] : []
  if (gifts?.for_me && !off) {
    items.push({ kind: 'action', id: 'date', label: t('Change reveal date'), icon: 'calendar-days', onSelect: () => setDating(true) })
    items.push({ kind: 'action', id: 'off', label: t('Turn off gift list'), icon: 'x', onSelect: () => void run(() => setGiftList(project.id, false, '')) })
  }

  const offline = !online && <Notice>{t('You are offline. Purchases may be out of date.')}</Notice>
  let body
  if (!gifts) {
    body = online ? <Skeleton shape="line" count={4} label={t('Loading gift list')} /> : <Notice>{t('Gift lists need a connection.')}</Notice>
  } else if (mayStart && (off || dating)) {
    body = <RevealForm gifts={gifts} busy={busy || !online} onCancel={dating ? () => setDating(false) : undefined}
      onSave={(date) => void run(async () => { await setGiftList(project.id, true, date); setDating(false) })} />
  } else if (off) {
    body = <EmptyState title={t('This project is not a gift list.')} />
  } else if (gifts.hidden) {
    body = <Notice action={<Button size="sm" onClick={() => setDating(true)} data-gift-date>{t('Change date')}</Button>}>{t('Purchases are revealed on {date}.', { date: day })}</Notice>
  } else {
    body = <>
      {!gifts.for_me && <Notice>{gifts.reveal_on > logicalToday()
        ? t('Purchases stay hidden from {name} until {date}. {name} can still see ticks and comments.', { name, date: day })
        : t('Revealed to {name} on {date}.', { name, date: day })}</Notice>}
      <Items project={project} gifts={gifts} disabled={busy || !online}
        onToggle={(task, buy) => void run(() => (buy ? buyGift : returnGift)(project.id, task))} />
    </>
  }
  return (
    <PageBody width="form" data-gifts={project.id}>
      <PageHeader title={gifts && !off && !gifts.for_me && name ? t('Gifts for {name}', { name }) : t('Gift list')} back={back} help="gift-list"
        menu={items.length > 0 ? <ActionMenu label={t('Gift list actions')} groups={[{ items }]} /> : undefined} />
      <div className="max-w-[42rem] space-y-4 pb-8">
        {gifts && offline}
        {error && <ErrorText size="body">{error}</ErrorText>}
        {body}
      </div>
    </PageBody>
  )
}

function RevealForm({ gifts, busy, onSave, onCancel }: { gifts: GiftList; busy: boolean; onSave: (date: string) => void; onCancel?: () => void }) {
  const tomorrow = addDaysISO(logicalToday(), 1)
  const [date, setDate] = useState(gifts.reveal_on >= tomorrow ? gifts.reveal_on : '')
  return (
    <form className="space-y-4" onSubmit={(e) => { e.preventDefault(); if (date) onSave(date) }} data-gift-form>
      <Field label={t('Reveal date')} hint={t('You see what others bought from this day. On a shared list it can only move later.')}>
        <Input type="date" className="w-44" min={tomorrow} value={date} onChange={(e) => setDate(e.target.value)} />
      </Field>
      <div className="flex gap-2">
        <Button type="submit" variant="primary" disabled={busy || !date}>{gifts.active ? t('Save') : t('Turn on gift list')}</Button>
        {onCancel && <Button variant="ghost" onClick={onCancel}>{t('Cancel')}</Button>}
      </div>
    </form>
  )
}

/** The project's items in the list's own order, top level only. */
function useItems(projectId: string): Task[] {
  const order = new Map(useProjectLiveSections(projectId).map((s, i) => [s.id, i]))
  const at = (x: Task) => (x.section_id ? order.get(x.section_id) ?? -1 : -1)
  return useProjectTaskRows(projectId).filter((x) => !x.deleted_at && !x.parent_id).sort((a, b) => at(a) - at(b) || a.position - b.position)
}

function Items({ project, gifts, disabled, onToggle }: { project: Project; gifts: GiftList; disabled: boolean; onToggle: (task: string, buy: boolean) => void }) {
  const items = useItems(project.id)
  const bought = new Map(gifts.purchases.map((p) => [p.task_id, p]))
  const shown = new Set(items.map((x) => x.id))
  const removed = gifts.purchases.filter((p) => !shown.has(p.task_id))
  const mark = (p: GiftPurchase | undefined, id: string, title: string) => {
    if (!p) return gifts.for_me ? null : <Button size="sm" disabled={disabled} onClick={() => onToggle(id, true)} aria-label={t('Mark purchased: {title}', { title })} data-gift-buy={id}>{t('Mark purchased')}</Button>
    if (p.mine) return <Button size="sm" variant="ghost" icon="check" disabled={disabled} onClick={() => onToggle(id, false)} aria-label={t('Purchased by you: {title}. Take it back', { title })} data-gift-return={id}>{t('By you')}</Button>
    const by = p.buyer?.name ?? t('Someone')
    return <span className="flex items-center gap-2 px-2 text-meta text-muted" data-gift-by={id}><Avatar id={p.buyer?.id ?? ''} name={by} src={p.buyer?.avatar_version ? avatarUrl(p.buyer.id, p.buyer.avatar_version) : undefined} /><span className="user-text">{by}</span></span>
  }
  if (items.length === 0 && removed.length === 0) return <EmptyState title={t('Nothing on this list yet.')} />
  return <>
    <div data-gift-items>
      {items.map((x) => {
        const title = x.title || t('Untitled')
        return <ListRow key={x.id} ariaLabel={title} menu={mark(bought.get(x.id), x.id, title)}
          label={<button type="button" className="user-text text-start hover:underline focus-visible:outline-2 focus-visible:outline-focus" onClick={() => navigate({ view: 'task', id: x.id })}>{title}</button>} />
      })}
    </div>
    {removed.length > 0 && (
      <div data-gift-removed>
        <ListGroupHeader title={t('Removed from the list')} count={removed.length} countLabel={(n) => t('{n, plural, one {# item} other {# items}}', { n })} />
        {removed.map((p) => <ListRow key={p.task_id} label={p.title || t('Untitled')} menu={mark(p, p.task_id, p.title)} />)}
      </div>
    )}
  </>
}

/** The purchases as a CSV file, from the list on this device: the recipient's has none before the reveal. */
async function download(purchases: GiftPurchase[]): Promise<void> {
  const csv = toCsv([[t('Item'), t('Buyer'), t('Date')], ...purchases.map((p) => [p.title, p.buyer?.name ?? '', logicalDay(p.created_at, 0)])])
  const { saveFile } = await import('../../lib/saveFile')
  await saveFile(new Blob([csv], { type: 'text/csv' }), 'gifts.csv')
}
