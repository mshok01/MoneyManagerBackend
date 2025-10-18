# glibchat-backend

## Development setup

1.  Install Go

    ```
    brew install go
    ```

2.  Clone the repo to following path

    ```
    ~/go/src/github.com/glibchat/glibchat-backend
    ```

3.  Install dependencies

    ```
    cd ~/go/src/github.com/glibchat/glibchat-backend
    go get
    ```

4.  Add the following to `.zshrc` file. This makes installed Go modules available everywhere.

    ```
    export PATH=$PATH:$(go env GOPATH)/bin
    ```

5.  Get Redis

    ```
    brew install redis
    brew services start redis
    ```

6.  Setup .env
    ```
    cp .env.example .env
    ```

7. Setup GCloud SDK & Run Pub/Sub Emulator

    Setup GCloud SDK by following the instructions in the link below
    https://cloud.google.com/sdk/docs/install

    ```
    gcloud config configurations list
    gcloud config configurations create glib
    gcloud auth login
    gcloud config set project glibchat-staging
    gcloud beta emulators pubsub start --project=glibchat-staging
    gcloud config configurations list
    gcloud config configurations activate glib
    ```

7.  Start server

    ```
    make build; make run;
    ```

    or

    ```
    go run server.go
    ```

7.  Access the server at localhost:8090

## Postman Testing

Download and import the postman collection from here https://github.com/glibchat/glibchat-backend/tree/develop/wiki/glib-backend-apis.postman_collection.json

Using postman we can test the APIs

![](wiki/images/postman-apis-demo.png)

## Build code

```
make build
```

## Build swagger doc

```
swag init -g server.go --output docs
```

## Build Docker image

```
docker build -t glibchat-backend:1.0 .
```

## Run Docker Image

```
docker run -p 8090:8090 -d -it glibchat-backend:1.0
# docker run --env ENV=prod -p 8090:8090 -d -it glibchat-backend:1.0 #run in prod
```

## Kill running containers

```
docker ps; docker kill $(docker ps -q);
```

## Running Firebase emulatores in local

```
firebase emulators:start
```

## Run load test

```
go test -v -run TestLoad
```

## Run test

```
go test -v ./tests/dispatchService_test.go
go test -v ./tests/dispatchService_test.go -run TestIsGroupMember

go test -v ./tests/utils_test.go -run TestQuery
go test -v ./tests/utils_test.go -run TestJsonEncodeUnsafe

go test -v ./tests/firestore_test.go -run TestGetLatestMessageByGroupIdAndThreadId
```

## Backend Architecture

[wiki/highlevel-architecture.md](docs/highlevel-architecture.md)

## Backend API

https://glibchat-backend-vudaqlstaq-uc.a.run.app/

## Config Cloud Build

### Testing related to firestore

- Please install gcloud and make sure you can start firestore emulator in local
- The Idea is init a client which communicate with firestore emulator
- reference: https://www.captaincodeman.com/unit-testing-with-firestore-emulator-and-go
- In case test case panic and you need to restart firetore emulator, run this command
  ` kill $(lsof -ti :8926)`
- Start firestore emulator
  `gcloud beta emulators firestore start --log-http`

### Run test with firestore emulator

#### Device Repo

- go test -timeout 30s -run TestGetDeviceHitFirestore ./tests/repositories/device_test.go
- go test -timeout 30s -run TestDeleteNonExistingRecord ./tests/repositories/device_test.go
- go test -timeout 30s -run TestPersistCreateDevice ./tests/repositories/device_test.go
- go test -timeout 30s -run TestPersistUpdateDevice ./tests/repositories/device_test.go
- go test -timeout 30s -run TestPersistUpdateDeviceMultipleTimes ./tests/repositories/device_test.go
- go test -timeout 30s -run TestPersistUpdateDeviceMultipleFieldsMultipleTimes ./tests/repositories/device_test.go

#### Dispatch Pending Repo

- go test -timeout 30s -run TestPersistCreateDispatchDelivered ./tests/repositories/dispatchDelivered_test.go
- go test -timeout 30s -run TestGetDispatchPendingHitRedis ./tests/repositories/dispatchPending_test.go
- go test -timeout 30s -run TestGetDispatchPendingHitFirestore ./tests/repositories/dispatchPending_test.go
- go test -timeout 30s -run TestPersistCreateDispatchPending ./tests/repositories/dispatchPending_test.go
- go test -timeout 30s -run TestPersistDeleteDispatchPending ./tests/repositories/dispatchPending_test.go

