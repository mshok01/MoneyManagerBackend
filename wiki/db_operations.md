|   Service   |         Method         | DB Operation |       Table        |
|-------------|------------------------|--------------|--------------------|
| auth        | SetPersonId            | save            | person             |
| botPendingReply | CreateBotPendingReply | save            | CreateBotPendingReply |
| devices     | CreateDevice           | save            | devices            |
| dispatch    | handleDispatchFromClients | save         | dispatch_delivered |
| dispatch    | handleDispatchFromClients | save         | read_receipts      |
| dispatch    | SendMessageDeliveredDispatch | save   | dispatch_pending   |
| dispatch    | SendMessageReadDispatch | save        | dispatch_pending   |
| dispatch    | CreateMessageDispatchesForDevice | save | dispatch_pending   |
| flaibot     | GetOrCreateBotPerson   | save            | persons            |
| flaibot     | GetOrCreateBotProfile  | save            | profiles           |
| flaibot     | GetOrCreateBotDevice   | save            | devices            |
| flaibot     | SendBotAck             | save            | dispatch_pending   |
| groups      | CreateGroup            | save            | groups             |
| groups      | CreateInvite           | save            | invites            |
| messages    | StartMessageQueueProcessor | save     | messages           |
| messages    | sendPushNotification   | save            | dispatch_pending   |
| messages    | sendMemberRelatedMessages | save        | dispatch_pending   |
| persons     | CreatePerson           | save            | persons            |
| persons     | AddRecoveryAccount     | save            | persons            |
| persons     | mergePerson            | save            | profiles           |
| profiles    | CreateProfile          | save            | profiles           |
| botPendingReply             | UpdateStatusBotPendingReply       | update with transaction          | bot_pending_reply   |
| botPendingReply             | UpdateReplyBotPendingReply        | update with transaction          | bot_pending_reply   |
| devices                     | EmptyDeviceNodeId                 | update with transaction          | devices             |
| devices                     | UpdateDevice                      | update with transaction          | devices             |
| devices                     | UpdateDeviceLocation              | update with transaction          | devices             |
| devices                     | UpdateDeviceTimezone              | update with transaction          | devices             |
| devices                     | UpdateDeviceLastActive            | update with transaction          | devices             |
| messages                    | UpdateMessage                     | update with transaction          | messages            |
| messages                    | UpdateMessageDeliveryStatusWithoutNotification | update with transaction | messages     |
| groups                      | AddGroupMember                    | update with transaction          | groups              |
| groups                      | UpdateGroup                       | update with transaction          | groups              |
| groups                      | AddGroupMember                    | update with transaction          | groups              |
| groups                      | AddGroupAdmin                     | update with transaction          | groups              |
| groups                      | RemoveGroupAdmin                  | update with transaction          | groups              |
| invites                     | UpdateInvitation                  | update with transaction          | invites             |
| dispatch                    | handleDispatchFromClients         | update with transaction          | read_receipts       |
| dispatch                    | HandleMessageDeliveredAckFromApi  | update with transaction          | read_receipts       |
| persons                     | UpdatePerson                      | update with transaction          | persons             |
| pins                        | UpdatePin                         | update with transaction          | pins                |
| profiles                    | UpdateProfile                     | update with transaction          | profiles            |
