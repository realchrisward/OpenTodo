# Gift lists

## Why

People share wishlists so that others can buy from them. Buyers need to see what is already bought, and the person the gifts are for must not. A shared project cannot do this today: everything in it syncs to every member, the owner included, and ticking a task tells everyone.

## What Changes

- The owner of a project can make it a **gift list** with a **reveal date**. The owner is then its **recipient**.
- Any other member can mark an item **purchased**, and take their own mark back. Other members see the mark and who made it.
- Until the reveal date the recipient is told nothing about purchases: no mark, no count, no notification, and no difference in any answer the server gives them.
- From the reveal date the recipient sees what was bought and by whom.
- Members other than the recipient can export the purchases they can see.
- Nothing changes in a project until its owner turns the gift list on from the project menu, so there is no separate feature switch.

No new environment variable. No change to the op log. No dependency.

## Out of scope

- Reserving an item before buying it, quantities, prices and split gifts.
- Marking a purchase offline.
- Purchases in public links, webhooks, CalDAV, MCP, the assistant, the vault and the command line.
- Hiding purchases from whoever runs the server: they can read its database and backups.
- A recipient who uses a second account to join their own list as a buyer.

ROADMAP.md: none.

## Capabilities

### New Capabilities

- `gift-lists`: making a project a gift list, marking purchases, what each member sees, and the reveal.