#### Group Repo

- go test -timeout 30s -run TestGetGroupHitRedis ./tests/repositories/group_test.go
- go test -timeout 30s -run TestGetGroupHitFirestore ./tests/repositories/group_test.go
- go test -timeout 30s -run TestPersistCreateGroup ./tests/repositories/group_test.go
- go test -timeout 30s -run TestPersistUpdateGroup ./tests/repositories/group_test.go
- go test -timeout 30s -run TestPersistUpdateGroupMultipleTimes ./tests/repositories/group_test.go
- go test -timeout 30s -run TestPersistUpdateGroupMultipleFieldsMultipleTimes ./tests/repositories/group_test.go
- go test -timeout 30s -run TestCreatePrivateGroup ./tests/createPrivateGroup_test.go

#### Invite Repo

- go test -timeout 30s ./tests/repositories/invite_test.go
- go test -timeout 30s -run TestGetInviteByCodeHitRedis ./tests/repositories/invite_test.go
- go test -timeout 30s -run TestGetInviteByCodeHitFirestore ./tests/repositories/invite_test.go
- go test -timeout 30s -run TestPersistCreateInvite ./tests/repositories/invite_test.go
- go test -timeout 30s -run TestPersistUpdateInvite$ ./tests/repositories/invite_test.go
- go test -v -timeout 30s -run TestPersistUpdateInviteMultipleTimes$ ./tests/repositories/invite_test.go
- go test -timeout 30s -run TestPersistUpdateInviteMultipleFieldsMultipleTimes ./tests/repositories/invite_test.go

#### Message Repo

- go test -timeout 30s -run TestGetMessageHitRedis ./tests/repositories/message_test.go
- go test -timeout 30s -run TestGetMessageHitFirestore ./tests/repositories/message_test.go
- go test -timeout 30s -run TestGetMessageBySequenceNumberHitRedis ./tests/repositories/message_test.go
- go test -timeout 30s -run TestPersistCreateMessage ./tests/repositories/message_test.go
- go test -timeout 30s -run TestPersistUpdateMessage ./tests/repositories/message_test.go
- go test -timeout 30s -run TestPersistUpdateMessageMultipleTimes ./tests/repositories/message_test.go
- go test -timeout 30s -run TestPersistUpdateMessageMultipleFieldsMultipleTimes ./tests/repositories/message_test.go
- go test -timeout 30s -run TestGetPrivateGroupIdByMemberProfileIds_EmptyGroupId ./tests/repositories/message_test.go
- go test -timeout 30s -run TestGetPrivateGroupIdByMemberProfileIds_HadGroupId ./tests/repositories/message_test.go
- go test -timeout 30s -run TestGetPrivateGroupIdByMemberProfileIds_HadGroupId_ReversedOrder ./tests/repositories/message_test.go
- go test -timeout 30s -run TestGetMessageByThreadIdAndSenderId ./tests/messagesService_test.go
- go test -timeout 30s -run TestShouldFlaiBotResponse ./tests/messagesService_test.go

#### Person Repo

- go test -timeout 30s -run TestGetPersonHitRedis ./tests/repositories/person_test.go
- go test -timeout 30s -run TestGetPersonHitFirestore ./tests/repositories/person_test.go
- go test -timeout 30s -run TestPersistCreatePerson ./tests/repositories/person_test.go
- go test -timeout 30s -run TestPersistUpdatePerson ./tests/repositories/person_test.go
- go test -timeout 30s -run TestPersistDeletePerson ./tests/repositories/person_test.go
- go test -timeout 30s -run TestPersistUpdatePersonMultipleTimes ./tests/repositories/person_test.go
- go test -timeout 30s -run TestPersistUpdatePersonMultipleFieldsMultipleTimes ./tests/repositories/person_test.go

#### Pin Repo

