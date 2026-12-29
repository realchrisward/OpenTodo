# Tasks

## 1. Server

- [x] 1.1 `internal/gifts`: tables, settings and purchases, as the only package that reads them (`go test ./internal/gifts`)
- [x] 1.2 Reveal rules: time zone, later only once shared, off early, handover (table test with a fixed clock)
- [x] 1.3 Routes, policy and error codes, with a member, a non-member and a recipient test for each
- [x] 1.5 Secrecy test: record the recipient's sync, activity, history, exports, notifications, event stream and gift routes with and without purchases, and require them to be identical
- [x] 1.6 Two buyers at once: one succeeds (`go test -race`)
- [x] 1.7 Backup and restore keep purchases

## 2. Web app

- [x] 2.1 Purchases export: a CSV the page writes from the list it holds, so the server needs no second reader
- [x] 2.2 Gift list settings on the project, for the owner
- [x] 2.3 Buyer page: mark, take back, removed items, the warning about ticks and comments, offline state
- [x] 2.4 Recipient page before and after the reveal
- [x] 2.5 Sharing a gift list offers the viewer role first
- [x] 2.6 Text through `t()`, keyboard and screen reader checks

## 3. Finish

- [x] 3.1 User documentation, including what the server's owner can see
- [ ] 3.2 Try it in the published Android and iPhone apps
- [x] 3.3 Build for the Raspberry Pi and check an update from an older database
- [ ] 3.4 `make check`
