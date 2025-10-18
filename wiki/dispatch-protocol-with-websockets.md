This document describes about the Dispatch Protocol build on top of the raw websockets to achieve the following 

1. Guaranteed dispatch delivery - acknowledgements & retries 
2. Dispatch types - receiver can handle the incoming messages in a better way
3. Better handling connections - heartbeats, proactively terminating stale connections


## Dispatch structure 

```js
{
    headers: {
        id: <unique_event_id>, //uuid
        createdAt: <milliseconds>,
        senderType: 0 // 0-client, 1-server
        senderId: "<device_id/ node_id>", // device_id if sender is client node_id if sender is server
        receiverId: "<device_id/ node_id>"
        eventType: 1
    },
    payload : {
        // dispatch specific data
    }
}

```

### Dispatch types

0 - 1000 range is dedicated to the protocol specific dispatches

\> 1000 can be used for application dispatches

| Dispatch Type | Description |
|--------|--------|
|1|registrationResponse|
|2|ping/pong|
|3|acknowledgement|
|1001|message|
|1002|reaction|


## Acknowledgements implementation
Both client & server rely on acknowledgements to know whether or not the dispatch received at the destination. When client/ server receives any dispatch other than acknowledgement dispatch they immediately send an acknowledgement dispatch back. 

> **What happens if acknowledgement lost?**

From the sender side, this is same as the original dispatch failed to deliver. So the sender retry the dispatch. As the dispatches are idempotent there is no harm in replay 

![](https://res.cloudinary.com/dnscfja6c/image/upload/v1631218472/Screenshot_2021-09-10_at_1.44.07_AM_ektwof.png)

https://docs.google.com/presentation/d/1RqjP9xY-YPzCTU-1I9UEYd__GYOkymfeX1hLdgvFcdw/edit#slide=id.p


## Heartbeats & proactively terminating stale connections
Every time we receive a dispatch via websocket channel we store that last dispatch received timestamp. We will also have a timer thread which ticks every `5` seconds and sends a ping message if there are no dispatches received in last `5` seconds. 
With this model ideally we should see the last dispatch received timestamp not more than ~5 seconds. When timer thread ticks, if it sees the last received timestamp as `>10 sec` then it terminates the websocket connection which leads to a new connection creation from the client side. 
## References: 
https://hpbn.co/websocket/
