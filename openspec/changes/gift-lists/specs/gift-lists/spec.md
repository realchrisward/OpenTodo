# gift-lists

## ADDED Requirements

### Requirement: Making a gift list

The owner of a project SHALL be able to make it a gift list with a reveal date after today, and becomes its recipient. The recipient SHALL stay the same when the project changes owner.

#### Scenario: Turning it on
- **WHEN** the owner turns on the gift list with a date after today
- **THEN** members see the project as a gift list with that reveal date

#### Scenario: Another member tries
- **WHEN** a member who is not the owner tries to turn it on
- **THEN** the server answers 403 and nothing changes

#### Scenario: The project is handed over
- **WHEN** the recipient makes another member the owner before the reveal date
- **THEN** the recipient still sees no purchases

#### Scenario: Not signed in
- **WHEN** a request to a gift route has no session
- **THEN** the server answers 401

### Requirement: Marking an item purchased

A member other than the recipient, viewers included, SHALL be able to mark an item of the list purchased and to remove their own mark. An item SHALL have at most one mark.

#### Scenario: A viewer buys
- **WHEN** a viewer marks an item purchased
- **THEN** every member except the recipient sees the mark and the viewer's name

#### Scenario: Two buyers at once
- **WHEN** two members mark the same item at the same moment
- **THEN** one succeeds and the other gets 409 with the name of the member who marked it

#### Scenario: Someone else's mark
- **WHEN** a member tries to remove a mark another member made
- **THEN** the server answers 403 and the mark stays

#### Scenario: Not a member
- **WHEN** a person who is not a member asks for the list's purchases
- **THEN** the server answers 404

#### Scenario: Offline
- **WHEN** a buyer has no connection
- **THEN** the page shows the last purchases it loaded, says they may be out of date, and does not accept a mark

### Requirement: Nothing reaches the recipient before the reveal

Before the reveal date the server SHALL NOT send the recipient any purchase, count, notification or signal, and its answers to them SHALL be identical whether or not an item was purchased.

#### Scenario: Reading the list
- **WHEN** the recipient reads the gift list before the reveal date
- **THEN** the answer holds the settings and no purchases, and is the same as for a list where nothing was bought

#### Scenario: Marking as the recipient
- **WHEN** the recipient tries to mark an item before the reveal date
- **THEN** the server answers 403, the same for a bought item and one not bought

#### Scenario: Sync, history and exports
- **WHEN** an item is marked purchased and the recipient syncs, opens activity or history, or exports their data
- **THEN** none of them differs from before the mark

#### Scenario: Deleting a bought item
- **WHEN** the recipient deletes an item that was purchased
- **THEN** it is deleted with no warning to the recipient, and buyers see it under Removed from the list

### Requirement: The reveal

From the start of the reveal date in the recipient's time zone, the recipient SHALL see the purchases and who made them. Once another member has joined, the date SHALL only move later.

#### Scenario: The day comes
- **WHEN** the recipient opens the list on the reveal date
- **THEN** each purchased item shows the mark and the buyer's name

#### Scenario: Moving it earlier
- **WHEN** the recipient of a list with another member sets an earlier date
- **THEN** the server answers 409 and keeps the date, whether or not anything was bought

#### Scenario: Turning it off early
- **WHEN** the recipient turns the gift list off before the reveal date
- **THEN** purchases stay hidden from them until that date

### Requirement: Buyers can export purchases

A member who can see a list's purchases SHALL be able to download them.

#### Scenario: A buyer exports
- **WHEN** a buyer downloads the purchases
- **THEN** the file lists each purchased item, its buyer and the day it was marked

#### Scenario: The recipient exports early
- **WHEN** the recipient looks for the download before the reveal date
- **THEN** it is not offered, and the server has sent their device no purchases to put in it
