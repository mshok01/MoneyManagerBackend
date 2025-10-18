package services

// / constants for invitation actions
const (
	InvitationActionNoAction = 0
	InvitationActionAccepted = 1
	InvitationActionRejected = 2
	InvitationActionScanned  = 3
)

const GROUP_NAME_MAX_LENGTH = 50
const GROUP_DESCRIPTION_MAX_LENGTH = 200

func AccountsPing() string {
	return "pong! from accounts service"
}

// func CreateGroup(row *models.Group) error {
// 	row.Id = utils.GenerateId()
// 	row.Status = conf.STATUS_ACTIVE

// 	// check lenght of group description
// 	row.Description = GetTruncatedString(row.Description, GROUP_DESCRIPTION_MAX_LENGTH)
// 	userClonedVoice := false
// 	if row.CreatedBy != "" {
// 		userClonedVoice = IsUserHaveVoiceClone(row.CreatedBy)
// 	}

// 	if userClonedVoice {
// 		// set this as voice option
// 		voiceOption := models.VoiceOptionData{}
// 		voiceOption.Age = 0
// 		voiceOption.Gender = 0
// 		voiceOption.SelfVoice = 1
// 		voiceOptions := make(map[string]models.VoiceOptionData)
// 		voiceOptions[row.CreatedBy] = voiceOption
// 		row.VoiceOptions = voiceOptions
// 	}

// 	langCode := GetLangCodeOfProfile(row.CreatedBy)
// 	if langCode != "" {
// 		log.Debugf("Primary language code for profileId %s: %s", row.CreatedBy, langCode)
// 		langs := make(map[string]models.ProfileLanguageData)
// 		langs[row.CreatedBy] = models.ProfileLanguageData{
// 			Primary:              langCode,
// 			IsTranslationEnabled: true,
// 			Allowed:              []string{langCode},
// 		}
// 		row.Languages = langs
// 	}

// 	err := repositories.PersistCreateGroup(row.Id, row)
// 	if err != nil {
// 		log.Errorf("error creating group: %s", err)
// 		return err
// 	}

// 	forProfileIds := []string{}
// 	forProfileIds = append(forProfileIds, row.CreatedBy)
// 	go CreateAndSendEnableTranslationMessage(row, forProfileIds, row.CreatedBy)

// 	// Mark the GroupChat or DM action for group creator
// 	go func(profileId string) {
// 		profileObject, err := stores.GetProfileById(profileId, false)
// 		if err != nil || profileObject == nil {
// 			log.Errorf("Error fetching profiles for the profileId %s: %v", profileId, err)
// 			return
// 		}
// 		log.Debugf("Record DM action in person_actions table for profileId: %s", profileObject.PersonId)
// 		var actionType int
// 		if row.GroupType == 0 {
// 			actionType = conf.GROUP_CHAT_ACTION
// 		} else if row.GroupType == 1 {
// 			actionType = conf.DM_ACTION
// 		}
// 		err = UpdatePersonAction(profileObject.PersonId, actionType)
// 		if err != nil {
// 			log.Errorf("Error creating/updating GroupChat action record for personId: %s", profileObject.PersonId)
// 		}
// 	}(row.CreatedBy)

// 	return err
// }

// func GetGroup(id string) (*models.Group, error) {
// 	group, err := repositories.GetGroup(id)
// 	return group, err
// }

// func UpdateGroup(id string, row *models.Group) error {
// 	_, err := stores.UpdateGroup(row)
// 	// err := repositories.PersistSaveGroup(row.Id, row)
// 	if err != nil {
// 		log.Error(err)
// 		return err
// 	}
// 	err = SendMemberRelatedGroupUpdate(id)
// 	if err != nil {
// 		log.Error(err)
// 		return err
// 	}
// 	return err
// }

// const (
// 	DELETE_GROUP_ERROR_NONE              = 0
// 	DELETE_GROUP_ERROR_NOT_SUPPORTED     = 1
// 	DELETE_GROUP_ERROR_GROUP_NOT_FOUND   = 2
// 	DELETE_GROUP_ERROR_FAILED_TO_DELETE  = 3
// 	DELETE_GROUP_ERROR_PERMISSION_DENIED = 4
// 	DELETE_GROUP_ERROR_FAILED_TO_EXIT    = 5
// )

// func DeleteGroup(id string, requestingPersonId string) (*models.Group, error, int) {
// 	g, err := repositories.GetGroup(id)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err, DELETE_GROUP_ERROR_GROUP_NOT_FOUND
// 	}

