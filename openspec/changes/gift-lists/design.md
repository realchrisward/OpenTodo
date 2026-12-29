# Design

## Context

Scopes are the unit of sharing in sync: whoever sees a scope receives all of it, history included. Anything written as an op in a shared project therefore reaches the recipient's devices. `habit-partners` met the same limit and keeps its messages as server state.

## Decisions

### D1. A purchase is server state, never an op

Purchases live in a table of their own, like `habit_cheers`. Sync, activity, history, Trash and the exports read the op log, so they cannot carry a purchase. Rejected:

- **A field on the task, filtered per member.** Every reader of the op log would need the filter, and one miss tells the recipient.
- **A second shared project for the buyers.** Its membership would have to follow the list's, and it would appear as a project of its own.

### D2. The recipient is stored, not derived from the role

`recipient_id` is set when the project becomes a gift list. Handing the project to another member makes the old owner an admin; they stay the recipient, and purchases stay hidden from them.

### D3. The recipient gets the same answer whether or not anything was bought

Before the reveal, every purchase route answers the recipient from the list's settings alone and does not read the purchases table. There is no count and no "something changed" signal. Removing an item gives no warning that it was bought, because a warning would tell.

### D4. The reveal date only moves later once the list is shared

While the recipient is the only member, any date from tomorrow on is accepted. Once another member has joined, an earlier date is refused, whether or not anything was bought. Turning the gift list off before the reveal keeps purchases hidden from the recipient until the stored date. The day starts at midnight in the recipient's time zone, by the server's clock.

### D5. Marking needs a connection

One item has at most one purchase, enforced by the primary key, so two buyers cannot both succeed. An offline mark could promise a gift twice. The last list a buyer loaded is cached on their device and is readable offline.

### D6. Buyers join as viewers

Sharing a gift list offers the viewer role first. An editor can still tick or change an item, and any member can comment, and the recipient sees both. The gift page says so and offers only **Purchased**.

### D7. A bought item that goes away stays visible to buyers

The purchase keeps the item's title from when it was marked. If the recipient deletes the item, buyers still see it under **Removed from the list**, so the buyer knows.

### D8. A page of its own

Gift lists open on their own web page. The phone apps draw some task lists natively from a fixed contract, so a mark on those rows would need new app releases.

### D9. The page, drawn before it is built

`Proposals/gift-lists` in the workbench: **A: One list** keeps the list's order with a button on each item, **B: Grouped** splits what is left to buy from what is bought. **The person it is for** is the same in both. A was built first: B's checkboxes look like the task ticks the recipient can see. The person who runs this copy has not confirmed the choice yet, so the drawing stays.

## Data model

Two tables. No op field and no Dexie entity in the op log.

| Table | Columns |
| --- | --- |
| `gift_lists` | `project_id` (primary key), `recipient_id`, `reveal_on`, `active`, `created_at` |
| `gift_purchases` | `project_id` and `task_id` (primary key together), `title`, `buyer_id`, `created_at` |

Deleting the recipient's account deletes the list's rows. Deleting a buyer's account keeps the purchase without a name.

**While this lives in a fork**, the tables are created with `CREATE TABLE IF NOT EXISTS` after the numbered migrations. `store.Migrate` skips files numbered at or below the database's version, so a fork's own number could make it skip a later official migration. The version offered upstream uses the next free number.

## Routes

Session only, closed in a demo.

| Route | Who | What |
| --- | --- | --- |
| `GET /api/v1/projects/{id}/gifts` | members | Settings; purchases for buyers, and for the recipient after the reveal |
| `PUT /api/v1/projects/{id}/gifts` | owner to turn on; recipient afterwards | Turn on or off, set the reveal date |
| `PUT /api/v1/projects/{id}/gifts/{taskId}` | members except the recipient | Mark purchased |
| `DELETE /api/v1/projects/{id}/gifts/{taskId}` | the buyer | Take the mark back |

A person who is not a member gets 404, as for any project they cannot see.

## Risks

- **A buyer gives it away** by ticking or commenting. D6 warns; it cannot prevent it.
- **A new reader of the table** could leak later. One package owns the table, and one test compares every recipient-facing answer with and without purchases.
