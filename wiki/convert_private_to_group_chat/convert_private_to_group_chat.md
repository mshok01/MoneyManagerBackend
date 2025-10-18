# Converting Private to Concrete Group Record

## Current Issues with Private Chat Structure

The current structure of private chats presents several limitations:

- Lack of access to features common in group chats such as:
  - Adding `FlaiBot` to the chat
  - Enabling `OnTheFlai`
- The frontend has to scan through group members to establish a connection between two profiles and filter messages that have a groupId matching the combination of those two profile IDs.

## Requirements

To overcome the issues faced with the current private chat structure, we require the following:

- **Creation of Concrete Group Records:** For each private chat, a concrete group record must be created within the database.
- **Old Chats Population Support:** There needs to be support for repopulating old private chats.
- **New Chats Support:** Newly created private chats should also be supported under this new structure.

## Proposed Solution

The proposed solution involves changes on both the frontend and backend as follows:

### Frontend Implementation

When a user opens the application for the first time, the following checks should be implemented:

1. Query all chats (groups) present in the local database.
2. Call an API to save those chats (groups) to the server-side database.

### Backend Services

The backend should provide an API with the capabilities to:

- Accept an array of group objects from the frontend.
- Publish a message to a pub/sub system to save any non-existent group to the database.
- Query the database for existing groups and return the data to the frontend application.

### Handling Responses on the Frontend

Upon receiving the response regarding existing groups, the frontend should:

- Mark a flag within the local database to indicate already synced groups.
- In future syncs, exclude the flagged/synced groups from the API payload to prevent unnecessary data transfer.

This approach aims to streamline the transition from private to group chat records and ensure that all chat types can fully utilize the available features.

### Model update

Extend Group model field to support private chat:
- Add new field
  - Field name: GroupType
  - Field type: integer
  - Enums:
    - GROUP_TYPE_GROUP_CHAT      = 0 // default to support old group
    - GROUP_TYPE_ONE_TO_ONE_CHAT = 1