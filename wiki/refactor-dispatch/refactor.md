## Repository
Repository class used to interact with multiple data layers
- Every read operation :
  - First try to get data from redis
  - if there is no data found in redis, query from firestore 
    - if record found, resync to redis
- Create new / Update record / Delete record operation:
  - Start a UOW as described below
### **We can choose between 2 option:**
**1.Queueing by collections**
Advantage:
- Later on we can group & apply batch processing
- We can promote a collection queue to priority queue ( i.e: dispatch , ... )
Disadvantage:
- We have to manually add new queue, new go routine to handle new queue, if there is new collection.

**2.Queueing by operation**
Advantage:
- No new queue needed if there is new collection
Disadvantage:
- Adding redundant latency for db operation on different collection

### **Main Solution**
- We have simplified the Transaction to only include operations for creating, updating, or deleting data in Firestore.
- Each collection in Firestore now has its own corresponding Redis queue. For example, there may be queues like "device_transaction" and "dispatch_pending_transaction". This allows us to take advantage of the queuing benefits specific to each collection.
- The Unit of Work (UOW) now follows these steps:
  1. Store transaction data in Redis.
  2. Update the changes in Redis.
  3. Add the transaction to a Firestore transaction queue based on its collection.
  4. Execute any hooks associated with the transaction, if applicable.
- Each Redis queue has a subscriber responsible for processing its transactions. Here's what it does:
  1. Acquire a distributed lock for the item to ensure exclusive access (with a time-to-live value).
  2. Consume the transaction message from the corresponding Redis queue.
  3. Publish a message to a pub/sub system, ensuring ordered delivery by using an ordering key. This helps maintain the order of writes to Firestore.
  4. Release the distributed lock for the item and remove it from the retry queue using a Lua script.
- The Google pub/sub Subscriber is responsible for the following:
  1. Reflecting the changes made in Firestore based on the received messages.
  2. Sending an acknowledgment (ack) to the pub/sub system. If there are any errors during processing, the ack is not sent, and the pub/sub system will resend the message.
Since we now use the pub/sub system for queuing and processing transactions, there is no need for a separate Retry Process. Transactions are only removed from the queue if they have been successfully published to the pub/sub system.

## Cache strategy
- Current cache strategy used: Cache Aside
  1. First try reading from cache
  2. If cache missed, query database
  3. Update cache
  4. Return data
- Cache data type in the system
  
| Key| Value | Redis data type |
|-----------|------|----------|
|Device Id|Device Object |Key value pairs|
|Device Id|Device Excerpt Object |HSet|
|device_excerpt_of_personId_ + [personId] |Device Ids|Sorted Set|
|DispatchDelivered Id|DispatchDelivered Object|Key value pairs|
|Dispatch Pending Id|Dispatch Pending Object|Key value pairs|
|dispatch_pending_for_device_ + [deviceId]|list of Dispatch Pending Id|Set|
|Group Id| Group Object | Key value pairs|
|Invite Id| Invite Object | Key value pairs|
|Invite Code| Invite Object | Key value pairs|
|Message Id| Message Object | Key value pairs|
| message_ + [groupId] + [sequenceNumber]| messageId| Key value pairs|
| [messageId] + _delivered_count| list of profile Id | Set|
| [messageId] + _read_count| list of profile Id | Set|
|Person Id| Person Object | Key value pairs|
|Profile Id| Profile Object | Key value pairs|
| profileIds_of_person_ + [personId] |list of profile Ids | Set|
| Transaction Id | Transaction Object | Key value pairs|
| Pin Id | Pin Object | Key value pairs|
| pins_of_profile_ + [profileId]|list of pin ids| Set|


## More thought
- Once the data is successfully published to the pub/sub system, we can start thinking about removing the transaction.
- We can explore the option of using the pub/sub system instead of Redis, as it offers additional scalability features such as ordering keys, message grouping, and support for multiple subscribers.
- The advantage of using pub/sub are:
  - The ability to maintain message order using a key called the ordering key. When messages have the same ordering key, they will be delivered in the order they were published. This is useful for writing data sequentially. https://cloud.google.com/pubsub/docs/ordering
  - High fault tolerance thanks to retry and ack mechanism.
  - According to https://medium.com/google-cloud/google-cloud-pub-sub-ordered-delivery-1e4181f60bc8 : If there are messages with an ordering key outstanding to a streaming pull subscriber, then additional messages that are delivered are sent to that same subscriber. If no messages are currently outstanding for an ordering key, the service delivers messages to the last subscriber to receive messages for that key on a best-effort basis.
- We should define the expected behavior if the server crashes before it can persist data to Redis. We should also determine if the same behavior can be applied to the pub/sub system. If so, we can change the priority to publish message to pub/sub first, then the 2nd priority is to write to redis. Because if data reachs pub/sub, there is high chance that it will be persisted, redis data can always be rebuilt by firestore's data.

## Current behavior when server crash before finish Action

