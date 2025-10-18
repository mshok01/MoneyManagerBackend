package services

// func SetUserId(firebaseAuthToken string, row *models.Person) (*models.Person, string, error) {
// 	person, err := CreatePerson(row)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, "", err
// 	}

// 	log.Debugf("person id: %s", person.Id)

// 	customId, err := auth.SetPersonIdClaim(firebaseAuthToken, person.Id)
// 	if err != nil {
// 		log.Error(err)
// 	}

// 	return person, customId, nil
// }

// func UpdateFireUUid(personId string, fireUUid string, firebaseAuthToken string) (*models.User, string, error) {
// 	log.Debugf("UpdateFireUUid: %s, %s", personId, fireUUid)
//
// 	person, err := AddFirebaseUserUid(personId, fireUUid)
// 	if err != nil {
// 		log.Error(err)
// 		return nil, "", err
// 	}
//
// 	customId, err := auth.SetPersonIdClaim(firebaseAuthToken, personId)
// 	if err != nil {
// 		log.Error(err)
// 	}
//
// 	return person, customId, nil
// }

// func IsValidApiToken(accessToken string) bool {
// 	token := os.Getenv(conf.API_KEY)
// 	if accessToken != token {
// 		return false
// 	}
// 	return true
// }

// func GetAuthInfo(uuid string) string {
// 	log.Debugf("GetAuthInfo")
//
// 	userData, err := auth.GetUserInfo(uuid)
// 	if err != nil {
// 		log.Error(err)
// 		return ""
// 	}
//
// 	providerInfo := userData.ProviderUserInfo
// 	if len(providerInfo) == 0 {
// 		return ""
// 	}
//
// 	rawId := ""
// 	for _, provider := range providerInfo {
// 		if provider.ProviderID == "apple.com" {
// 			rawId = provider.UID
// 		}
// 	}
//
// 	return rawId
// }
