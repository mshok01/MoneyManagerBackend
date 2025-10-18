in glibredis , func ReadUsingHGET

when converting back the value to int64 in this line

intValue, convErr := strconv.ParseInt(fieldValue, 10, 64)

value stored in redis : 3241340934079612437 
value after converted: 3241340934079612400 

The issue you're experiencing is due to the precision of the int64 type in Go. The int64 type can accurately represent integers up to 19 digits long, but the number you're trying to store, 3241340934079612437, is 19 digits long. This is very close to the limit of the int64 type, and it's possible that some precision is being lost when the number is stored and retrieved.

===
### Confirmation of the Issue

I've identified a problem that occurs when a device remains in the background without sending an seen ack beyond the eviction time threshold set for the message's read set within Redis. If the device returns online after this period, the status of the message delivery will not be updated accordingly. This issue also affects the delivered status, which is typically indicated by a double tick.

### Root Cause Analysis

The underlying cause stems from the fact that after the Redis read set reaches its eviction time, it gets deleted. Consequently, if any device sends a seen acknowledgment thereafter, the Redis set only includes that single device's value. This results in an incorrect update of the read status for the message.

### My Solution

To address this issue, I implemented a check to determine whether the created_at timestamp of a message has surpassed the eviction time limit. If it has indeed passed, we should then repopulate the Redis read/deliver sets with the relevant information extracted from Firestore.

