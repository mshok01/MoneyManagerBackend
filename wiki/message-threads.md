This documents talks about the implementation details for `Threads` and `Replies` features in messages. 

## Terminology
**Threads** : Similar to slack threads, users can start conversation for a message. There can be multiple messages in a thread. 

**Replies** : Similar to replies in WhatsApp. Users can reply to a message. There can be only one reply message

## Data Model
Both threads & replies are also use exactly same structure as messages. The extra fields they contains are the `parentId` field which points to message on which thread/ reply is started. And `threadType` threadType can be `thread` or `reply` this helps UI to render the threads/ replies. 
If a thread initiated on a message we also store the total messages in that thread as count in parent message object. 

#### Parent Message 
```js
... all message fields
childrenCount: `5`
```

### Child Message (thread/ reply)

```js
... all message fields
parentId: <parent message document id>,
threadType: "thread" // thread/ reply
```


## Flow end to end
1. User long-press on existing message and get options to `Reply` and `Start thread`. 
User can right-swipe a message to get a quick reply option. User can left-swipe a message to start a thread 

2. When user creates a message as reply/ thread it continue the same path as a normal message. 

3. Thread/ reply messages use the same path as other messages for notifications and websocket push ways

4. Sequence number stamping follow same as the group's sequence number. We will not stamp separate sequence numbers for messages in the thread

## UX for threads/ replies
1. How we show threads/ replies (Pending)
2. How to notify users about unread threads i.e new messages in the thread (Pending) 