// 	// if group already deleted
// 	if g.Status == conf.STATUS_INACTIVE {
// 		return g, nil, DELETE_GROUP_ERROR_NONE
// 	}

// 	// can't delete group if there are more than 1 member
// 	members := g.Members
// 	// remove flaibot profile if present
// 	members = utils.Filter(members, func(s string) bool { return s != FlaiBotProfileId })

// 	if len(members) > 1 {
// 		return nil, errors.New("can't delete group with more than 1 member"), DELETE_GROUP_ERROR_FAILED_TO_DELETE
// 	}

// 	// check if group has credits
// 	credits := 0
// 	if g.V2VCredits > 0 {
// 		// refund credits
// 		credits = g.V2VCredits
// 	}

// 	updatedGroup, err := stores.SoftDeleteGroup(id)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err, DELETE_GROUP_ERROR_FAILED_TO_DELETE
// 	}
// 	err = stores.DeleteGroup(id)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err, DELETE_GROUP_ERROR_FAILED_TO_DELETE
// 	}

// 	go stores.DeleteMessagesGivenGroupId(id)

// 	if credits > 0 {
// 		go TopUp(requestingPersonId, credits, "", models.WALLET_CREDIT_TYPE_REFUND_FROM_GROUP, false)
// 	}

// 	return updatedGroup, nil, DELETE_GROUP_ERROR_NONE
// }

// func AddGroupMember(id string, profileID string) (*models.Group, error) {
// 	log.Debugf("AddGroupMember | id: %s | profileID: %s", id, profileID)
// 	langCode := GetLangCodeOfProfile(profileID)
// 	log.Debugf("Primary language code for profileId %s: %s", profileID, langCode)

// 	group, err := stores.AddGroupMember(id, profileID, langCode)
// 	if err != nil {
// 		log.Error(err)
// 		return group, err
// 	}

// 	userClonedVoice := false
// 	if profileID != "" {
// 		userClonedVoice = IsUserHaveVoiceClone(profileID)
// 	}

// 	if userClonedVoice {
// 		// set this as voice option
// 		voiceOption := models.VoiceOptionData{}
// 		voiceOption.Age = 0
// 		voiceOption.Gender = 0
// 		voiceOption.SelfVoice = 1
// 		voiceOptions := group.VoiceOptions
// 		if voiceOptions == nil {
// 			voiceOptions = make(map[string]models.VoiceOptionData)
// 		}
// 		voiceOptions[profileID] = voiceOption
// 		group.VoiceOptions = voiceOptions

// 		log.Debugf("AddGroupMember | voiceOptions: %v", group.VoiceOptions)

// 		group, err = stores.UpdateVoiceOption(group.Id, profileID, voiceOption, true)
// 		if err != nil {
// 			log.Error(err)
// 			return group, err
// 		}
// 	}

// 	err = SendMemberRelatedGroupUpdate(id)
// 	if err != nil {
// 		log.Error(err)
// 		return group, err
// 	}
// 	return group, err
// }

// func AddGroupAdmin(id string, profileID string) (*models.Group, error) {
// 	group, err := stores.AddGroupAdmin(id, profileID)
// 	if err != nil {
// 		log.Error(err)
// 		return group, err
// 	}
// 	err = SendMemberRelatedGroupUpdate(id)
// 	if err != nil {
// 		log.Error(err)
// 		return group, err
// 	}
// 	return group, err
// }

// // / removal type: user removed(3)/ user exited(4)
// func RemoveGroupMember(id string, profileID string, personId string, removalType string) (*models.Group, error) {
// 	group, err := stores.RemoveGroupMember(id, profileID)
// 	if err != nil {
// 		log.Error(err)
// 		return group, err
// 	}

// 	profile, profileErr := GetProfile(profileID)
// 	if profileErr != nil {
// 		log.Error(profileErr)
// 		return nil, profileErr
// 	}
// 	if profile == nil {
// 		log.Errorf("profile not found: %s", profileID)
// 		return nil, errors.New("profile not found")
// 	}
// 	messageType := models.MessageTypeUserRemoved // user removed from group
// 	if removalType == conf.USER_EXITED {
// 		messageType = models.MessageTypeUserExited // user exited from group
// 	}
// 	message := GetMemberAddedOrRemovedMessage(profileID, profile.Name, group.Id, messageType, group.Name)
// 	sequenceNumber, err := CreateMessage(&message, "", "")
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}
// 	message.SequenceNumber = sequenceNumber