- go test -timeout 30s -run TestGetPinHitRedis ./tests/repositories/pin_test.go
- go test -timeout 30s -run TestGetPinHitFirestore ./tests/repositories/pin_test.go
- go test -timeout 30s -run TestGetPinsByProfileIdHitFirestore ./tests/repositories/pin_test.go
- go test -timeout 30s -run TestDeleteAllPinsHitFirestore ./tests/repositories/pin_test.go
- go test -timeout 30s -run TestPersistCreatePin ./tests/repositories/pin_test.go
- go test -timeout 30s -run TestPersistUpdatePin ./tests/repositories/pin_test.go
- go test -timeout 30s -run TestPersistDeletePin ./tests/repositories/pin_test.go
- go test -timeout 30s -run TestPersistUpdatePinMultipleTimes ./tests/repositories/pin_test.go
- go test -timeout 30s -run TestPersistUpdatePinMultipleFieldsMultipleTimes ./tests/repositories/pin_test.go

#### Profile Repo

- go test -timeout 30s -run TestGetProfileHitRedis ./tests/repositories/profile_test.go
- go test -timeout 30s -run TestGetProfileHitFirestore ./tests/repositories/profile_test.go
- go test -timeout 30s -run TestPersistCreateProfile ./tests/repositories/profile_test.go
- go test -timeout 30s -run TestPersistUpdateProfile ./tests/repositories/profile_test.go
- go test -timeout 30s -run TestPersistUpdateProfileMultipleTimes ./tests/repositories/profile_test.go
- go test -timeout 30s -run TestPersistUpdateProfileMultipleFieldsMultipleTimes ./tests/repositories/profile_test.go

#### Invite Service

- go test -timeout 30s -run TestAcceptInvite ./tests/repositories/inviteService_test.go

#### Redis

- go test -timeout 30s -run TestSetOnTheFlaiToAttendeeRedis_HitFirestore -v ./tests/redis_test.go
- GO_TEST_EXCLUDE=^TestSetOnTheFlaiToAttendeeRedis_HitRedis$ go test -timeout 30s -run TestSetOnTheFlaiToAttendeeRedis_HitRedis -v ./tests/redis_test.go
- GO_TEST_EXCLUDE=^TestShouldRepopulateAttendeeList_HitRedis$ go test -timeout 30s -run TestShouldRepopulateAttendeeList_HitRedis -v ./tests/redis_test.go

### Run test without firestore emulator