| Handler      | Action        | Behavior if action failed | Consequence          | Client's Behavior              |
|--------------|---------------|---------------------------|----------------------|--------------------------------|
| CreateDevice | CreateDevice  | Return HTTP error 500     | Device is not created | Client catches error and tries to send a new request |
UpdateDevice| UpdateDevice| return http error 500| Device is not updated | client catch error and try to send new request |
DeleteDevice| DeleteDevice| return http error 500| Device is not deleted | client catch error and try to send new request |
DeleteDeviceOfPerson| PersistDeleteDevice| return http error 500| Device is not deleted | client catch error and try to send new request |
DispatchTypeAcknowledgement| PersistCreateDispatchDelivered| - | there is no Dispatch delivered record in redis and firestore| if other member send ACK the record will be created |
SendMessageDeliveredDispatch|PersistCreateDispatchPending| -| there is no delivered dispatch sent to this device|client resend if there is no ack received |
SendMessageReadDispatch|PersistCreateDispatchPending| -| there is no read dispatch sent to this device|client resend if there is no ack received |
CreateMessageDispatchesForDevice/SendUpdateMessage|PersistCreateDispatchPending| resend if there is no ack received from server| there is no dispatch sent to this device|- |
UpdateMessage->sendPushNotification|PersistCreateDispatchPending|-|device will not receive either message or notification|- |
SendBotAck|PersistCreateDispatchPending|-|there is no double/ blue tick on device, there is no response from FlaiBot|- |
sendMemberRelatedMessages|PersistCreateDispatchPending|-|dispatch lost, this device will not receive this message|- |
CreateGroup|PersistCreateGroup|Return HTTP error 500     | Group is not created | Client catches error and tries to send a new request |
UpdateGroup|PersistUpdateGroup|Return HTTP error 500     | Group is not updated | Client catches error and tries to send a new request |
AddGroupMember/AddGroupAdmin/RemoveGroupMember/RemoveGroupAdmin/ExitGroup|PersistUpdateGroup|Return HTTP error 304     | Group is not updated | Client catches error and tries to send a new request |
DeleteGroup|PersistDeleteGroup|Return HTTP error 500     | Group is not deleted | Client catches error and tries to send a new request |
CreateInvite|PersistCreateInvite|Return HTTP error 500     | Invite is not created | Client catches error and tries to send a new request |
UpdateInvitation/AcceptInvite/RejectInvite|PersistSaveInvite|Return HTTP error 500     | Invite is not updated | Client catches error and tries to send a new request |
StartMessageQueueProcessor|PersistCreateMessage|-|message losts forever|-|
UpdateMessage/UpdateMessageWithoutNotification/UpdateMessageDeliveryStatusWithoutNotification/|PersistSaveMessage|Return HTTP error 500     | Message is not updated | Client catches error and tries to send a new request |
CreatePerson|PersistCreatePerson|Return HTTP error 500     | Person is not created | Client catches error and tries to send a new request |
AddRecoveryAccount|PersistCreatePerson|-|Person is not created|-|
UpdatePerson|PersistSavePerson|Return HTTP error 500     | Person is not updated | Client catches error and tries to send a new request |
DeletePerson|PersistDeletePerson|Return HTTP error 500     | Person is not deleted | Client catches error and tries to send a new request |
CreatePin|PersistCreatePin|Return HTTP error 500     | Pin is not deleted | Client catches error and tries to send a new request |
UpdatePin|PersistUpdatePin|Return HTTP error 500     | Pin is not updated | Client catches error and tries to send a new request |
DeletePin|PersistDeletePin|Return HTTP error 500     | Pin is not deleted | Client catches error and tries to send a new request |
GetOrCreateBotProfile|PersistCreateProfile|-|Bot profile is not created|-|
AddRecoveryAccount->mergePerson|PersistCreateProfile|Return HTTP error 500|recovery account merged|Client catches error and tries to send a new request |
UpdateProfile|PersistSaveProfile|Return HTTP error 500|profile is not updated|Client catches error and tries to send a new request |
DeleteProfile|DeleteProfile|Return HTTP error 500|profile is not deleted|Client catches error and tries to send a new request |
### Handle Persist Data Function
```go
func handlePersistData(data OperationData) error {
	// Run lua script to
	// 1 - increase counting for transaction id
	// 2 - apply changes to redis
	// 3 - push transaction to according redis queue ( i.e : group_transaction_queue, dispatch_transaction_queue, ...)
	count, err := stampTransactionId(data)
	if err != nil {
		return fmt.Errorf("incrementing Redis counter failed: %w", err)
	}

	return nil
}
```
### Dedicated Cloud Run to consume all Redis Transaction Queue
```go
func handleConsumeRedisTransaction(data OperationData) error {
	for {
		const redisTransactionQueues = ["group_transaction_queue", "dispatch_transaction_queue", ...]
		for (var i=0;i<len(redisTransactionQueues);i++){
			// process each queue on separate go routine
			go func(){
				// alway listen to redis queue
				for {
					// redis queue help us to make sure pub/sub ordering will be exactly the same as transaction ordering
					data, err := peakRedisMessageFromQueue(redisTransactionQueues[i])
					if err != nil {
						return fmt.Errorf("can not peak redis data: %w", err)
					}

					// Publish a message to GCP Pub/Sub with the ordering key as the collection name
					pubsubMessage := constructPubSubMessage(data, count)
					orderingKey := buildOrderingKey(data)
					err = publishToPubSubWithOrderingKey(pubsubMessage, data.CollectionName, orderingKey)
					if err != nil {
						return fmt.Errorf("publishing to Pub/Sub failed: %w", err)
					}

					// after confirm successfully publish to redis then we can safely remove redis message
					redis.blpop(0)
					
					// continue working on next item
				}
			}()
		}
	}
}
```