// 	// SendProfileRemovedMessage(group, profileID, personId, removalType, &message)
// 	atomic.AddUint64(&statistics.COUNT_UPDATE_GROUP_REMOVE_MEMBER, 1)
// 	// err = glibredis.SetGroupToRedis(group.Id, group)
// 	// if err != nil {
// 	// 	log.Error(err)
// 	// 	return nil, err
// 	// }
// 	err = SendMemberRelatedGroupUpdate(id)
// 	if err != nil {
// 		log.Error(err)
// 		return group, err
// 	}
// 	return group, err
// }

// func RemoveGroupAdmin(id string, profileID string) (*models.Group, error) {
// 	group, err := stores.RemoveGroupAdmin(id, profileID)
// 	if err != nil {
// 		log.Error(err)
// 		return group, err
// 	}
// 	err = SendMemberRelatedGroupUpdate(id)
// 	if err != nil {
// 		log.Error(err)
// 		return group, err
// 	}
// 	return group, err
// }

// func IsProfileValidAdmin(personId string, groupId string) (bool, error) {
// 	group, err := repositories.GetGroup(groupId)
// 	if err != nil {
// 		log.Error(err)
// 		return false, err
// 	}

// 	admins := group.Admins
// 	log.Debug("admins")
// 	log.Debug(admins)
// 	profiles, err := stores.GetProfilesByPersonId(personId)
// 	if err != nil {
// 		return false, err
// 	}
// 	for _, profile := range profiles {
// 		if utils.Contains(admins, profile.Id) {
// 			// authenticated user
// 			return true, err
// 		}

// 	}
// 	return false, errors.New("not valid admin")
// }

// func IsProfileIdBelongsToPersonId(personId string, profileId string) (bool, error) {
// 	profiles, err := stores.GetProfilesByPersonId(personId)
// 	if err != nil {
// 		return false, err
// 	}
// 	for _, profile := range profiles {
// 		if profile.Id == profileId {
// 			return true, err
// 		}
// 	}
// 	return false, errors.New("profile does not belong to person")
// }

// func IsProfileValidMember(personId string, profileId string, groupId string) (bool, error) {
// 	result, err := IsProfileIdBelongsToPersonId(personId, profileId)
// 	if !result {
// 		log.Error(err)
// 		return false, err
// 	}

// 	group, err := repositories.GetGroup(groupId)
// 	if err != nil {
// 		log.Error(err)
// 		return false, err
// 	}

// 	members := group.Members
// 	if utils.Contains(members, profileId) {
// 		return true, err
// 	}
// 	return false, errors.New("not valid member")
// }

// /* Get all profiles belongs to group
//  */
// func GetGroupProfiles(groupId string) (interface{}, error) {
// 	group, err := repositories.GetGroup(groupId)
// 	log.Debug(group)

// 	if err != nil {
// 		// return group, err
// 		log.Error(err)
// 		return nil, err
// 	}

// 	members := group.Members
// 	profiles := make([]interface{}, len(members))

// 	for i := 0; i < len(members); i++ {
// 		profile, err := stores.GetProfileById(members[i], false)
// 		if err == nil && profile != nil {
// 			profiles[i] = profile
// 		}
// 	}

// 	return profiles, err
// }

// func GetProfilesGivenGroupId(groupId string) ([]*models.Profile, error) {
// 	profiles := []*models.Profile{}

// 	group, err := repositories.GetGroup(groupId)
// 	log.Debug(group)

// 	if err != nil {
// 		// return group, err
// 		log.Error(err)
// 		return nil, err
// 	}

// 	members := group.Members
// 	for i := 0; i < len(members); i++ {
// 		profile, err := stores.GetProfileById(members[i], false)
// 		if err != nil {
// 			log.Error(err)
// 			return nil, err
// 		}

// 		profiles = append(profiles, profile)
// 	}

// 	return profiles, nil
// }

// func GetGroupsGivenProfileId(profileId string) ([]models.Group, error) {
// 	// @Todo: read from redis
// 	// This query is inefficient
// 	rows, err := glibdb.GetValuesByArrayQuery(conf.TABLE_GROUPS, "Members", profileId)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	groups := make([]models.Group, rows.Len())
// 	i := 0
// 	for e := rows.Front(); e != nil; e = e.Next() {
// 		group := models.Group{}
// 		groupString, err := json.Marshal(e.Value)
// 		if err != nil {
// 			return nil, err
// 		}
// 		json.Unmarshal(groupString, &group)
// 		groups[i] = group
// 		i++
// 	}

// 	return groups, nil
// }