- GO_TEST_EXCLUDE=^TestParseDateTime$ go test -timeout 30s -v ./tests/utils_test.go -run TestParseDateTime
- GO_TEST_EXCLUDE=^TestAddMinutesToTime$ go test -timeout 30s -v ./tests/utils_test.go -run TestAddMinutesToTime
- GO_TEST_EXCLUDE=^TestCalculateMinutesOffset$ go test -timeout 30s -v ./tests/utils_test.go -run TestCalculateMinutesOffset
- GO_TEST_EXCLUDE=^TestUpdateDeviceLastActiveOfPersonToRedis$ go test -timeout 30s -v ./tests/utils_test.go -run TestUpdateDeviceLastActiveOfPersonToRedis
- GO_TEST_EXCLUDE=^TestGetDeviceExcerptKeyIndex$ go test -timeout 30s -v ./tests/utils_test.go -run TestGetDeviceExcerptKeyIndex
- GO_TEST_EXCLUDE=^TestContainAnyEmptyString$ go test -timeout 30s -v ./tests/utils_test.go -run TestContainAnyEmptyString
- GO_TEST_EXCLUDE=^TestUpdateDeviceFieldToRedis$ go test -timeout 30s -v ./tests/utils_test.go -run TestUpdateDeviceFieldToRedis
- GO_TEST_EXCLUDE=^TestAddItemToSet$ go test -timeout 30s -v ./tests/utils_test.go -run TestAddItemToSet
- GO_TEST_EXCLUDE=^TestCountSetSize$ go test -timeout 30s -v ./tests/utils_test.go -run TestCountSetSize
- GO_TEST_EXCLUDE=^TestZAdd$ go test -timeout 30s -v ./tests/utils_test.go -run TestZAdd
- GO_TEST_EXCLUDE=^TestUpdateDeviceExcerptToRedis$ go test -timeout 30s -v ./tests/utils_test.go -run TestUpdateDeviceExcerptToRedis
- GO_TEST_EXCLUDE=^TestUpdateDeviceExcerptToRedis_EmptyParams$ go test -timeout 30s -v ./tests/utils_test.go -run TestUpdateDeviceExcerptToRedis_EmptyParams
- GO_TEST_EXCLUDE=^TestSetDeviceExcerpt$ go test -timeout 30s -v ./tests/utils_test.go -run TestSetDeviceExcerpt
- GO_TEST_EXCLUDE=^TestSetDeviceExcerptEmptyDeviceId$ go test -timeout 30s -v ./tests/utils_test.go -run TestSetDeviceExcerptEmptyDeviceId
- GO_TEST_EXCLUDE=^TestParseInterfaceToString$ go test -timeout 30s -v ./tests/utils_test.go -run TestParseInterfaceToString
- GO_TEST_EXCLUDE=^TestGetFcmError$ go test -timeout 30s -v ./tests/utils_test.go -run TestGetFcmError
- GO_TEST_EXCLUDE=^TestGetMemberProfileIdsFromPrivateGroupId$ go test -timeout 30s -v ./tests/utils_test.go -run TestGetMemberProfileIdsFromPrivateGroupId
- GO_TEST_EXCLUDE=^TestRemoveSpecialChars$ go test -timeout 30s -v ./tests/utils_test.go -run TestRemoveSpecialChars
- GO_TEST_EXCLUDE=^TestRemoveStringsFromSlice$ go test -timeout 30s -v ./tests/util_simple_test.go -run TestRemoveStringsFromSlice
- GO_TEST_EXCLUDE=^TestHashSortedKeyValue$ go test -timeout 30s -v ./tests/util_simple_test.go -run TestHashSortedKeyValue
- GO_TEST_EXCLUDE=^TestGetDispatchPendingFromRedis$ go test -timeout 30s -v ./tests/util_simple_test.go -run TestGetDispatchPendingFromRedis
- GO_TEST_EXCLUDE=^TestParseDispatch$ go test -timeout 30s -v ./tests/util_simple_test.go -run TestParseDispatch
- GO_TEST_EXCLUDE=^TestFilterFlaggedMessage$ go test -timeout 30s -v ./tests/util_simple_test.go -run TestFilterFlaggedMessage
- GO_TEST_EXCLUDE=^TestFilterGroupActivityMessage$ go test -timeout 30s -v ./tests/util_simple_test.go -run TestFilterGroupActivityMessage
- GO_TEST_EXCLUDE=^TestNotiPayloadTask$ go test -timeout 30s -v ./tests/utils_test.go -run TestNotiPayloadTask
- GO_TEST_EXCLUDE=^TestWeekdayFromTimestampInTimezone$ go test -timeout 30s -v ./tests/utils_test.go -run TestWeekdayFromTimestampInTimezone
- GO_TEST_EXCLUDE=^TestRandomBetween$ go test -timeout 30s -v ./tests/utils_test.go -run TestRandomBetween
- GO_TEST_EXCLUDE=^TestRandomBetweenSupportEndLessThanStart$ go test -timeout 30s -v ./tests/utils_test.go -run TestRandomBetweenSupportEndLessThanStart
- GO_TEST_EXCLUDE=^TestGetTimeAtHourMinuteForTimezone$ go test -timeout 30s -v ./tests/utils_test.go -run TestGetTimeAtHourMinuteForTimezone
- GO_TEST_EXCLUDE=^TestParseDateTime$ go test -timeout 30s -v ./tests/flaibot_test.go -run TestFilterBotJsonResponse
- GO_TEST_EXCLUDE=^TestParseDateTime$ go test -timeout 30s -v ./tests/flaibot_test.go -run TestFilterOutButKeepLastBotResponse
- GO_TEST_EXCLUDE=^TestParseDateTime$ go test -timeout 30s -v ./tests/flaibot_test.go -run TestParseDateTime
- GO_TEST_EXCLUDE=^TestAIGenerateResponse$ go test -timeout 30s -v ./tests/AIService_test.go -run TestAIGenerateResponse
- GO_TEST_EXCLUDE=^TestAIGenerateResponse_BadRequestResponse$ go test -timeout 30s -v ./tests/AIService_test.go -run TestAIGenerateResponse_BadRequestResponse
- GO_TEST_EXCLUDE=^TestAIGenerateResponse_SearchResult$ go test -timeout 30s -v ./tests/AIService_test.go -run TestAIGenerateResponse_SearchResult
- GO_TEST_EXCLUDE=^TestGenerateUnavailableActionMessage$ go test -timeout 30s -v ./tests/flaibot_service_test.go -run TestGenerateUnavailableActionMessage
- GO_TEST_EXCLUDE=^TestIsActionAvailable$ go test -timeout 30s -v ./tests/flaibot_service_test.go -run TestIsActionAvailable
- GO_TEST_EXCLUDE=^TestEqualFold$ go test -timeout 30s -v ./tests/utils_test.go -run TestEqualFold
- GO_TEST_EXCLUDE=^TestNoti$ go test -timeout 30s -v ./tests/utils_test.go -run TestNoti
- GO_TEST_EXCLUDE=^TestIsStringEqualCaseInsensitive$ go test -timeout 30s -v ./tests/flaibot_service_test.go -run TestIsStringEqualCaseInsensitive
- GO_TEST_EXCLUDE=^TestFilterBotErrorResponse$ go test -timeout 30s -v ./tests/flaibot_service_test.go -run TestFilterBotErrorResponse
- GO_TEST_EXCLUDE=^TestRemoveTagFromMessageTags$ go test -timeout 30s -v ./tests/flaibot_test.go -run TestRemoveTagFromMessageTags
- GO_TEST_EXCLUDE=^TestAddTagToMessageTags$ go test -timeout 30s -v ./tests/flaibot_test.go -run TestAddTagToMessageTags
- GO_TEST_EXCLUDE=^TestIsMessageTagsInclude$ go test -timeout 30s -v ./tests/flaibot_test.go -run TestIsMessageTagsInclude
- GO_TEST_EXCLUDE=^TestFCMErr$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestFCMErr
- GO_TEST_EXCLUDE=^TestProcessMesageStatus$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestProcessMesageStatus
- GO_TEST_EXCLUDE=^TestProcessMesageStatus_NonExisted$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestProcessMesageStatus_NonExisted
- GO_TEST_EXCLUDE=^TestConcurrentMapReadWriteLastHeartBeat$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestConcurrentMapReadWriteLastHeartBeat
- GO_TEST_EXCLUDE=^TestConcurrentMapReadWriteWs$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestConcurrentMapReadWriteWs
- GO_TEST_EXCLUDE=^TestShouldCauseFatalErrorAccessingMapDirectly$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestShouldCauseFatalErrorAccessingMapDirectly
- GO_TEST_EXCLUDE=^TestCreateMessageDispatches_FailedToGetProfile$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestCreateMessageDispatches_FailedToGetProfile
- GO_TEST_EXCLUDE=^TestAppendLocationPermissionGranted$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestAppendLocationPermissionGranted
- GO_TEST_EXCLUDE=^TestAppendLocationPermissionDenied_WithoutInitialLocationPingRequest$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestAppendLocationPermissionDenied_WithoutInitialLocationPingRequest
- GO_TEST_EXCLUDE=^TestAppendLocationPermissionDenied_ExistInitialLocationPingRequest$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestAppendLocationPermissionDenied_ExistInitialLocationPingRequest
- GO_TEST_EXCLUDE=^TestParsingDispatchWithLocationPingRequest$ go test -timeout 30s -v ./tests/dispatchService_test.go -run TestParsingDispatchWithLocationPingRequest
- GO_TEST_EXCLUDE=^TestPullMsgs$ go test -timeout 30s -v ./tests/pubSubService_test.go -run TestPullMsgs
- GO_TEST_EXCLUDE=^TestPublishInMultipleGoRoutine$ go test -timeout 30s -v ./tests/pubSubService_test.go -run TestPublishInMultipleGoRoutine
- GO_TEST_EXCLUDE=^TestRemoveNestedParentMessage$ go test -timeout 30s -v ./tests/notificationService_test.go -run TestRemoveNestedParentMessage
- GO_TEST_EXCLUDE=^TestParseMessageFromPubsub$ go test -timeout 30s -v ./tests/pubSubService_test.go -run TestParseMessageFromPubsub
- GO_TEST_EXCLUDE=^TestParseWrongMessageDataFromPubsub$ go test -timeout 30s -v ./tests/pubSubService_test.go -run TestParseWrongMessageDataFromPubsub
- GO_TEST_EXCLUDE=^TestRemoveNestedParentMessageMultipleBackSlashes$ go test -timeout 30s -v ./tests/notificationService_test.go -run TestRemoveNestedParentMessageMultipleBackSlashes
- GO_TEST_EXCLUDE=^TestSaveDocument$ go test -timeout 30s -v ./tests/redis_test.go -run TestSaveDocument
- GO_TEST_EXCLUDE=^TestDeleteDocument$ go test -timeout 30s -v ./tests/redis_test.go -run TestDeleteDocument
- GO_TEST_EXCLUDE=^TestGetMinHCRFromRedis$ go test -timeout 30s -v ./tests/redis_test.go -run TestGetMinHCRFromRedis
- GO_TEST_EXCLUDE=^TestStampUpsertTransactionSequenceNumber$ go test -timeout 30s -v ./tests/redis_transaction_test.go -run TestStampUpsertTransactionSequenceNumber
- GO_TEST_EXCLUDE=^TestGetDeviceHitRedis$ go test -timeout 30s -v ./tests/repositories/device_test.go -run TestGetDeviceHitRedis
- GO_TEST_EXCLUDE=^TestGetDeviceHitFirestore$ go test -timeout 30s -v ./tests/repositories/device_test.go -run TestGetDeviceHitFirestore
- GO_TEST_EXCLUDE=^TestCheckShouldPublish$ go test -timeout 30s -v ./tests/glibdb_otf_test.go -run TestCheckShouldPublish
- GO_TEST_EXCLUDE=^TestGetPathFromUrl$ go test -timeout 30s -v ./tests/media_test.go -run TestGetPathFromUrl

