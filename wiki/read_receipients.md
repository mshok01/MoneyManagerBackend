# [Read Receipts](./images/read_receipts.png)
This document explains the flow of events to show read receipts in GlibChat

Cl1 - client 1
Cl2 - client 2
S - server

Client status codes:

- 0 - Created (in local db) - timer
- 1 - Sent (to server) - single tick
- 2 - Delivered (to receiver) - double tick
- 3 - Read (by receiver) - colored(blue) double tick

## Single Tick

- Cl1 typed the message and clicked on send button
- Store message in local database with status-0 and refresh UI
- Send message to server
- Server responds with ack message, stores the original message in db and sends it to Cl2
- Upon receiving ack message, client updates the message with status-1 and refreshes UI(shows single tick)


## Double tick (continued from single tick)

- Cl2 receives message and sends ack message to server
- Server receives ack message from Cl2, updates delivered status in server db
- Server sents delivered status(2) message to Cl1
- Cl1 receives delivered status(2) message from server, updates local db and refreshes UI (shows double tick)
- Cl1 sends ack message to server. Server removes record from pending table


- Cl2 opened chat page, send read status(3) message to server.
- Server responds with ack message to Cl2, and updates status in db.
- Server sends read status message to Cl1.
- Cl1 receives message, udpates status in local db and refreshes UI(shows double blue ticks)
- Cl1 sends ack message to server and server removes record from pending table.