// func GetGroupsGivenProfileIds(profileIds []string) ([]dto.GetGroupResponse, error) {
// 	// @Todo: read from redis
// 	rows, err := glibdb.GetValuesByArrayContainAny(conf.TABLE_GROUPS, "Members", profileIds)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	groups := make([]dto.GetGroupResponse, rows.Len())
// 	i := 0
// 	for e := rows.Front(); e != nil; e = e.Next() {
// 		group := models.Group{}
// 		groupString, err := json.Marshal(e.Value)
// 		if err != nil {
// 			return nil, err
// 		}
// 		json.Unmarshal(groupString, &group)
// 		otf := new(models.OnTheFlai)
// 		response := dto.GetGroupResponse{
// 			Group: group,
// 			Otf:   *otf,
// 		}
// 		// append otf
// 		otf, err = GetOnTheFlai(group.Id)
// 		if err != nil {
// 			log.Error(err)
// 		} else {
// 			if otf != nil {
// 				response.Otf = *otf
// 			}
// 		}
// 		groups[i] = response
// 		i++
// 	}

// 	return groups, nil

// }

// func SendProfileRemovedMessage(group *models.Group, profileId string, removerPersonId string, notificationType string, profileRemovedMessage *models.Message) error {
// 	log.Debugf("SendProfileRemovedMessage | removerPersonId: %s | group: %v | profileId: %s", removerPersonId, group, profileId)

// 	profile, err := stores.GetProfileById(profileId, false)
// 	if err != nil {
// 		log.Error(err)
// 		return err
// 	}
// 	if profile == nil {
// 		log.Errorf("%s id : %s", utils.ErrProfileNotFound, profileId)
// 		return errors.New("profile not found")
// 	}

// 	messageString := utils.JsonEncodeUnsafe(profileRemovedMessage)

// 	members := group.Members
// 	log.Debug("looping")
// 	for i := 0; i < len(members); i++ {
// 		log.Debugf("members[i] :%s", members[i])
// 		memberProfile, e := stores.GetProfileById(members[i], false)
// 		if e != nil {
// 			log.Error(e)
// 		}
// 		if memberProfile == nil {
// 			log.Errorf("%s id : %s", utils.ErrProfileNotFound, members[i])
// 			continue
// 		}
// 		personId := memberProfile.PersonId
// 		log.Debugf("personId :%s", personId)

// 		// don't send message to remover
// 		if removerPersonId != personId {
// 			// get message tokens
// 			devices, err := GetPersonDevices(personId)
// 			if err != nil {
// 				log.Error(err)
// 				return err
// 			}

// 			for _, device := range devices {
// 				token := device.DeviceInfo.FirebaseCloudMessagingToken
// 				device_platform := utils.GetDevicePlatform(device.DeviceInfo.DeviceType, device.DeviceInfo.OS)
// 				log.Debug("sendFcmDispatch")
// 				dp := CreateEmptyDispatchPending()
// 				if notificationType == conf.USER_REMOVED {
// 					log.Debug("notificationType = 3")
// 					dp.Headers.DispatchType = DispatchTypeUserRemoved
// 				} else if notificationType == conf.USER_EXITED {
// 					log.Debug("notificationType = 4")
// 					dp.Headers.DispatchType = DispatchTypeUserExited
// 				}
// 				dp.Payload = messageString
// 				e := sendFcmDispatch(dp, "", token, device_platform, device.LangCode)
// 				log.Error(e)
// 				LogFCMError(e)
// 			}
// 		}

// 	}

// 	if notificationType == conf.USER_REMOVED { // user removed
// 		// send message to exited user
// 		memberProfile, e := stores.GetProfileById(profileId, false)
// 		if e != nil {
// 			log.Error(e)
// 		}

// 		if memberProfile == nil {
// 			log.Errorf("%s id : %s", utils.ErrProfileNotFound, profileId)
// 			return utils.ErrProfileNotFound
// 		}
// 		log.Debugf("memberProfile: %v", memberProfile)
// 		personId := memberProfile.PersonId

// 		devices, err := GetPersonDevices(personId)
// 		if err != nil {
// 			log.Error(err)
// 			return err
// 		}

