1. PersistCreateDevice
   - Safe to repeat?: Yes (this action saves a device to both Redis and Firestore, and if the device record already exists, saving it again in both Redis and Firestore will essentially override the existing record.)
  
2. PersistSaveDevice
   - Safe to repeat?: Yes ( same as #1 )
  
3. PersistUpdateDevice
   - Safe to repeat?: Yes ( same as #1 )
  
4. PersistDeleteDevice
   - Safe to repeat?: Yes ( this action delete a device from both Redis and Firestore. If the device record has already been deleted, there is no harm in attempting to delete it again. If the record still exists, the retry will successfully delete it. )
  
5. PersistCreateDispatchDelivered
   - Safe to repeat?: Yes ( this action saves a dispatch delivered to both Redis and Firestore, and if the dispatch delivered record already exists, saving it again in both Redis and Firestore will essentially override the existing record.)
  
6. PersistCreateDispatchPending
   - Safe to repeat?: Yes ( this action saves a dispatch pending to both Redis and Firestore, and if the dispatch pending record already exists, saving it again in both Redis and Firestore will essentially override the existing record.)
  
7. PersistDeleteDispatchPending
   - Safe to repeat?: Yes ( this action delete a dispatch pending from both Redis and Firestore. If the dispatch pending record has already been deleted, there is no harm in attempting to delete it again. If the record still exists, the retry will successfully delete it. )

PersistCreateGroup
PersistUpdateGroup
PersistDeleteGroup
PersistSaveInvite
PersistUpdateInvite
PersistCreateMessage
PersistSaveMessage
PersistUpdateMessage
PersistDeleteMessage
PersistCreatePerson
PersistSavePerson
PersistUpdatePerson
PersistDeletePerson
PersistCreatePin
PersistSavePin
PersistUpdatePin
PersistDeletePin
PersistCreateProfile
PersistSaveProfile
PersistUpdateProfile

UOW_UPDATE_GROUP_HIGHEST_DOUBLE_TICK
UOW_UPDATE_GROUP_HIGHEST_BLUE_DOUBLE_TICK
