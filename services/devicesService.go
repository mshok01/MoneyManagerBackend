package services

func DevicesPing() string {
	return "pong! from devices service"
}

// func CreateDevice(row *models.Device) error {
// 	row.Id = utils.GenerateId()
// 	row.CreatedAt = utils.CurrentMilliseconds()
// 	row.UpdatedAt = utils.CurrentMilliseconds()
// 	// @Todo: should check for last sync
// 	atomic.AddUint64(&statistics.COUNT_CREATE_DEVICE, 1)

// 	_, err := stores.SaveNewDevice(row)

// 	// add new device to redis person devices
// 	err = glibredis.ClearPersonDeviceIdsFromRedis(row.PersonId)
// 	if err != nil {
// 		log.Error(err)
// 		return err
// 	}

// 	GetPersonDevices(row.PersonId)
// 	return err
// }

// func GetDevice(id string) (*models.Device, error) {
// 	return stores.GetDeviceById(id, true)
// }

// func UpdateDevice(id string, row *models.Device) error {
// 	if row.Id == "" || row.PersonId == "" {
// 		log.Errorf("try to update device info to nil, device to up: %v", row)
// 		return fmt.Errorf("UpdateDevice on device ID : %s and Person ID : %s", row.Id, row.PersonId)
// 	}
// 	log.Debugf("===== Starting UpdateDevice | deviceId: %s | row: %v", id, row)
// 	atomic.AddUint64(&statistics.COUNT_UPDATE_DEVICE, 1)
// 	_, err := stores.UpdateDevice(id, row)
// 	return err
// }

// func UpdateDeviceTimezone(id string, time_zone string) error {
// 	_, err := stores.UpdateDeviceTimezone(id, time_zone)
// 	return err
// }

// func UpdateDeviceLastActive(id string, lastActive string) {
// 	log.Debugf("UpdateDeviceLastActive | id : %s | lastActive : %s", id, lastActive)

// 	stores.UpdateDeviceLastActive(id, lastActive)
// 	glibredis.QueueUpDeviceIdToInactiveSet(
// 		id,
// 		float64(time.Now().Unix()),
// 	)
// }

// func DeleteDevice(id string) error {
// 	deregisterDevice(id)
// 	return stores.DeleteDevice(id)
// }

// func GetPersonAllDevicesFromFirestore(personId string) ([]models.Device, error) {
// 	log.Debugf("GetPersonAllDevicesFromFirestore | personId : %s", personId)

// 	rows, err := glibdb.GetRecordsByCondition(conf.TABLE_DEVICES, "PersonId", personId)
// 	if err != nil {
// 		log.Errorf("GetPersonDevices: Error fetching devices: %v", err)
// 		return nil, err
// 	}

// 	devices := make([]models.Device, 0)
// 	for e := rows.Front(); e != nil; e = e.Next() {
// 		device := models.Device{}
// 		devicesString, err := json.Marshal(e.Value)
// 		if err != nil {
// 			log.Debugf("GetPersonDevices err: %+v", err)
// 			continue
// 		}
// 		json.Unmarshal(devicesString, &device)

// 		if device.IsInActive == 1 {
// 			continue
// 		}

// 		d, err := stores.GetDeviceFromRedis(device.Id)
// 		if err != nil {
// 			if device.IsInActive != 1 {
// 				devices = append(devices, device)
// 			}
// 		} else if d != nil {
// 			devices = append(devices, *d)
// 		}
// 	}

// 	return devices, nil
// }

// func GetPersonDevices(personId string) ([]models.Device, error) {
// 	loadDevices := false
// 	deviceIds, err := glibredis.GetDeviceIdsByPersonIdFromRedis(personId)
// 	if err != nil {
// 		log.Error(err)
// 		loadDevices = true
// 	} else if (deviceIds == nil) || (len(deviceIds) == 0) {
// 		loadDevices = true
// 	}

// 	if loadDevices {
// 		log.Debugf("LoadAllDevicesOfPerson: Load devices from firestore")
// 		devices, err := GetPersonAllDevicesFromFirestore(personId)
// 		if err != nil {
// 			log.Errorf("LoadAllDevicesOfPerson: Error fetching devices with PersonId %s: %v", personId, err)
// 			return nil, err
// 		}

// 		deviceIds = make([]string, len(devices))
// 		for i, device := range devices {
// 			deviceIds[i] = device.Id
// 			// load to redis
// 			stores.SaveDeviceToRedis(&device)
// 		}

// 		glibredis.LoadDeviceIdsByPersonIdToRedis(personId, deviceIds)

// 		return devices, nil
// 	}

// 	devices := make([]models.Device, 0)
// 	for _, deviceId := range deviceIds {
// 		device, err := stores.GetDeviceById(deviceId, true)
// 		if err != nil {
// 			log.Errorf("LoadAllDevicesOfPerson: Error fetching device with Id %s: %v", deviceId, err)
// 			continue
// 		}
// 		if device.IsInActive != 1 {
// 			devices = append(devices, *device)
// 		}
// 	}

// 	return devices, nil
// }

