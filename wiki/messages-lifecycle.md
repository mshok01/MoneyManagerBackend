This document describe the messages lifecycle in GlibChat. This covers both high level design and low level implementation details. 

## Terminology
NDC - Nearest data center
MDC - Main data center
Memorystore - GCP Redis as a service 
## Current problems
1. Sync issues 
2. Missing unread messages count
3. Profile pictures loading slow
## Models 
#### Groups table

```js
... All the columns from server 
profilePicture: '/1.png'
thumbnail: '/1x50_50.png'
lastOpenTime: 1627368932160
unreadMessagesCount: 2
lastSyncTime: 1627368932260
lastMessageTime: 1627368932260
```

#### Client Messages table
```js
_id: "3wzchbvf2",
from: "3wzcgpk9b", // always profile _id
to: "3wzcgkpgz", // A group._id or profile._id_profile._id.
text: "Hello There!",
type: "message", // message/ reminder/ todo etc.
media: [{
    mimeType: "image/jpeg",
    url: "https://storage.googleapis.com/v0/b/glibchat/1733050612.png",
    thumbnail: "https://storage.googleapis.com/v0/b/glibchat/1733050612_50x50.png",
    blurHash: "LEHV6nWB2yk8pyo0adR*.7kCMdnj"
}],
clientCreatedAt: 1627368932260 // client creation timestamp
createdAt: 1627368932266, // server timestamp
updatedAt: 1627368932266, // server timestamp
reactions: {
    like: ["3v37j426y", "3wnv8au9n"], //profile _ids
    heart: ["3vwuteb6d"]
}
status: 'sent' // 0 - created(in local db), 1 - sent(to server), 2 - delivered(to receiver), 3 - read (by receivers)
```

Note: 
1. Not storing names in messages tables. Mobile will start maintaining persons table in mobile with all persons details and will keep it uptodate with server. Whileloading messages to redux we will join with the from Name & from profile picture. 

#### Server Messages table

```js
_id: "3wzchbvf2",
from: "3wzcgpk9b", // always profile _id
to: "3wzcgkpgz", // A group._id or profile._id_profile._id. Server figureout whom all to send via notifications
sequenceNumber: 5, // sequence number for the message with in the group
text: "Hello There!",
type: "message", // message/ reminder/ todo etc.
media: [{
    mimeType: "image/jpeg",
    url: "https://storage.googleapis.com/v0/b/glibchat/1733050612.png",
    thumbnail: "https://storage.googleapis.com/v0/b/glibchat/1733050612_50x50.png",
    blurHash: "LEHV6nWB2yk8pyo0adR*.7kCMdnj"
}],
clientCreatedAt: 1627368932260 // client creation timestamp
createdAt: Date("2021-06-01"), // server timestamp
updatedAt: Date("2021-06-01"), // server timestamp
reactions: {
    like: ["3v37j426y", "3wnv8au9n"], //profile _ids
    heart: ["3vwuteb6d"]
}
deliveryStatus: 'sent' // 1 - received (from client), 2 - delivered(to receiver), 3 - read (by receivers)
```

## Client Message Table Statuses 

| Status | Meaning|
|--------|--------|
|created|User typed message & clicked enter|
|sending|message picked up from message-queue and call has been made to serevr, waiting for server response|
|sent| Server responded with success status & sequence number|

## Client side
1. When user creates a message, the following happens in order 
    - Insert the message in state so that the UI reflects the message 
    - Insert the message on SQLite with status `created`
    - Insert the message into message-queue
    
2. We will have a client side queue consumer which will process the messages in message-queue. Following is what happens at the queue processor for each message 
    - Pops message from queue
    - Change the status in SQLite message to `sending` 
        - If sending successful updates the row with status, sequenceNumber & server timestamp i.e `createdAt`
        - If sending faild, will keep retrying with delay (exponentially increasing) 

3. On startup of the app, we will read the messages table with statuses other than `sent` and load them into the message-queue in order of `clientCreatedAt` 

Note: message-queue is in-memory
## Server side
When message creation request received at server (NDC) following happens in sequence
1. server stamps `createdAt` timestamp to message 
2. server finds out the redis node to reach using consistent hashing technique. Reference: https://ably.com/blog/implementing-efficient-consistent-hashing
3. serevr calls the redis lua script 'insert_message.lua' 
4. script does the following two actions 
  - Finds the next sequence number with the group_id
  - Add sequence numner to message object
  - Push message object to redis's messages_queue
  - return the next sequence number
5. server receives the next sequence number
6. Insert into Firestore 
7. server adds next sequence number to message object and return the complete message object so that client can update `createdAt` & `sequenceNumber`
8. Send the notification(s) to clients 

## Client synching/ showing the messages

#### WorkManager sync
WorkManager periodically sync the new messages from server. We will keep minimum possible frequency like a minute & it can be extended by the OS based on the inactivity from user. 

Following are the steps happens when WorkManager kicks in
- Iterate over all groups available
- Creates a /sync API call with group vs `lastSyncTime` 
- Server responds with list of messages and server timestamp 
- If messages exists we will update messages table
- Update the `lastSyncTime` in groups table for all rows

#### When user opens a group
Following are the steps happens when a user opens group screen 
- Load latest 100 messages to Redux from SQLite 
- If gaps found in sequence number, show a loader saying loading messages in respective places 
- Make a call to server with `lastSyncTime` of the group 
- If messages found insert them into messages table & update redux state

### When notification comes 
- User clicks on the notification which will trigger the steps of above usecase i.e `When user opens a group`

## Queue processor design 

Sungleton Class with Queue

```
class NetworkQueue {
  static final Logger logger = Logger('NetworkQueue');
  static Queue<dynamic> messageQueue = new Queue<dynamic>();

  static void addToMessageQueue(Message message) async {
    messageQueue.add(message);
  }

  static void processPendingMessages() async {
    while (messageQueue.isNotEmpty) {
      Message message = messageQueue.removeFirst();
      await sendMessageToServer(message);
    }
  }

  static Future<void> sendMessageToServer(Message message) async {
    // Send message to server with retries 
  }
}

class OfflineToOnline {
	func registerNetworkListener() {
		final Connectivity _connectivity = Connectivity();
		_connectivity.onConnectivityChanged.listen(_connectionChange);
	}
	
	void _connectionChange(ConnectivityResult result) {
	      if(ConnectivityResult.none) {
		// No internet
	      } else {
		NetworkQueue.processPendingMessages();
	      }
    }
}
```

processPendingMessages() invoked from every message sent action, also from work manager to be on safe side

## Lua scriot insert_message.lua

```java
-- Testing: redis-cli --eval insert_message.lua g_23h23d '{"text": "hello"}'
redis.log(redis.LOG_NOTICE, "$$$ Executing Lua Script $$$")

local group_id = KEYS[1]
local message_object = KEYS[2]
local message_json = cjson.decode(tostring(message_object))

-- Get next sequence number & add to message object
local next_sequence_number = redis.call('INCR', KEYS[1])
message_json.sequenceNumber = next_sequence_number
local new_message_object = cjson.encode(message_json);

-- Push the message to queue
redis.call('LPUSH', 'messages_queue', new_message_object)

return next_sequence_number
```