// 		for _, device := range devices {
// 			token := device.DeviceInfo.FirebaseCloudMessagingToken
// 			device_platform := utils.GetDevicePlatform(device.DeviceInfo.DeviceType, device.DeviceInfo.OS)
// 			log.Debug("sendFcmDispatch")
// 			dp := CreateEmptyDispatchPending()
// 			dp.Headers.DispatchType = DispatchTypeUserRemoved
// 			dp.Headers.ReceiverProfileId = memberProfile.Id
// 			dp.Payload = messageString
// 			e := sendFcmDispatch(dp, "", token, device_platform, device.LangCode)
// 			log.Error(e)
// 			LogFCMError(e)
// 		}
// 	}

// 	return nil
// }

// func GetMemberAddedOrRemovedMessage(profileId string, profileName string, groupId string, mType int, groupName string) models.Message {
// 	log.Info("GetMemberAddedOrRemovedMessage")

// 	currentTimeStamp := utils.CurrentMilliseconds()

// 	message := new(models.Message)
// 	message.Id = utils.GenerateId()
// 	message.SenderId = profileId
// 	message.SenderName = profileName
// 	message.ReceiverId = groupId
// 	message.GroupId = groupId
// 	message.MessageType = mType
// 	message.Text = ""
// 	message.CreatedAt = int(currentTimeStamp)
// 	message.UpdatedAt = int(currentTimeStamp)
// 	message.GroupName = groupName

// 	return *message
// }

// func ExitAllGroup(profiles []*models.Profile, personId string) {

// 	for i := 0; i < len(profiles); i++ {
// 		groups, err := GetGroupsGivenProfileId(profiles[i].Id)
// 		if err != nil {
// 			log.Error(err)
// 		}
// 		for j := 0; j < len(groups); j++ {
// 			RemoveGroupMember(groups[j].Id, profiles[i].Id, personId, conf.USER_EXITED)
// 		}
// 	}
// }

// type GetGroupResponse struct {
// 	models.Group
// 	Otf models.OnTheFlai `json:"otf"`
// }

// func GetGroupDetails(groupId string) GetGroupResponse {
// 	log.Debugf("GetGroupDetails called for groupId: %s", groupId)
// 	var wg sync.WaitGroup
// 	row := new(models.Group)
// 	otf := new(models.OnTheFlai)
// 	var errRow, errOtf error

// 	wg.Add(2)

// 	// GetGroup goroutine
// 	go func() {
// 		defer wg.Done()
// 		row, errRow = GetGroup(groupId)
// 	}()

// 	// GetOnTheFlai goroutine
// 	go func() {
// 		defer wg.Done()
// 		log.Debugf("GetOnTheFlai called for groupId: %s", groupId)
// 		otf, errOtf = GetOnTheFlai(groupId)

// 		if errOtf != nil {
// 			log.Error(errOtf)
// 			if strings.Contains(errOtf.Error(), utils.ErrFirestoreRPCNotFoundMessageIndicator) {
// 				otf = new(models.OnTheFlai)
// 			}
// 		}
// 	}()

// 	wg.Wait()

// 	if errRow != nil {
// 		log.Error(errRow)
// 	}

// 	if errOtf != nil {
// 		log.Error(errOtf)
// 	}

// 	log.Debugf("GetGroupDetails: Group: ")

// 	return GetGroupResponse{
// 		Group: *row,
// 		Otf:   *otf,
// 	}
// }

// func UpdateGroupDescription(groupId string, description string) (*models.Group, error) {
// 	updatedDescription := GetTruncatedString(description, GROUP_DESCRIPTION_MAX_LENGTH)
// 	updatedGroup, err := stores.UpdateDescription(groupId, updatedDescription)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	err = SendMemberRelatedGroupUpdate(groupId)
// 	if err != nil {
// 		log.Error(err)
// 	}

// 	return updatedGroup, nil
// }

// func UpdateGroupName(groupId string, name string) (*models.Group, error) {
// 	truncatedName := GetTruncatedString(name, GROUP_NAME_MAX_LENGTH)
// 	updatedGroup, err := stores.UpdateGroupName(groupId, truncatedName)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	err = SendMemberRelatedGroupUpdate(groupId)
// 	if err != nil {
// 		log.Error(err)
// 	}

// 	return updatedGroup, nil
// }

// func UpdateGroupProfilePicture(groupId string, profilePicture string, blurHash string) (*models.Group, error) {
// 	updatedGroup, err := stores.UpdateGroupProfilePicture(groupId, profilePicture, blurHash)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	err = SendMemberRelatedGroupUpdate(groupId)
// 	if err != nil {
// 		log.Error(err)
// 	}

// 	return updatedGroup, nil
// }

// func UpdateGroupType(groupId string, groupType int) (*models.Group, error) {
// 	return stores.UpdateGroupType(groupId, groupType)
// }