### Run test using firestore emulator

- go test -timeout 30s -v ./tests -run ^TestCanDeleteDeviceByPersonId$

### Firebase Database Indexes

- GO_TEST_EXCLUDE=^TestOnTheFlai$ go test -timeout 30s -v ./tests/glibredis_ontheflai_test.go -run TestOnTheFlai
- GO_TEST_EXCLUDE=^TestComposeOnTheFlaiDispatch$ go test -timeout 30s -v ./tests/glibredis_ontheflai_test.go -run TestComposeOnTheFlaiDispatch
- GO_TEST_EXCLUDE=^TestConvertTimeToUTC$ go test -timeout 30s -v ./tests/glibredis_ontheflai_test.go -run TestConvertTimeToUTC
- GO_TEST_EXCLUDE=^TestIntegrationGetOnTheFlai$ go test -timeout 30s -v ./tests/integration_test_onTheFlai_test.go -run TestIntegrationGetOnTheFlai

- GO_TEST_EXCLUDE=^TestOnTheFlai$ go test -timeout 30s -v ./tests/glibredis_ontheflai_test.go -run TestOnTheFlai
- GO_TEST_EXCLUDE=^TestComposeOnTheFlaiDispatch$ go test -timeout 30s -v ./tests/glibredis_ontheflai_test.go -run TestComposeOnTheFlaiDispatch
- GO_TEST_EXCLUDE=^TestConvertTimeToUTC$ go test -timeout 30s -v ./tests/glibredis_ontheflai_test.go -run TestConvertTimeToUTC
- GO_TEST_EXCLUDE=^TestIntegrationGetOnTheFlai$ go test -timeout 30s -v ./tests/integration_test_onTheFlai_test.go -run TestIntegrationGetOnTheFlai
- GO_TEST_EXCLUDE=^TestUpdateNestedField$ go test -timeout 30s -v ./tests/glibdb_updateNestedField_test.go -run TestUpdateNestedField
- GO_TEST_EXCLUDE=^TestGeneratePublicUrl$ go test -timeout 30s -v ./tests/utils_GeneratePublicUrl_test.go -run TestGeneratePublicUrl

