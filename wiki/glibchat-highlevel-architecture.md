# Stack

1. `Go` Backend server
2. echo ( https://github.com/labstack/echo ) Go Web framework. Comparison https://github.com/mingrammer/go-web-framework-stars
3. Hosted on `Compute Engine`
4. `Cloud Firestore` as database
5. `Cloud Messaging` for push notifications

![](images/backend-highlevel-architecture.png)

# Persons & Profiles

- Person represents a real world person
- Person can have one or more profiles which he/she can use for different groups
- One profile can be used across multiple groups

```
Person: `Karthik Divi`
|
|___  Profiles:
            |___ Nani [Family, Cousins gang]
            |
            |___ KD [2010 batch, 2006 batch]
            |
            |___ Karthik D - backend dev [Glib Chat, Glib Backend, Glib Flutter gang]

```

# User Flows

## 1. Installed app & starting from scratch

- Creates a group with `Group Name` & `Profile Name`. This creates a new `Group`, `Profile` in DB.
  `Group._id` & `Profile._id` are globally unique and the `Group Name` & `Profile Name` are free text from user and can be duplicated among users.
- This also creates a unique `Person`

## 2. Installed app & join a group by scanning QR code

- Creates a `Profile Name` and joins existing group. This creates a new `Profile` in DB.
- This also creates a unique `Person`
  > Note: In case an existing user went with this flow instead recovering the account first. Then I think we should get him started and create a new Person for him. But when he actually do the recover steps, then we can merge those two Persons.

## 3. Got invite link via email/ message

- Similar to Flow #2

## 4. Existing user QR scan

- App asks to choose an existing profile to join group. User can choose existing profile or create a new profile and join the group. If user creates new profile this creates a new `Profile` in DB.

## 5. Existing user create a new group

- User can choose existing profile or create a new profile and joins group.

# Recovery Accounts

- User can add email(s) and/or phone number(s) for recovery along with a 6 digit PIN.
- Adding recovery is a must for using Glib Chat in multiple devices with sync in groups, chats
- Helps migrating to a new device
- If user logging into a new device and recovering user account, the following must match
  - User need to login with email/ phone number
  - As an additional security measure one of the following must match
    1. Enter the 6 digit PIN
    2. Click Profiles > Add device in existing device and scan QR code

# Data Models

## Persons

```js
_id: "3wzcg8tec",
name: "Karthik Divi",
profilePicture: "",
firebaseUids: ["<firebase id from phone oauth>", "<firebase id from gmail connect>"], // unique ID from the firebase
email: "karthikdivi@glib.chat",
secondaryEmails: ["karthikdivi@gmail.com"],
phone: "+919985012425",
secondaryPhones: ["+919985099850"],
pin: 123456,
createdAt: Date("2021-06-01"),
updatedAt: Date("2021-06-01"),
plan: "Free" // 50GB/ 200GB/ 1TB/ 2TB/ 5TB
status: "active" // blocked/ deleted
firebaseDeviceIdentifiers: ['iphone.asd22fasaq3qwq', 'android.asdad23ewadasd']
```

## Profiles

```js
_id: "3wzcgpk9b",
personId: "3wzcg8tec",
publicProfileId: "", // like github userId. User can share this profile/ add to their FB/ Twitter etc
name: "KD",
profilePicture: "",
createdAt: Date("2021-06-01"),
updatedAt: Date("2021-06-01"),
status: "active" // deleted
```

## Groups

```js
_id: "3wzcgkpgz",
name: "Glib Flutter gang",
profilePicture: "",
createdBy: "3wzcgpk9b",
createdAt: Date("2021-06-01"),
updatedAt: Date("2021-06-01"),
admins: ["3wzcgpk9b", "3wzcgpk9c"], // profile IDs
profiles: ["3wzcgpk9d", "3wzcgpk9e"] // profile IDs
status: "active" // archived // deleted
```

## Invites

```js
_id: "34zcggpgz",
inviteCode: "asqqjwqjkwqwhjeg" // A secure token, unique for the group
status: "active" // expired
CreatedAt: Date("2021-06-01"), // 24hrs timeout
createdBy: "3wzcgpk9b",
groupId: "3wzcgkpgz",
```

> One invite per one on boarding

## Messages

```js
_id: "3wzchbvf2",
from: "3wzcgpk9b", // Profile _id
to: "3wzcgkpgz", // A group _id or profile _id. Server figureout whom all to send
text: "Hello There!",
media: [{
    mimeType: "image/jpeg",
    url: ""
}],
createdAt: Date("2021-06-01"),
updatedAt: Date("2021-06-01"),
reactions: {
    like: ["3v37j426y", "3wnv8au9n"], //profile _ids
    heart: ["3vwuteb6d"]
}
```

## Apps Data - Reminders/ Notes/ Tasks

```js
_id: "3wzchbvf2",
from: "3wzcgpk9b", // Profile _id
to: "3wzcgkpgz", // A group _id or profile _id. Server figureout whom all to send
type: "reminder", // TODO/ Notes/
properties: {
    // data based on the type. Eventually make the Apps data first class citizens
}
```

# Handling Media

Media gets uploaded to `Firebase Storage` from device and the URL will be passed to other devices via backend and notifications.

# Authentication

- JWT based authentication. Generate token using Person's \_id. Mobile device store the JWT token to localStorate and use it in all API calls as `Authorization: Bearer <token>`

# API Endpoints

## https://api.glib.chat/api/v2/persons

1. Upsert Person
   `POST /`
2. Delete Person
   `DELETE /`

3. Login Person
   `POST /login`

4. Recover Account
   `POST /recover`
   - Input is the two step authentication information. i.e Google oAuth token, PIN
   - This returns profiles, groups information user is part of. That way we can quickly recover account and mobile can make `/recover/group/<group_id>` calls to recover chat history from groups in background.

## https://api.glib.chat/api/v2/profiles

1. Upsert Profile
   `POST /`
2. Delete Profile
   `DELETE /`

## https://api.glib.chat/api/v2/groups

1. Upsert Group
   `POST /`
2. Delete Group
   `DELETE /`
3. Add Member
   `POST /addMember/<profile_id>`
4. Remove Member
   `POST /removeMember/<profile_id>`
5. Make Member admin
   `POST /addAdmin/<profile_id>`
6. Remove Admin
   `POST /removeAdmin/<profile_id>`

## https://api.glib.chat/api/v2/messages

1. Upsert Message
   `POST /`
2. Delete Message
   `DELETE /`
3. React to message  
   `POST /<message_id>/addReaction/<reaction_id>`  
   `POST /<message_id>/removeReaction/<reaction_id>`

## https://api.glib.chat/api/v2/apps

//TODO
