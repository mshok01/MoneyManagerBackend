package services

func PersonsPing() string {
	return "pong! from persons service"
}

// func CreateUser(row *models.Person) (*models.Person, error) {
// 	row.Id = utils.GenerateId()

// 	newPerson, err := stores.SaveNewPerson(row)
// 	if err != nil {
// 		return nil, err
// 	}

// 	return newPerson, err
// }

// func GetPerson(id string) (*models.Person, error) {
// 	return stores.GetPersonById(id, true)
// }

// func DeletePerson(id string) error {
// 	_, err := stores.DeletePerson(id)
// 	return err
// }

// func GetPersonDetailsGivenFireId(fireId string) (*models.Person, []dto.GetGroupResponse, []*models.Profile, error) {
// 	person, err := stores.GetPersonByKeyValue("FirebaseUserUids", fireId, "array-contains")
// 	if err != nil {
// 		if err == glibdb.ErrRecordNotFound {
// 			log.Debugf("Person with FirebaseUserUid %s not found", fireId)
// 		} else {
// 			log.Error("Database error while fetching person:", err)
// 		}
// 		return nil, nil, nil, err
// 	}
// 	profiles, err := GetProfilesByPersonId(person.Id)
// 	if err != nil {
// 		return nil, nil, nil, err
// 	}

// 	groups := []dto.GetGroupResponse{}
// 	for i := 0; i < len(profiles); i++ {
// 		profileGroups, err := GetGroupsGivenProfileId(profiles[i].Id)
// 		if err != nil {
// 			return nil, nil, profiles, err
// 		}
// 		// groups = append(groups, profileGroups)
// 		for j := 0; j < len(profileGroups); j++ {
// 			group := profileGroups[j]
// 			otf := new(models.OnTheFlai)
// 			data := dto.GetGroupResponse{
// 				Group: group,
// 				Otf:   *otf,
// 			}
// 			otf, err = GetOnTheFlai(group.Id)
// 			if err != nil {
// 				log.Error(err)
// 			} else {
// 				if otf != nil {
// 					data.Otf = *otf
// 				}
// 			}

// 			groups = append(groups, data)
// 		}

// 	}

// 	return person, groups, profiles, nil
// }

// func UpdatePersonalDetails(personId string, name string, email string, phone string, profilePic string) (*models.Person, error) {
// 	log.Debugf("UpdatePersonalDetails: personId: %s, name: %s, email: %s, phone: %s", personId, name, email, phone)

// 	person, err := stores.UpdatePersonBasicDetails(personId, name, email, phone, profilePic)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	return person, nil
// }

// func MergePersonDetails(currentPersonId string, oldPersonId string) (*models.Person, error) {
// 	log.Debugf("MergePersonDetails: currentPersonId: %s, oldPersonId: %s", currentPersonId, oldPersonId)

// 	currentPerson, err := stores.GetPersonById(currentPersonId, true)
// 	if err != nil {
// 		return nil, err
// 	}

// 	oldPerson, err := stores.GetPersonById(oldPersonId, true)
// 	if err != nil {
// 		return nil, err
// 	}

// 	if oldPerson.Name != "" {
// 		currentPerson.Name = oldPerson.Name
// 	}

// 	if oldPerson.Email != "" {
// 		currentPerson.Email = oldPerson.Email
// 		emails := currentPerson.SecondaryEmails
// 		if emails == nil {
// 			emails = make([]string, 0)

// 		}

// 		if !utils.Contains(emails, oldPerson.Email) {
// 			emails = append(emails, oldPerson.Email)
// 			currentPerson.SecondaryEmails = emails
// 		}
// 	}

// 	if oldPerson.Phone != "" {
// 		currentPerson.Phone = oldPerson.Phone
// 	}

// 	if oldPerson.ProfilePicture != "" {
// 		currentPerson.ProfilePicture = oldPerson.ProfilePicture
// 	}

// 	// merge v2v details
// 	if oldPerson.V2VEnabled != 0 {
// 		currentPerson.V2VEnabled = oldPerson.V2VEnabled
// 	}

// 	if oldPerson.V2VPlan != 0 {
// 		currentPerson.V2VPlan = oldPerson.V2VPlan
// 	}

// 	if oldPerson.V2VPlanChangedAt != 0 {
// 		currentPerson.V2VPlanChangedAt = oldPerson.V2VPlanChangedAt
// 	}

// 	if oldPerson.V2VLimit != 0 {
// 		currentPerson.V2VLimit = oldPerson.V2VLimit
// 	}

// 	if oldPerson.V2VConsentUrl != "" {
// 		currentPerson.V2VConsentUrl = oldPerson.V2VConsentUrl
// 	}

// 	if oldPerson.V2VCloneOptionId != "" {
// 		currentPerson.V2VCloneOptionId = oldPerson.V2VCloneOptionId
// 	}

