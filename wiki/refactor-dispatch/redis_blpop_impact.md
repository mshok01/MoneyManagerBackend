based on the document here:
- https://redis.io/docs/management/optimization/latency/#:~:text=Single%20threaded%20nature%20of%20Redis,the%20requests%20are%20served%20sequentially.
- https://redis.io/commands/lpop/
- https://redis.io/commands/blpop/
  
I quote some definition as below:
- Redis is using a technique called multiplexing. This means that Redis can serve a single request in every given moment, so all the requests are served sequentially. In our case, if we have multiple Go backend node sever, each of them spawns a different Redis client. They'll be served sequentially.
- LPOP Removes and returns the first elements of the list stored at key.
- BLPOP is a blocking list pop primitive. It is the blocking version of LPOP because it blocks the connection when there are no elements to pop from any of the given lists. If multiple clients are blocked for the same key, the first client to be served is the one that was waiting for more time (the first that blocked for the key). Once a client is unblocked it does not retain any priority, when it blocks again with the next call to BLPOP it will be served accordingly to the number of clients already blocked for the same key, that will all be served before it (from the first to the last that blocked).

Here's a explanation of how we can avoid multiple servers processing the same item using Redis:
1. Redis uses a technique called multiplexing, which ensures that only one Redis client is served at a time. In our case, each Redis client makes a call to the BLPOP function. This function has a built-in mechanism that allows it to block and wait until there is an item available in the queue.
2. Because Redis serves clients sequentially, when a Redis client calls BLPOP, it will wait until there is an item in the queue before returning a result. This means that even if multiple Go backend node servers are trying to consume items from the same queue simultaneously, only one server will be able to retrieve an item at a time.
3. Importantly, this applies regardless of whether the queue is empty or not. If the queue is empty when a BLPOP command is issued, the Redis client will be blocked and wait until an item is added to the queue before returning a result. This prevents multiple servers from consuming the same item because only one server will be able to retrieve the newly added item when it becomes available.
4. By leveraging Redis's multiplexing capability and utilizing the BLPOP command with its blocking and unlocking mechanism, we can ensure that there will be no scenario where two different Go backend node servers consume the same item from the queue, regardless of the queue's empty or non-empty state.


the retry queue include string value of transaction Id , for example: 
[ 
    "transaction_0001",  "transaction_0002", "transaction_0003"
]

Let's say Go backend server crashes before completing the transaction_0001.
Go backend server #001 is back online. It now start sending BLPOP to redis to get pending transaction and blocks all new comming request.

In the case we only have 1 Go backend server, it should apply the pending transaction in order transaction_0001, transaction_0002, transaction_0003

In the case we have multiple Go backend server, i.e Go backend server #002 is online. It will send BLPOP to redis, the scenario will be
Go backend server #001 -> BLPOP -> transaction_0001 -> Go backend server #001 -> processing transaction_0001
                                                    |
Go backend server #002 -> BLPOP -> [ wait for 1st request complete ] -> transaction_0002 -> Go backend server #002 -> processing transaction_0002

and going on 

I see an issue here, although transactions are processed in order, there is no guarantee the entire transaction 1 complete before starting transaction 2