// func DeleteDevicesOfPerson(personId string) error {
// 	log.Debugf(
// 		"Delete all devices of Person %s", personId,
// 	)
// 	devices, err := GetPersonDevices(personId)
// 	if err != nil {
// 		log.Error("Failed to fetch devices")
// 		return err
// 	}

// 	for _, device := range devices {

// 		err2 := DeleteDevice(device.Id)
// 		if err2 != nil {
// 			return err
// 		}
// 	}
// 	return nil
// }

// func DeviceBelongsToPerson(personId string, deviceIdToCheck string) (bool, error) {
// 	loadDevices := false
// 	deviceIds, err := glibredis.GetDeviceIdsByPersonIdFromRedis(personId)
// 	if err != nil {
// 		log.Error(err)
// 		loadDevices = true
// 	} else if (deviceIds == nil) || (len(deviceIds) == 0) {
// 		loadDevices = true
// 	}

// 	if loadDevices {
// 		GetPersonDevices(personId)
// 	}

// 	deviceIds, err = glibredis.GetDeviceIdsByPersonIdFromRedis(personId)
// 	if err != nil {
// 		log.Error(err)
// 		return false, err
// 	} else if (deviceIds == nil) || (len(deviceIds) == 0) {
// 		return false, nil
// 	}

// 	return HaveIntersection(deviceIds, []string{
// 		deviceIdToCheck,
// 	}), nil
// }

// func UpdateDeviceTimeZoneOffset(id string, timeZoneOffset int) error {
// 	log.Debugf("UpdateDeviceTimeZoneOffset | id : %s | timeZoneOffset : %d", id, timeZoneOffset)
// 	_, err := stores.UpdateDeviceTimezoneOffset(id, timeZoneOffset)
// 	return err
// }

// func SyncLastActiveDevice(personId string) error {
// 	log.Debugf("SyncLastActiveDevice | personId : %s", personId)
// 	GetPersonDevices(personId)
// 	return nil
// }

// func normaliseTimeToMilliseconds(timeStampValue int64) int64 {
// 	// If timestamp in seconds, convert to milliseconds
// 	if timeStampValue < 10000000000 {
// 		timeStampValue *= 1000
// 	}
// 	return timeStampValue
// }

// func CheckAndMarkDeviceInActive(device models.Device) {
// 	currentTime := utils.CurrentMilliseconds()
// 	thresholdTime := currentTime - 30*24*60*60*1000

// 	if device.LastActive < utils.NumberToString(thresholdTime) {
// 		log.Debugf("device is inactive for more than 30 days: %s", device.Id)
// 		// device is inactive for more than 30 days
// 		_, err := stores.SetDeviceAsInActive(device.Id)
// 		if err != nil {
// 			log.Errorf("CheckAndMarkDeviceInActive: Error marking device as inactive: %v", err)
// 		}
// 	}
// }

// func UpdateDeviceFcmToken(deviceId string, fcmToken string) (*models.Device, error) {
// 	// device, err := stores.UpdateDeviceFcmToken(deviceId, fcmToken)
// 	// if err != nil {
// 	// 	log.Errorf("UpdateDeviceFcmToken: Error updating device FCM token: %v", err)
// 	// }

// 	// todo: remove this once client side changes are pushed
// 	device, err := stores.GetDeviceById(deviceId, true)

// 	return device, err
// }

// func CheckAndChangeStatusOfInactiveDevices() ([]models.Device, error) {
// 	log.Debugf("CheckAndChangeStatusOfInactiveDevices")
// 	// in-active - last active > 30 days
// 	currentTime := utils.CurrentMilliseconds()
// 	thresholdTime := currentTime - 30*24*60*60*1000

// 	// get time in millis for a particular date
// 	// thresholdTime := utils.GetTimeInMillisecondsForDate("2021-01-01")

// 	log.Debugf("CheckAndChangeStatusOfInactiveDevices | thresholdTime : %d", thresholdTime)

// 	// get all devices from firestore
// 	ctx := context.Background()
// 	iter := glibdb.Client.Collection(glibdb.GetCollectionName(conf.TABLE_DEVICES)).Documents(ctx)
// 	defer iter.Stop()

// 	devices := make([]models.Device, 0)

// 	for {
// 		doc, err := iter.Next()
// 		if err == iterator.Done {
// 			break
// 		}

// 		if err != nil {
// 			log.Errorf("CheckAndChangeStatusOfInactiveDevices: Error fetching devices: %v", err)
// 			return nil, err
// 		}

// 		device := new(models.Device)
// 		err = doc.DataTo(device)
// 		if err != nil {
// 			log.Errorf("CheckAndChangeStatusOfInactiveDevices: Error fetching devices: %v", err)
// 			continue
// 		}

// 		log.Debugf("CheckAndChangeStatusOfInactiveDevices | isInactive : %d", device.IsInActive)
// 		if device.IsInActive == 1 {
// 			continue
// 		}

