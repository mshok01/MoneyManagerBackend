#### Objective: Send Message to Marqo DB
This document outlines the flow for sending messages to Marqo DB, supporting text, image, and task types.

#### Flow:

1. Client sends message: The client sends a message to the server.
2. Message queuing and persistence:
    . The message arrives in the Message Queue.
    . It's persisted in both Redis and Firestore.
3. Message type check:
    . Upon Firestore persistence, the message's type (Text, Image, or Task) is checked.
4. Marqo DB update:
    . If the message type is valid, it's published to the upsert-vector-db Pub/Sub queue.
    . A cloud function subscribes to this queue and processes the message, upserting it into Marqo DB.

*** On Front-end, the messageType = 10 for Task, but for back-end messageType = 10 which is MessageTypeReminderConfirmation

### Metadata for Message in Marqo DB
1. MessageType == Text:
    message = {
        '_id': '',
        'Text': '',
        'MessageType':'',
        'ProfileMentions':[],
        'ParentId': '',
        'ThreadId': '',
        'FromPersonId':'',
        'SenderId':'',
        'ReceiverId' :'',
        'GroupId':'',
        'UpdatedAt':0,
        'CreatedAt': 0,
    }

2. MessageType == Image:
    message = {
        '_id': '',
        'Text': '',
        'MessageType':'',
        'ProfileMentions':[],
        'ParentId': '',
        'ThreadId': '',
        'FromPersonId':'',
        'SenderId':'',
        'ReceiverId' :'',
        'GroupId':'',
        'UpdatedAt':0,
        'CreatedAt': 0,
        'BlurHash':'',
        'MimeType':'',
        'Thumbnail':'',
        'MediaUrl':'',
    }

3. MessageType == ReminderConfirmation:
    message = {
        '_id': '',
        'Text': '',
        'MessageType':'',
        'ProfileMentions':[],
        'ParentId': '',
        'ThreadId': '',
        'FromPersonId':'',
        'SenderId':'',
        'ReceiverId' :'',
        'GroupId':'',
        'UpdatedAt':0,
        'CreatedAt':0,
        'AssignedTo':''.
        'Timestamp':0,
        'Timezone':'',
    }
