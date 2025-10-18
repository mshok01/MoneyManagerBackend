# Redis Key-Value Mapping and Operations

## Device Keys and Operations

| Redis key                                 | Value Type | Value          | Operation                                |
| ----------------------------------------- | ---------- | -------------- | ---------------------------------------- |
| `Device + DeviceId`                       | HSET       | Device object  | API Get Device                           |
| \_                                        | \_         | \_             | WebsocketsConnectionHandler              |
| \_                                        | \_         | \_             | UpdateDeviceLocation                     |
| \_                                        | \_         | \_             | UpdateDeviceTimezone                     |
| \_                                        | \_         | \_             | UpdateDeviceNodeId                       |
| \_                                        | \_         | \_             | processInTransitDispatches               |
| \_                                        | \_         | \_             | handle DispatchTypeAcknowledgement       |
| \_                                        | \_         | \_             | HandleMessageDeliveredAckFromApi         |
| `GetRedisHSetKeyDeviceExcerpt + DeviceId` | HSET       | Device excerpt | API GetLocation                          |
| \_                                        | \_         | \_             | GetPersonLatestLocation                  |
| \_                                        | \_         | \_             | SendMessageDeliveredDispatch             |
| \_                                        | \_         | \_             | SendMessageReadDispatch                  |
| \_                                        | \_         | \_             | CreateMessageDispatches                  |
| \_                                        | \_         | \_             | SendLocationPermissionRequestDispatch    |
| \_                                        | \_         | \_             | SendMemberRelatedGroupUpdate             |
| \_                                        | \_         | \_             | SendProfileRemovedMessage                |
| \_                                        | \_         | \_             | SendInvitationRelatedMessage             |
| \_                                        | \_         | \_             | sendPushNotification                     |
| \_                                        | \_         | \_             | sendMemberRelatedMessages                |
| `device_excerpt_of_personId_ + PersonId`  | \_         | \_             | GetTopNLastActiveDeviceOfPersonFromRedis |

## Dispatch Keys and Operations

| Redis key                                 | Value Type | Value              | Operation                |
| ----------------------------------------- | ---------- | ------------------ | ------------------------ |
| `dispatch_pending_ + DispatchPendingId`   | unique set | \_                 | ProcessPendingDispatches |
| `dispatch_pending_for_device_ + DeviceId` | unique set | \_                 | ProcessPendingDispatches |
| `dispatch_delivered + DispatchPendingId`  | HSET       | Delivered Dispatch | \_                       |

## Group Keys and Operations

| Redis key                  | Value Type | Value     | Operation                                 |
| -------------------------- | ---------- | --------- | ----------------------------------------- |
| `Group + GroupId`          | HSET       | Group Obj | GetMinMemberHCR                           |
| \_                         | \_         | \_        | GetMinMemberHCS                           |
| \_                         | \_         | \_        | CheckGroupMembership                      |
| \_                         | \_         | \_        | updateGroupHSN                            |
| \_                         | \_         | \_        | updateGroupHDTSN                          |
| \_                         | \_         | \_        | updateGroupHBDT                           |
| \_                         | \_         | \_        | CreateMessageDispatches                   |
| \_                         | \_         | \_        | GetProfileIdInGroupByName                 |
| \_                         | \_         | \_        | API SendDispatch                          |
| \_                         | \_         | \_        | API GetGroup                              |
| \_                         | \_         | \_        | API RepopulateGroup                       |
| \_                         | \_         | \_        | IsPrivateChatWithFlaiBot                  |
| \_                         | \_         | \_        | SendInvitationRelatedMessage              |
| \_                         | \_         | \_        | sendPushNotification                      |
| \_                         | \_         | \_        | sendMemberRelatedMessages                 |
| `Group + HSN + GroupId`    | key value  | int       | ShouldPopulateSequenceNumberFromFirestore |
| `Group + HCR + GroupId`    | sorted set | int       | handle DispatchTypeAcknowledgement        |
| `Group + HCS + GroupId`    | sorted set | int       | handle DispatchTypeMessageRead            |
| `Group + _HSET_ + GroupId` | sorted set | int       | handle DispatchTypeMessageRead            |

## Invite Keys and Operations

| Redis key              | Value Type | Value      | Operation                     |
| ---------------------- | ---------- | ---------- | ----------------------------- |
| `invites + InviteId`   | HSET       | Invite Obj | Get Invite                    |
| `invites + InviteCode` | HSET       | Invite Obj | API Get Invite by invite code |

## Message Keys and Operations

| Redis key                                                           | Value Type | Value       | Operation                          |
| ------------------------------------------------------------------- | ---------- | ----------- | ---------------------------------- |
| `messages + MessageId`                                              | HSET       | Message Obj | SendDispatch                       |
| \_                                                                  | \_         | \_          | handle DispatchTypeMessageRead     |
| \_                                                                  | \_         | \_          | StartNodeQueueReadReceiptProcessor |
| `messages + _sequence_number_in_group_ + GroupId + Sequence Number` | key value  | string      | GetMessageBySequenceNumber         |
| `sequence_number_of_message_ + MessageId`                           | key value  | int         | IsMessageInRedis                   |
| `MessageId + _delivered_count`                                      | set        | []string    | IsProfileIdInDeliveredRedisSet     |
| \_                                                                  | \_         | \_          | GetDeliveredCount                  |
| `MessageId + _read_count`                                           | set        | []string    | IsProfileIdInReadRedisSet          |
| \_                                                                  | \_         | \_          | GetReadCount                       |

## Person Keys and Operations

| Redis key            | Value Type | Value      | Operation                    |
| -------------------- | ---------- | ---------- | ---------------------------- |
| `persons + PersonId` | HSet       | Person Obj | API GetPerson                |
| \_                   | \_         | \_         | API CreateProfile            |
| \_                   | \_         | \_         | SendInvitationRelatedMessage |
| \_                   | \_         | \_         | sendPushNotification         |
| \_                   | \_         | \_         | CreateProfileAndJoinGroup    |
| \_                   | \_         | \_         | CreateProfileGroup           |

## Profile Keys and Operations

| Redis key                                 | Value Type | Value       | Operation                        |
| ----------------------------------------- | ---------- | ----------- | -------------------------------- |
| `profiles + ProfileId`                    | HSet       | Profile Obj | GetGroupProfiles                 |
| \_                                        | \_         | \_          | GetAllMemberTimezone             |
| \_                                        | \_         | \_          | StartNodeGroupActivityProcessor  |
| \_                                        | \_         | \_          | getIOSDataDispatch               |
| `sequence_number_of_message_ + MessageId` | key value  | int         | lua script stamp sequence number |

## Hook Keys and Operations

| Redis key                          | Value Type | Value       | Operation     |
| ---------------------------------- | ---------- | ----------- | ------------- |
| `hook:params: + hookKey + :hookId` | HSet       | Hook Params | Register Hook |

## Analytics Keys and Operations

| Redis key                           | Value Type | Value           | Operation |
| ----------------------------------- | ---------- | --------------- | --------- |
| `PUB_SUB_ANALYTIC_OF_ YY _ MM _ DD` | HSet       | Analytics Count | Analytics |
