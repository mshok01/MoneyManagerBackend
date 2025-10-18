- OnTheFlai Model:

| FieldName           | FieldValue| Description  |
|---------------------|-----------|--------------|
| GroupId             | String    | Group Id enable OTF |
| StartingTime           | Int    | The time to trigger On The Flai in millisecondssinceepoch |
| TimeZone           | String    | The timezone to use |
| WindowSize           | String    | The 30 minutes window size |
| LatestTimeRetrieve  | Number    | Timestamp of Last trigger |
| SkipDay             | Number    | Number of day to skip before repeat sending new OTF (default value :1 , possible choices: [1,2,3,4,5,6,7] )  |

1. When a user enable OnTheFlai on some group, Go backend will create a record in OnTheFlaiSchedules table ( groupId, startTime, latestTimeRetrieve)
2. Google Scheduler run every 30 minutes, trigger a cloud function
3. Cloud function query OnTheFlaiSchedules, which have startTime <= current timestamp, and latestTimeRetrieve.day < today, publish a message to pub/sub. After publish success, update OnTheFlaiSchedules latestTimeRetrieve
4. Go backend pub/sub subscriber pull a message from pub/sub ( groupId ) and send notification to all group members. Finally send ack to remove message from pub/sub

The Root message should be new MessageType = ON_THE_FLY

windowSize