### Run test using firestore emulator

- start CloudStream bridge

- go test -timeout 30s -v ./tests -run ^TestCanDeleteDeviceByPersonId$
- go test -timeout 30s -v ./tests/glibredis_ontheflai_test.go -run ^TestGetOnTheFlai\*
- go test -timeout 30s -v ./tests/glibredis_ontheflai_test.go -run ^TestGetOnTheFlai\*
- go test -timeout 30s -v ./tests/glibdb_ontheflai_test.go -run TestCreateOnTheFlai
- go test -timeout 30s -v ./tests -run ^TestScanOnTheFlai$
- go test -timeout 30s -v ./tests -run ^TestSuiteCreatePrivateGroup$
- go test -timeout 30s -v ./tests/flaibot_mute_unmute_thread_test.go -run TestFlaiBotMuteThreadSuite
- go test -timeout 30s -v ./tests/flaibot_mute_unmute_thread_test.go -run TestFlaiBotUnMuteThread
- go test -timeout 30s -v ./tests -run TestCreateAndJoinPrivateGroup
- go test -timeout 30s -v ./tests -run TestGetLastNActiveDevices
- go test -timeout 30s -v ./tests -run TestCreateDocument
- go test -timeout 30s -v ./tests -run TestAcceptInvite
- go test -timeout 30s -v ./tests -run TestAcceptInviteGroupChat
- go test -timeout 30s -v ./tests -run TestGetGroupDetail/EmptyOTF
-

