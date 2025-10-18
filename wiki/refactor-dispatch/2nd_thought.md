

According to https://medium.com/google-cloud/google-cloud-pub-sub-ordered-delivery-1e4181f60bc8, enable "Message ordering" on the subscription and set the OrderingKey pubsub metadata tag when publishing messages will route messages to the same subscriber in sequence for the same OrderingKey.

Affinity: If there are messages with an ordering key outstanding to a
streaming pull subscriber, then additional messages that are delivered 
are sent to that same subscriber. If no messages are currently outstanding
for an ordering key, the service delivers messages to the last subscriber 
to receive messages for that key on a best-effort basis.

If for each Go backend node, create a unique subscriber 