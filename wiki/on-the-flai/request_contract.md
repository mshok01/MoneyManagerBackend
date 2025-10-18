### **API On The Flai**

**Path**: /api/v2/group/\<group-id>/on-the-flai (Replace <group-id> with the actual group ID in the path)\
**Method**: POST \
**Protocol**: HTTP \
**Content-Type**: application/json \
**Header**: Authorization Bearer [ jwt-token ] \
**Payload**:
```
{
  "enable": Boolean // optional
  "startTime": String // optional
  "timeZone": String
  "windowSize": String
  "skipDay": Int // default value :1 , possible choices: [1,2,3,4,5,6,7]
}
```
**Payload Description**:
- enable: A boolean value (true in this example) indicating whether the feature should be enabled or not.
- startTime: A string value representing the start time of the feature. You can replace "2022-12-31T18:00:00" with the desired start time in ISO 8601 format.
- timeZone: timeZone to use
- windowSize: time range to send notification. Backend check every 30 minutes
- skipDay: Number of day to skip before repeat sending new OTF (default value :1 , possible choices: [1,2,3,4,5,6,7] ) 

**Payload Example**:
```
{
  "enable": true,
  "startTime": "2022-12-31T18:00:00",
  "timeZone":"UsPacific",
  "windowSize": "18:00,19:00",
  "skipDay":7 // once a week
}
```