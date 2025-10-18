An dispatch consists of any communication that goes from glib backend server to devices. 
Following are the different types of dispatches that can be pushed to devices

1. Messages
2. Apps Data (reminders/ Tasks etc)
3. Message delivery receipts
4. Message read receipts
5. Message reactions 


## Devices Table
We introduce a new database table `devices`. A Person can have multiple devices. Following is a sample record in the `devices` table.

```js
_id: "7wz3g8tec",
personId: "23j2k3h4",
lastActive: "online", // values can be online or a datetime (when last seen online)
nodeId: "n3", // if lastActive is 'online' the NDC (Nearest data center) id which is holding device's websocket connection. Otherwise, null
deviceInfo: {
    make: "Samsung",
    model: "S21",
    deviceType: "iPhobe", iPhone/ Android/ Mac/ PC/ iPad
}
fcmToken: "s23j324jh23gj4"
```
Note: lastActive can be updates by using websocket connection/ disconnection dispatches 
TODO: Think through showing capability of last active to other users
## Dispatches pending Table
This holds the dispatches are yet to be delivered to devices 

```js
_id: "aas23jhqk",
toDeviceId: "32jhj5gh",
dispatchType: "message",
dataId: "as232sddf", // reference to message/ any app data so that we don't have to duplicate the data for each dispatch
data: {
    // message details 
    // If device is online then we keep the actual data, so that we can avoid DB lookup. 
    // If device is not online data will be empty to 
},
createdAt: Date("2021-06-01T04:12:00"),
pushedForProcessingAt: Date("2021-06-01T04:12:00"), // Time when dispatch pushed to redis, if online same as createdAt
nodeId: "n3", // If device online, else value will be null
```
Edge cases: message deletes, message edits.

## Dispatches delivered Table 

```js
_id: "aas23jhqk",
toDeviceId: "32jhj5gh",
dispatchType: "message",
dataId: "as232sddf", // reference to message/ any app data so that we don't have to duplicate the data for each dispatch
createdAt: Date("2021-06-01T04:20:00"),
deliveredAt: Date("2021-06-01T04:20:03"),
readAt: Date("2021-06-01T04:20:10"),
```
Note: This table can also be used to show the read recipts with time
## Nodes holds devices 
- Nearest data center nodes holds the devices
- Nodes listen on their own redis queues for device dispatches and sends them to devices 


## Message sending flow end to end 

![](https://res.cloudinary.com/dnscfja6c/image/upload/v1629145907/20210817_015946_ldqzx5.jpg)


1. User sends a message to group 
2. NDC receives the message and sends it into Redis 
3. Redis stamps the message and puts it into message_processor queue 
4. MDC nodes listen on message_processor for messages and process them 
    - 4.1 Saves the message into table 
    - 4.2 Figure out what are the devices that need to be notified 
    - 4.3 Create entries into dispatches_pending table
    - 4.4 If device is online puts the dispatch into respective Node's dispatch queue
5. NDC nodes listen on dispatches queues and sends the dispatches to respective devices 
6. NDC moved the record to dispatches delivered table once the dispatch is sent to device successfully 
7. If an inactive device comes online and attaches to a NDC Node the NDC Node scans the dispatches_pending table and sends all dispatches to device    

Detaild flow: https://docs.google.com/presentation/d/1Tb5jCEcUhqpPOXd1AGTA9uMa5bfrSAURKxXTEkdCnB4/edit#slide=id.p

![](https://res.cloudinary.com/dnscfja6c/image/upload/v1629395722/Screenshot_2021-08-19_at_11.24.44_PM_beoypi.png)

## Flow on device side 
1. Device tries to establish and keep the websocket connection whenever possible i.e when app is open also via work-manager 
2. Whenever device recives the dispatches it process them and sends the acknowledgements after successfully processing those dispatches 

## NDC Node discovery
1. Device tries to make the connection to api.glib.chat 
2. The DNS resolves to nearest DC IP
3. The IP belongs to load balancer which route the request to one of the Node
4. Node receives the http request and sends http 101 statuscode and establishes the websocket connection.
## Library Support
- On the server side https://github.com/gorilla/websocket (RFC 6455 compliance, popular for GoLang)
- On the client side https://pub.dev/packages/web_socket_channel (Dart's own implementation)

## Dispatch sequence number 
We stamp the dispatches with a sequence number, based on the deviceId. This helps guarantee the dispatches sequential processing at the device side.
## Edge cases
#### 1. Dispatch pushed to queue but by the time NDC Node process the message client went offline
In this case the dispatch will be lost and when ever as the dispatch did not reach device the dispatch stays in `dispatches_pending` table so when device comes back online the pending dispatches will be processed. 

#### 2. Dispatch not created because device is not online, but device came online
No dispatch get's created, but when device comes online the Node processes all the dispatches from pending_dispatches so the dispatches will be delivered. 
#### 3. Node crashed/restarted 
- The device receives the connection close dispatch. It starts the new discovery process and eventually connects to a new node
- The Node loses the in-process dispatches and as covered in Edge Cases > 1 the pending dispatches will be re-processed 

#### 4. Device crashed after receiving the dispatch and did not process the dispatch 
The NDC Node moves the dispatch record from dispatches_pending to dispatches_delivered only after the successful acknowledgement from the device. In this case the device did not acknowledged so the dispatch stayes there and processed when ever device comes back to online

#### 5. Node consumed dispatch from queue, but for some reason failed to send it to device (websocket connection is active)
After consuming the dispatch from redis Nodes will send those dispatches to respective devices, if the delivery fails they will keep retrying. For some unknown reason even if retries faild and popped dispatch lost, then as a safety measure we can have the following logic 

Every minute NDC nodes makes a query on dispatches_pending table with the following query 

`select * from dispatches_pending where nodeId = <my_node_id> and (now - pushedForProcessingAt) > 1 minute`

If this query returns data, the node will re-process those dispatches again

## Open items
1. Message edits freeze after some time (a week?)
2. think through the message threads (1 level)
3. liverage ws for message sending as well. replacing http
4. Test the connection drops & timings. Think through a ping/pong to keep testing connection
5. No messages storage scenario 

## Message Edit scenarios
The message edits scenario is similar to the creation scenario. Following will be the differences 
1. Client sends the dispatch which already has a sequence number stamped 
2. When the server receives the dispatch and if it sees the sequence number stamped, it assumes it's an update and does not override the createdAt timestamp. It adds the updatedAt timestamp and pushes to Redis 
3. When the Lua script runs on the message, the script does not stamp the number if it's already stamped. Script push the message to inbound queues
4. One of the servers picks the message and follow the same flow to deliver the dispatch 
5. Client receives the dispatch and detects it's an update by looking at different createdAt, updatedAt times, and show the appropriate notification. 
Note: UX needs to be solved on how we need to scroll to a very old message when the user clicks on notification. 