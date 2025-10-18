## Save data in server and client
1. Message sent to a group g1 from user u1
2. server receives
3. Server send to all users of g1 group
4. Before sending server puts in message status table
5. Server inserts rows with message id with u1, u2, u3 ... un in Message status table with messageId, receiverId
```
-----------------------------------------------
messageId, receiverId, receivedTime, seenTime
-----------------------------------------------
1233, u1, null, null
1233, u2, null, null
1233, u3, null, null
1233, u4, null, null
-----------------------------------------------
```
6. After server receive ackn for sending completed updated the receivedTime of message and respective user
```
-----------------------------------------------
messageId, receiverId, receivedTime, seenTime
-----------------------------------------------
1233, u1, 6789045623, null
1233, u2, 6789045623, null
1233, u3, 6789045623, null
1233, u4, 6789045623, null
-----------------------------------------------
```
7. After inserts server sends message id, user id, receivedTime to message id of sender all devices
8. In Client side when user opens chat we send server a ackn with message id, seen time, user id through websockets
9. Client will also inserts above data in Message status table
10. Server updates Message status with seenTime by message id and user id
```
-----------------------------------------------
messageId, receiverId, receivedTime, seenTime
-----------------------------------------------
1233, u1, 6789045623, 6789045646
1233, u2, 6789045623, 6789045646
1233, u3, 6789045623, 6789045646
1233, u4, 6789045623, 6789045646
-----------------------------------------------
```
12. After inserts server sends message id, user id, receivedTime, seenTime to message id of sender all devices
11. Client will also upsert data in Message status table


## Save data in server only
1. Message sent to a group g1 from user u1
2. server receives
3. Server send to all users of g1 group
4. Server saves all delivered messages into Dispatches delivered Table
----------
        {
            _id: "aas23jhqk",
            toDeviceId: "32jhj5gh",
            dispatchType: "message",
            dataId: "as232sddf", // reference to message/ any app data so that we don't have to duplicate the data for each dispatch
            createdAt: Date("2021-06-01T04:20:00"),
            deliveredAt: Date("2021-06-01T04:20:03"),
            readAt: Date("2021-06-01T04:20:10"),
        }
--------------------------
5. Server updates deliveredAt for respectived evice
6. Once user reads message in any device
7. Client will ackn to server about reading
8. Server will update readAt
9. And checks message id all group members delivered or not if delivered to all devices it updates message table with deliveredAll table
10. For every read also we check all devices or read or not, if all devices read will update readAll in message table
---------
deliveredAll
readAll
11. Once deliveredAll, readAll falgs updated, server sends to all message owner devices
12. Client will update message table
13. When user clicks on message info, client will call getMessageInfo through ws
14. server will query the Dispatches delivered Table with message id and send all devices timings


