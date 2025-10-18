new dispatch: data sync

{
    "headers" :{
        "id":"qYLORMWXT42AWHU70Vkshg",
        "createdAt":1693983011894, // timestamp in millisecondssinceepoch (in utc)
        "senderId":"xxxxxxxx", // device id
        "receiverId":"xxxxxxx", // backend sender id. received in registration dispatch
        "dispatchType":10, // DATA_SYNC_DETAILS DISPATCH TYPE
    },
    "payload": {
        "latestReceivedMessages": {
            [
                "chatId": "xxxxx", // chat id/groupid. can be private chat or group chat
                "HighestContiguousSequenceNumber": "xxxxx", // latest message sequence number
                "profileId": "xxxxx", // related profile Id to be synced
                "syncDataType": 1 // 1: message , 2: ack (single tick), 3: read (double tick / blue tick)
            ],
            [
                "chatId": "xxxxx", // chat id/groupid. can be private chat or group chat
                "HighestContiguousSequenceNumber": "xxxxx", // latest message sequence number
                "profileId": "xxxxx", // related profile Id to be synced
                "syncDataType": 2 // 1: message , 2: ack (single tick), 3: read (double tick / blue tick)
            ]
        }
    }
}
change key name to HighestContiguousSequenceNumber to match with server
profileId will present related profile for this particular HCSN
syncDataType will present the operation type to sync ( message, ack, read )

==== 
New dispatch scenario

Backend will keep track highest contiguous sequence number (HCSN) for later comparison and processing

Step 1: Backend save HCSN if there is no value yet
backend -> HCSN : 0
A -> HCSN : 10 -> backend HCSN : 10

Step 2: Backend send missing dispatch from device HCSN to current backend HCSN
backend -> HCSN : 10
B -> HCSN : 8 -> backend HCSN : 10 -> send message sequence number 9 + 10 -> B

Step 3: Backend ignore if HCSN is same value as current backend HCSN
backend -> HCSN : 10
C -> HCSN : 10 -> backend HCSN : 10