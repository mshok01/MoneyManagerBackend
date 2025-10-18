# Order of events in messaging system

1. Message is generated (the user presses "send")
2. Message is sent to a server.
3. Message is forwarded by the server to the recipient.
4. Message is seen by the recipient.

In addition, these things happen, interleaved with the above:

5. Sender learns from the server that the server has received the message.
6. Sender learns from the server that the recipient has recieved the message.
7. Sender learns from the server that the recipient has seen the message.

## Problems

- Ordering of multiple messages on multiple devices is uncertain
- It gets even harder when users' clocks are set incorrectly, or when messages are sent but take a hours to reach a server, maybe because the user has lost cell tower coverage

There are two parts to this question:

When do we timestamp messages?

- When they're generated on a local device, meaning the time might be very incorrect because the local clock is incorrectly set.
- When the message reaches the first server, which means that it could be off by hours or days from when the message was actually sent.
- When the message is received by each recipient, meaning that it could differ from device to device.
- Not at all, meaning there are no timestamps for messages, which makes it hard to see if a message was sent weeks ago or just now, but also that this problem becomes much easier.

Second, in what order should the messages be shown?

- In the order of the timestamps, however they are decided

### Single device per account scenario (ex whatsapp)

Maintain 3 timestamps in client(sender and receiver)

- sender
  - created_at  : message created time
  - inserted_at : same as created_at
  - updated_at  : same as created_at for creation and different if message is udpated(reminder/deleted)
- Receiver
  - created_at  : server created_at time
  - inserted_at : time at which receiver received message
  - updated_at  : time at which message is updated(reminder/message deleted)

Maintain 2 timestamps in server

- created_at : time at which server received message
- updated_at : time at which message updated in server

Clients(both sender and receiver) shows created_at timestamp in message and orders messages by inserted_at

A: sender
B: receiver

- A created message M1 - created_at, updated_at and inserted_at -  timestamp T1
- M1 sent to server - created_at, updated_at -  timestamp T2
- M1 forwarded to B - B receives M1 (created_at, updated_at - T2, inserted_at - T3)

While recovering all timestamps will be as per server timesamps

### Multiple devices per account scenario(ex slack)

A: sender
B: receiver
C: sender's another device

Maintain 2 timestamps in client(sender and receiver)

- sender
  - created_at  : message created time (this time will be updated once acknowledgement received from server)
  - updated_at  : same as created_at for creation and different if message is udpated(reminder/deleted)
- Receiver
  - created_at  : server created_at time
  - updated_at  : time at which message is updated(reminder/message deleted)

Maintain 2 timestamps in server

- created_at : time at which server received message
- updated_at : time at which message updated in server

Messages are ordered by created_at and created_at time will be shown in message. server and client timestamps will be same in for every message

- A created message M1 - created_at, updated_at -  timestamp T1
- M1 sent to server - created_at, updated_at -  timestamp T2
- Server sent acknowledgement to A - A update's created_at timestamp with new current timestamp(will be same as T2)
- M1 forwarded to B and C - B and C receives M1 - created_at, updated_at - T2

Currently we are implementing Multiple devices schenario in GlibChat
