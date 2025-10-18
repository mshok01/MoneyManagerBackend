1. While processing ACK:
    - HookDeleteDispatchPendingIdsForDeviceFromRedis: Delete dispatch pending
    - Case #1: Calling the delete action again on data that has already been deleted:
        + On the Go backend : there will be no error, based on doc of firestore
          + // Delete deletes the document. If the document doesn't exist, it does nothing
            // and returns no error.
            func (d *DocumentRef) Delete(ctx context.Context, preconds ...Precondition) (_ *WriteResult, err error) {}
        + On redis: calling **SRem** on non-existing member of set return no error
    - Case #2: The data was not deleted before and you call the delete action now, it will correctly remove the data from the redis and firestore, resulting in the desired outcome of having the correct data removed.
    - Safe to repeat? : Yes
    
2. SendMessageDeliveredDispatch
    - HookSetDispatchPendingIdsForDeviceToRedis
    - Case #1: Duplicated dispatch being delivered, if it is properly handled from the front-end, there should be no harm if it is reapplied.
        + On the Go backend: the record will be overwritten, based on the doc of firestore
          + // Set creates or overwrites the document with the given data. See DocumentRef.Create
            // for the acceptable values of data. Without options, Set overwrites the document
            // completely. Specify one of the Merge options to preserve an existing document's
            // fields. To delete some fields, use a Merge option with firestore.Delete as the
            // field value.
            func (d *DocumentRef) Set(ctx context.Context, data interface{}, opts ...SetOption) (_ *WriteResult, err error)
        + On redis: calling **SAdd** on same value ( dispatchId ) will not change the value of the set, based on redis doc https://redis.io/commands/sadd/
          + Specified members that are already a member of this set are ignored. If key does not exist, a new set is created before adding the specified members.
    - Case #2: Delivered Dispatch was not sent before and we resend it now, resulting in the desired outcome of having the correct data sent
    - Safe to repeat? : Yes 

