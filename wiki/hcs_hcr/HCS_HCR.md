Group-Level Highest Sequence Number (**HSN**):
- Meaning :
  - Front end can get group-level **HSN** via this field instead of querying from message
- Data structure:
  - Firestore: 
    - Collection: Group
    - Document ID: Group ID
    - Field Name: HighestSequenceNumber
  - Redis:
    - Type: Key value pairs
    - Redis Key: group_HSN_<group_id>
- Updating Flow:
  1. When user sends a message, the backend server stamps the sequence number.
  2. Publish the message to pub/sub for Updating Group-level **HSN**
  3. Save the group-level **HSN** to Redis (inside a Redis Lua script for stamping sequence number).

Highest Contiguous Received (**HCR**):
- Meaning :
  - Group-Level Highest Contiguos Received:
    - Minimum value of all member's **HCR**
    - Front end can use this to display double tick for all messages which have sequence number less than this value.
  - Member-Level Highest Contiguos Received:
    - **HCR** of a specific member
- Data structure:
  - Group-Level Highest Contiguos Received:
    - Firestore: 
      - Collection: Group
      - Document ID: Group ID
      - Field Name: HighestDoubleTickNumber
    - Redis:
      - Type: sorted set
      - Redis Key: group_MIN_HCR_<group_id>
  - Member-Level Highest Contiguos Received:
    - Firestore: 
      - Collection: Group
      - Document ID: Group ID
      - Sub collection: MemberReadStatuses
      - Sub Collection Document ID: Profile ID
      - Field Name: HCR
- Updating Flow:
  1. When user send an **ACK** message, send along with current device's **HCR**
  2. Publish message to pub/sub for Updating Member-level **HCR**
  3. Save Member-level **HCR** to redis
  4. Get the minimum **HCR** of all group members
  5. If the current minimum **HCR** of all group members is greater than the group-level **HCR** :
     1. Publish the message to pub/sub for Updating Group-level **HCR**
     2. Save the group-level **HCR** to redis
     3. Send back the group-level **HCR** to all other members ( for frontend to update state and display **double tick**)

Highest Contiguos Seen (**HCS**):
- Meaning :
  - Minimum value of all member's **HCS**
  - Front end can use this to display a blue double tick for all messages which have a sequence number less than this value.
- Data structure:
  - Group-Level Highest Contiguos Seen:
    - Firestore: 
      - Collection: Group
      - Document ID: Group ID
      - Field Name: HighestBlueTickNumber
    - Redis:
      - Type: sorted set
      - Redis Key: group_MIN_HCS_<group_id>
  - Member-Level Highest Contiguos Seen:
    - Firestore: 
      - Collection: Group
      - Document ID: Group ID
      - Sub collection: MemberReadStatuses
      - Sub Collection Document ID: Profile ID
      - Field Name: HCS
- Updating Flow:
  1. When user sends a **READ** message, send along with current device's **HCS**
  2. Publish message to pub/sub for Updating Member-level **HCS**
  3. Save Member-level **HCS** to redis
  4. Get minimum **HCS** of all group members
  5. If the current minimum **HCS** of all group members is greater than the group-level **HCS** :
     1. Publish the message to pub/sub for Updating Group-level **HCS**
     2. Save the group-level **HCS** to redis
     3. Send back the group-level **HCS** to all other members ( for frontend to update state and display **blue double tick**)