// 		if device.LastActive == "" {
// 			stores.SetDeviceInactiveAndAddLastActive(device.Id, utils.NumberToString(thresholdTime))
// 		} else {
// 			lastActive := device.LastActive
// 			if lastActive < utils.NumberToString(thresholdTime) {
// 				// make device inactive
// 				stores.SetDeviceAsInActive(device.Id)
// 			} else {
// 				stores.SetDeviceAsActive(device.Id)
// 			}
// 		}

// 	}

// 	return devices, nil
// }

// func GetDevicesByPersonId(personId string) ([]models.Device, error) {
// 	log.Debugf("GetDevicesByPersonId | personId : %s", personId)

// 	devices, err := GetPersonAllDevicesFromFirestore(personId)
// 	if err != nil {
// 		log.Errorf("GetDevicesByPersonId: Error fetching devices with PersonId %s: %v", personId, err)
// 		return nil, err
// 	}
// 	if len(devices) == 0 {
// 		return nil, nil
// 	}
// 	return devices, nil
// }

// func GetOldDevicesCount() (int, error) {
// 	log.Debugf("GetOldDevicesCount")

// 	// Calculate timestamp for 1 year ago (365 days in milliseconds)
// 	currentTime := utils.CurrentMilliseconds()
// 	oneYearAgo := currentTime - 365*24*60*60*1000

// 	log.Debugf("GetOldDevicesCount | oneYearAgo threshold: %d", oneYearAgo)

// 	// Query devices where lastActive < oneYearAgo
// 	rows, err := glibdb.GetRecordsGivenCondition(conf.TABLE_DEVICES, "LastActive", utils.NumberToString(oneYearAgo), "<")
// 	if err != nil {
// 		log.Errorf("GetOldDevicesCount: Error querying devices: %v", err)
// 		return 0, err
// 	}

// 	count := 0
// 	for e := rows.Front(); e != nil; e = e.Next() {
// 		device := new(models.Device)
// 		deviceBytes, err := json.Marshal(e.Value)
// 		if err != nil {
// 			log.Errorf("GetOldDevicesCount: Error marshaling device: %v", err)
// 			continue
// 		}

// 		err = json.Unmarshal(deviceBytes, device)
// 		if err != nil {
// 			log.Errorf("GetOldDevicesCount: Error unmarshaling device: %v", err)
// 			continue
// 		}

// 		// Count devices that are either:
// 		// 1. Have empty lastActive (treat as very old)
// 		// 2. Have lastActive older than 1 year
// 		if device.LastActive == "" || device.LastActive < utils.NumberToString(oneYearAgo) {
// 			count++
// 		}
// 	}

// 	log.Debugf("GetOldDevicesCount: Found %d devices older than 1 year", count)
// 	return count, nil
// }

// func MakeDeviceInActive(deviceId string) (*models.Device, error) {
// 	log.Debugf("MakeDeviceInActive | deviceId : %s", deviceId)

// 	device, err := stores.SetDeviceAsInActive(deviceId)
// 	if err != nil {
// 		log.Errorf("MakeDeviceInActive: Error marking device as inactive: %v", err)
// 		return nil, err
// 	}

// 	return device, nil
// }

// func GetLatestActiveDeviceBuildNumberGivenPersonId(personId string) int {
// 	log.Debugf("GetLatestActiveDeviceBuildNumberGivenPersonId | personId : %s", personId)

// 	devices, err := GetPersonDevices(personId)
// 	if err != nil {
// 		log.Errorf("GetLatestActiveDeviceBuildNumberGivenPersonId: Error fetching devices with PersonId %s: %v", personId, err)
// 		return 0
// 	}

// 	if len(devices) == 0 {
// 		return 0
// 	}

// 	latestBuildNumber := 0
// 	lastActiveTimestamp := "1643590702541"
// 	for _, device := range devices {
// 		if device.LastActive >= lastActiveTimestamp {
// 			latestBuildNumber = device.AppBuildNumber
// 		}
// 	}

// 	return latestBuildNumber
// }

// func GetLatestDeviceByPersonId(personId string) (*models.Device, error) {
// 	log.Debugf("GetLatestDeviceByPersonId | personId : %s", personId)

// 	devices, err := GetPersonDevices(personId)
// 	if err != nil {
// 		log.Errorf("GetLatestDeviceByPersonId: Error fetching devices with PersonId %s: %v", personId, err)
// 		return nil, err
// 	}

// 	if len(devices) == 0 {
// 		return nil, nil
// 	}

// 	// sort devices by last active timestamp
// 	sort.Slice(devices, func(i, j int) bool {
// 		return devices[i].LastActive > devices[j].LastActive
// 	})

// 	return &devices[0], nil
// }

// func UpdatePersonIdForDevice(deviceId string, personId string) (*models.Device, error) {
// 	log.Debugf("UpdatePersonIdForDevice | deviceId : %s, personId : %s", deviceId, personId)

// 	device, err := stores.UpdatePersonIdForDevice(deviceId, personId)
// 	if err != nil {
// 		log.Errorf("UpdatePersonIdForDevice: Error updating personId for device: %v", err)
// 		return nil, err
// 	}

// 	return device, nil
// }
