# Solution for Dispatching Group and OnTheFlai Changes

## Objective
Whenever there are new changes to a `Group` or an associated `OnTheFlai` object, we need to compose a dispatch with the latest group and on the flai as the payload, and send this dispatch to all members of the group.

## Scenarios and Behaviors

### Scenario 1: Group Update
When a group is updated, such as a change in `Name`, `ProfilePicture`, `Admins`, `Members`, `Status`, `BlurHash`, `GroupType`, etc.

**Behavior:**
[Backend]
- Compose a `DispatchPending` object with the updated `Group` as payload.
- `DispatchType` should be `GroupDetailUpdated` ( `1010` )
- Send this dispatch to all group `Members` via websocket.

```go
func OnGroupUpdate(updatedGroup Group) {
    dispatch := createDispatch(updatedGroup.Id, serializeGroup(updatedGroup))
    broadcastToMembers(group.Members, dispatch)
}
```
[Frontend]
- Decompose `DispatchPending`.
- Update `LocalDb` or `SharePreferences`.
- Update state of `Group` and `OTF`.
- Redraw UI if needed.

### Scenario 2: OnTheFlai Update
When an `OnTheFlai` object related to the group is updated, i.e., any change in its fields like `Enable`, `StartingTime`, `WindowSize`, etc.

**Behavior:**
[Backend]
- Compose a `DispatchPending` object with the updated `OnTheFlai` as payload.
- `DispatchType` should be `GroupDetailUpdated` ( `1010` )
- Send this dispatch to all group `Members` via websocket.

```go
func OnOnTheFlaiUpdate(updatedOnTheFlai OnTheFlai) {
    dispatch := createDispatch(updatedOnTheFlai.GroupId, serializeOnTheFlai(updatedOnTheFlai))
    group := getGroupByID(updatedOnTheFlai.GroupId)
    broadcastToMembers(group.Members, dispatch)
}
```
[Frontend]
- Decompose `DispatchPending`.
- Update `LocalDb` or `SharePreferences`.
- Update state of `Group` and `OTF`.
- Redraw UI if needed.

## Helper Functions

### Create Dispatch
```go
func createDispatch(groupID string, payload string) DispatchPending {
    // ... implement function to create DispatchPending with provided payload
}
```

### Broadcast to Members
```go
func broadcastToMembers(memberIDs []string, dispatch DispatchPending) {
    // ... implement functionality to send the dispatch to all members
}
```