3. SendMessageReadDispatch
    - HookSetDispatchPendingIdsForDeviceToRedis
    - Safe to repeat? : Yes ( same as #2 )

4. CreateMessageDispatchesForDevice
    - HookSetDispatchPendingIdsForDeviceToRedis
    - Safe to repeat? : Yes ( same as #2 )

5. SendUpdateMessage
    - HookSetDispatchPendingIdsForDeviceToRedis
    - Safe to repeat? : Yes ( same as #2 )

6. sendPushNotification
    - HookSetDispatchPendingIdsForDeviceToRedis
    - Safe to repeat? : Yes ( same as #2 )

7. sendMemberRelatedMessages
   - HookSetDispatchPendingIdsForDeviceToRedis
    - Safe to repeat? : Yes ( same as #2 )

8. CreateInvite
   - HookSetInviteByCodeToRedis
   - Case #1: Invite is already created.
        + On the Go backend: the record will be overwritten, based on the doc of firestore
          + // Set creates or overwrites the document with the given data. See DocumentRef.Create
            // for the acceptable values of data. Without options, Set overwrites the document
            // completely. Specify one of the Merge options to preserve an existing document's
            // fields. To delete some fields, use a Merge option with firestore.Delete as the
            // field value.
            func (d *DocumentRef) Set(ctx context.Context, data interface{}, opts ...SetOption) (_ *WriteResult, err error)
        + On redis: calling **Set** on same value ( dispatchId ) will overwrite the value, based on redis doc https://redis.io/commands/set/
          + Set key to hold the string value. If key already holds a value, it is overwritten, regardless of its type. 
   - Case #2: Invite was not created before and we create it now, resulting in the desired outcome of having the correct data saved
   - Safe to repeat? : Yes 
  
9. UpdateInvitation
   - HookSetInviteByCodeToRedis
   - Safe to repeat? : Yes ( same as #8 )

10. CreatePin
    - HookSetPinIdsOfProfileIdToRedis
    - Case #1: Pin is already created.
        + On the Go backend: the record will be overwritten, based on the doc of firestore
          + // Set creates or overwrites the document with the given data. See DocumentRef.Create
            // for the acceptable values of data. Without options, Set overwrites the document
            // completely. Specify one of the Merge options to preserve an existing document's
            // fields. To delete some fields, use a Merge option with firestore.Delete as the
            // field value.
            func (d *DocumentRef) Set(ctx context.Context, data interface{}, opts ...SetOption) (_ *WriteResult, err error)
        + On redis: calling **SAdd** on same value ( pinId ) will not change the value of the set, based on redis doc https://redis.io/commands/sadd/
          + Specified members that are already a member of this set are ignored. If key does not exist, a new set is created before adding the specified members.
    - Case #2: Pin was not created before and we create it now, resulting in the desired outcome of having the correct data saved
    - Safe to repeat? : Yes 
  
11. UpdatePin
    - HookSetPinIdsOfProfileIdToRedis
    - Safe to repeat? : Yes ( same as #10 )
  
12. DeleteAllPins
    - HookDeletePinIdsOfProfileIdFromRedis
    - Case #1: Calling the delete action again on data that has already been deleted:
      + On the Go backend : based on doc of firestore
        + // Delete deletes the document. If the document doesn't exist, it does nothing
          // and returns no error.
          func (d *DocumentRef) Delete(ctx context.Context, preconds ...Precondition) (_ *WriteResult, err error) {}
      + On redis: calling **SRem** on non-existing member of set return no error
    - Case #2: The data was not deleted before and you call the delete action now, it will correctly remove the data from the redis and firestore, resulting in the desired outcome of having the correct data removed.
    - Safe to repeat? : Yes
  
13. DeletePin
    - HookDeletePinIdsOfProfileIdFromRedis
    - Safe to repeat? : Yes ( same as #12)
  
14. GetOrCreateBotProfile
    - HookSetProfileIdsOfPersonToRedis
    - Case #1: Bot profile is already created.
        + On the Go backend: the record will be overwritten, based on the doc of firestore
          + // Set creates or overwrites the document with the given data. See DocumentRef.Create
            // for the acceptable values of data. Without options, Set overwrites the document
            // completely. Specify one of the Merge options to preserve an existing document's
            // fields. To delete some fields, use a Merge option with firestore.Delete as the
            // field value.
            func (d *DocumentRef) Set(ctx context.Context, data interface{}, opts ...SetOption) (_ *WriteResult, err error)
        + On redis: calling **SAdd** on same value ( botProfileId ) will not change the value of the set, based on redis doc https://redis.io/commands/sadd/
          + Specified members that are already a member of this set are ignored. If key does not exist, a new set is created before adding the specified members.
    - Case #2: Bot profile was not created before and we create it now, resulting in the desired outcome of having the correct data saved
    - Safe to repeat? : Yes 
  
15. mergePerson
    - HookSetProfileIdsOfPersonToRedis
    - Safe to repeat? : Yes ( same as #14 )
  
16. StartMessageQueueProcessor
    - HookSetMessageWithSequenceNumberToRedis
    - Case #1: Message is already created.
        + On the Go backend: the record will be overwritten, based on the doc of firestore
          + // Set creates or overwrites the document with the given data. See DocumentRef.Create
            // for the acceptable values of data. Without options, Set overwrites the document
            // completely. Specify one of the Merge options to preserve an existing document's
            // fields. To delete some fields, use a Merge option with firestore.Delete as the
            // field value.
            func (d *DocumentRef) Set(ctx context.Context, data interface{}, opts ...SetOption) (_ *WriteResult, err error)
        + On redis: calling **Set** on same value ( messageId ) will overwrite the value, based on redis doc https://redis.io/commands/set/
          + Set key to hold the string value. If key already holds a value, it is overwritten, regardless of its type. 
    - Case #2: Message was not created before and we create it now, resulting in the desired outcome of having the correct data saved
    - Safe to repeat? : Yes 
  
17. UpdateMessage
    - HookSetMessageWithSequenceNumberToRedis
    - Safe to repeat? : Yes ( same as #16 )

18. UpdateMessageWithoutNotification
    - HookSetMessageWithSequenceNumberToRedis
    - Safe to repeat? : Yes ( same as #16 )
  
19. UpdateMessageDeliveryStatusWithoutNotification
    - HookSetMessageWithSequenceNumberToRedis
    - Safe to repeat? : Yes ( same as #16 )