### GCP Subscriber Function
```go
func gcpSubscriber(msg PubSubMessage) {
	// Check if the transaction_sequence_number is greater than the database record sequence number
	currentSeqNum := getFirestoreSequenceNumber(msg.DocumentID)

	if msg.TransactionSequenceNumber > currentSeqNum {
		// Apply the changes to Firestore since the condition is true
		err := applyChangesToFirestore(msg)
		if err != nil {
			log.Printf("Failed to apply changes to firestore: %s", err)
		}
	}
	// send ack back to pub/sub to confirm
	ack()
}
```

### Process Pending Transaction Function
```go
func processPendingTransaction() error {
	// Run this when the server boots up
	blockIncomingRequests()

	msg, err := pullMessageFromPubSub()
	if err != nil {
		return fmt.Errorf("failed to pull message from Pub/Sub: %w", err)
	}

	if msg != nil {
		currentSeqNum := getFirestoreSequenceNumber(msg.DocumentID)
		if msg.TransactionSequenceNumber > currentSeqNum {
			// The condition is true; apply changes to Firestore
			err := applyChangesToFirestore(msg)
			if err != nil {
				return fmt.Errorf("applying changes on bootup failed: %w", err)
			}
		}
		unblockIncomingRequests() // Unblock requests after processing
	}

	return nil
}
```

### Get Data Function
```go
func getData(key string) (Data, error) {
	// Query data from Redis
	data, err := queryRedis(key)

	if err == nil && data.Exists {
		// Data exists in Redis, return it to the user
		return data, nil
	} else {
		// No record found in Redis, query Firestore
		data, err := queryFirestore(key)
		if err != nil {
			return Data{}, fmt.Errorf("querying Firestore failed: %w", err)
		}

		// Sync data to Redis and then return to the user
		err = writeToRedis(data)
		if err != nil {
			return Data{}, fmt.Errorf("syncing data to Redis failed: %w", err)
		}

		return data, nil
	}
}
```
---
### Q&A
##### What happens if the server crashes before we publish to Pub/Sub?

**Answer:** If the server crashes before the message is published to Pub/Sub, the operation will be considered unsuccessful. The frontend may receive an HTTP error or fail to get an acknowledgment. In this case, they should attempt to resend the request.

##### What happens if the server successfully publishes to Pub/Sub and then crashes before saving data to Redis?

**Answer:** When the server crash after successfully publishing to Pub/Sub but before saving a copy of the data to Redis, the transaction remains secure because it's already on Pub/Sub. Once the server is operational again, it will process all pending messages from Pub/Sub before accepting new requests. This ensures no new messages are added to Pub/Sub during this time. After all data saved to firestore, if a read request is made and Redis does not contain the necessary record, the server will retrieve the data from Firestore, synchronize it with Redis, and then provide the information to the user.

##### How do we ensure there are no race conditions?

**Answer:** Race conditions are avoided by utilizing an ordering key when publishing messages. This key ensures that the subscriber processes messages sequentially, maintaining the correct order of operations.

---
### Ensure each Cloud Run instance has a unique subscriber identity.
When a subscription has Message ordering enabled, the subscriber clients receive messages published in the same region with the same ordering key in the order in which the messages were received by the service.
When a go server start, it create a new subscriber client , which is unique.
In this source code: line 172 new subscriber client created whenever NewClient is called -> which prove that for each go backend server, subscriber client will be different. So there will be no case when 2 go backend server can pull same message from pub/sub
https://github.com/googleapis/google-cloud-go/blob/main/pubsub/pubsub.go
According to this document :
https://cloud.google.com/pubsub/docs/ordering
When the Pub/Sub service redelivers a message with an ordering key, the Pub/Sub service also redelivers every subsequent message with the same ordering key, including acknowledged messages.
Adding postfix to ordering keys, i.e: batching every minute
group_001_message_at_2023_12_06_23_31
Can reduce quantity of message to handle if pub/sub redeliver all subsequent messages
====
### How do we ensure to publish message with correct order to pub/sub
To synchronize message publishing in a distributed multi-node system using an ordering key in Google Cloud Pub/Sub, we can utilize distributed locking mechanisms.
The basic idea is that, one client have to get a distributed lock before it can publish a message for particular ordering_keys.
Read about distributed lock:
https://redis.io/docs/manual/patterns/distributed-locks/
There is a Go package implement the algorithm
https://github.com/go-redsync/redsync