// 	if oldPerson.VoiceCloneUrl != "" {
// 		currentPerson.VoiceCloneUrl = oldPerson.VoiceCloneUrl
// 	}

// 	// single player mode
// 	if oldPerson.IsSinglePlayerModePerson != 0 {
// 		currentPerson.IsSinglePlayerModePerson = oldPerson.IsSinglePlayerModePerson
// 	}

// 	if oldPerson.HaveSinglePlayerAccess != 0 {
// 		currentPerson.HaveSinglePlayerAccess = oldPerson.HaveSinglePlayerAccess
// 	}

// 	if oldPerson.HavePermenantSpeakTogetherAccess != 0 {
// 		currentPerson.HavePermenantSpeakTogetherAccess = oldPerson.HavePermenantSpeakTogetherAccess
// 	}

// 	// referral code
// 	if oldPerson.ReferralCode != "" {
// 		currentPerson.ReferralCode = oldPerson.ReferralCode
// 	}

// 	// referred by
// 	if oldPerson.ReferredBy != "" {
// 		currentPerson.ReferredBy = oldPerson.ReferredBy
// 	}

// 	person, err := stores.UpdatePerson(currentPersonId, currentPerson)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	return person, nil
// }

// func UpdatePersonEmail(personId string, email string) error {
// 	log.Debugf("UpdatePersonEmail: personId: %s, email: %s", personId, email)

// 	_, err := stores.UpdatePersonEmail(personId, email)
// 	if err != nil {
// 		log.Error(err)
// 		return err
// 	}
// 	return nil
// }

// func IsPersonExistsWithMail(email string) bool {
// 	log.Debugf("IsPersonExistsWithMail: email: %s", email)

// 	criteria := make([]glibdb.Criterion, 0)
// 	criteria = append(criteria, glibdb.Criterion{
// 		Field:    "Email",
// 		Operator: "==",
// 		Value:    email,
// 	})

// 	criteria = append(criteria, glibdb.Criterion{
// 		Field:    "Status",
// 		Operator: "==",
// 		Value:    models.PERSON_STATUS_ACTIVE,
// 	})

// 	rows, err := glibdb.GetByMultipleCriteria(conf.TABLE_PERSONS, criteria)
// 	if err != nil {
// 		log.Error(err)
// 		return false
// 	}
// 	if rows.Len() > 0 {
// 		return true
// 	}

// 	return false
// }

// func SoftDeletePerson(personId string) error {
// 	log.Debugf("SoftDeletePerson: personId: %s", personId)

// 	// Pre-check: see if person has an active subscription before invoking cancellation
// 	hasActive := false
// 	if person, perr := GetPerson(personId); perr == nil {
// 		hasActive = (person.SubscriptionStatus == conf.SUBSCRIPTION_STATUS_ACTIVE)
// 	} else {
// 		log.Warnf("SoftDeletePerson: could not fetch person for subscription pre-check: %v", perr)
// 	}

// 	_, err := stores.DeletePerson(personId)
// 	if err != nil {
// 		log.Error(err)
// 		return err
// 	}

// 	// After soft delete, verify and cancel any active subscription
// 	if hasActive {
// 		go func(pid string) {
// 			cancelled, cancelErr, errorCode := VerifyAndCancelSubscription(pid)
// 			msg := fmt.Sprintf("SoftDeletePerson: VerifyAndCancelSubscription personId=%s cancelled=%t errorCode=%d", pid, cancelled, errorCode)
// 			if cancelErr != nil {
// 				msg = msg + ", err=" + cancelErr.Error()
// 			}
// 			InformViaSlack(msg)
// 		}(personId)
// 	}

// 	// todo: remove clone urls and other removable details

// 	return nil
// }

// func GetAllPersons() ([]*models.Person, error) {
// 	log.Debugf("GetAllPersons")

// 	// get all persons
// 	ctx := context.Background()
// 	iter := glibdb.Client.Collection(glibdb.GetCollectionName(conf.TABLE_PERSONS)).Documents(ctx)
// 	defer iter.Stop()

// 	persons := make([]*models.Person, 0)

// 	for {
// 		doc, err := iter.Next()
// 		if err == iterator.Done {
// 			break
// 		}
// 		if err != nil {
// 			return nil, err
// 		}
// 		person := new(models.Person)
// 		err = doc.DataTo(person)
// 		if err != nil {
// 			log.Error(err)
// 			continue
// 		}
// 		persons = append(persons, person)
// 	}

// 	return persons, nil
// }

// func AddFirebaseUserUid(personId string, firebaseUid string) (*models.Person, error) {
// 	log.Debugf("AddFirebaseUserUid: personId: %s, firebaseUid: %s", personId, firebaseUid)

// 	person, err := stores.AddFirebaseUserUid(personId, firebaseUid)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, err
// 	}

// 	return person, nil
// }