### Firebase Database Indexes

| `               | Collection ID                                                                             | Fields indexed | Query scope |
| --------------- | ----------------------------------------------------------------------------------------- | -------------- | ----------- |
| \_prod_messages | GroupId Ascending, SequenceNumber Ascending, \_\_name\_\_ Ascending                       | Collection     |
| \_prod_messages | GroupId Ascending, SenderId Ascending, SequenceNumber Descending, \_\_name\_\_ Descending | Collection     |
| \_prod_messages | GroupId Ascending, SequenceNumber Descending, \_\_name\_\_ Descending                     | Collection     |
| \_prod_messages | GroupId Ascending, ThreadId Ascending, SequenceNumber Descending, \_\_name\_\_ Descending | Collection     | `           |

### Testing with Google pub sub

https://cloud.google.com/pubsub/docs/emulator

```
# gcloud components install pubsub-emulator
# gcloud components update
# gcloud beta emulators pubsub start --project=PUBSUB_PROJECT_ID ( replace PUBSUB_PROJECT_ID with according value in .env )
```

- start pub sub emulator in a terminal #1 :

```
# gcloud beta emulators pubsub start --project=my-project-id
```

```
# gcloud beta emulators pubsub start --project=glibchat-staging
```

### Note.

if you get this error:
rpc error: code = PermissionDenied desc = User not authorized to perform this action
mean: Service account missing role pub/sub admin. try to add the role to service account and try again

if entity is message:

- senderId = sender profile Id
- receiverId = receiver profile Id

if entity is dispatch:

- senderId / receiverId can be deviceId or Node name

### Run test Repositories

- Prerequisites:
  - Start local firestore emulator
  - Start local pub sub emulator
  - Start flai-redis-to-pub-sub

### Important Note

- RegisterHooks, param key name must be in alphabet order, because when invoking hook, using HVals , which is get all value by key name ordering
- I.e:
  - #1: Correct Order
    - repositories.UOW.RegisterHooks(
      "SetInviteByCodeToRedis",
      hookId,
      hooks.HookSetInviteByCodeToRedis,
      "inviteCode",
      invite.InviteCode,
      "inviteData",
      utils.JsonEncodeUnsafe(invite),
      )
    - inviteCode < inviteData
    - HVal result :[ inviteCode , invite ]
  - #2: Incorrect Order - repositories.UOW.RegisterHooks(
    "SetInviteByCodeToRedis",
    hookId,
    hooks.HookSetInviteByCodeToRedis,
    "inviteCode",
    invite.InviteCode,
    "invite",
    utils.JsonEncodeUnsafe(invite),
    ) - inviteCode > invite - HVal result :[ invite , inviteCode ]
    .

### API Gateway

gcloud api-gateway api-configs list

gcloud api-gateway api-configs create CONFIG_ID \
 --api=API_ID --openapi-spec=API_DEFINITION \
 --project=PROJECT_ID --backend-auth-service-account=SERVICE_ACCOUNT_EMAIL

gcloud api-gateway api-configs create messaging-service-api \
 --api=messaging-service --openapi-spec=openapi2-run.yml \
 --project=glibchat-staging --backend-auth-service-account=594766067761-compute@developer.gserviceaccount.com

https://console.cloud.google.com/api-gateway/gateway/messaging-service-api-details/location/us-central1?project=glibchat-staging