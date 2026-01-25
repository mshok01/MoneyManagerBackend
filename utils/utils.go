package utils

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/moneymanager/moneymanager-backend/conf"
	log "github.com/sirupsen/logrus"

	"github.com/google/uuid"
)

var NODE_NAME string

var letters = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
var CacheDeviceExcerptKeyIndex = make(map[string]int)
var mutex = sync.RWMutex{}

// To read from the map safely
func ReadFromCache(key string) (int, bool) {
	mutex.RLock()
	defer mutex.RUnlock()
	idx, ok := CacheDeviceExcerptKeyIndex[key]
	return idx, ok
}

// To write to the map safely
func WriteToCache(key string, value int) {
	mutex.Lock()
	defer mutex.Unlock()
	CacheDeviceExcerptKeyIndex[key] = value
}

const FIREBASE_CRED_FILE_PRODUCTION = "moneymanager-1224.json"
const FIREBASE_CRED_FILE_STAGING = "moneymanager-1224.json"

func CurrentMilliseconds() int64 {
	return time.Now().UTC().UnixMilli()
}

/* Generate random string from uuid
 */
func GenerateId() string {
	newUUID := uuid.New()
	truncatedId := newUUID[:16]
	encodedString := base64.RawURLEncoding.EncodeToString(truncatedId)
	return encodedString
}

/* Generate raw UUID bytes for binary frames
 */
func GenerateUUIDBytes() [16]byte {
	newUUID := uuid.New()
	var result [16]byte
	copy(result[:], newUUID[:])
	return result
}

func SliceContains(slice []string, item string) bool {
	set := make(map[string]struct{}, len(slice))
	for _, s := range slice {
		set[s] = struct{}{}
	}

	_, ok := set[item]
	return ok
}

func SliceContainsIgnoreCase(slice []string, item string) bool {
	for _, s := range slice {
		if strings.EqualFold(s, item) {
			return true
		}
	}
	return false
}

func Contains(s []string, e string) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

func GenerateRandomString(n int) string {
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func PrintSlice(s []int) {
	fmt.Printf("len=%d cap=%d %v\n", len(s), cap(s), s)
}

func ConvertListToSlice() {

}

func RandomNumber(min int, max int) int {
	return rand.Intn(max-min) + min
}

func NumberToString(inp int64) string {
	return strconv.Itoa(int(inp))
}

func NumberToStringIntType(inp int) string {
	return strconv.Itoa(int(inp))
}

func IsStaging() bool {
	envString := os.Getenv("ENV")
	if envString == "staging" {
		return true
	} else {
		return false
	}
}

func IsProd() bool {
	envString := os.Getenv("ENV")
	if envString == "prod" {
		return true
	} else {
		return false
	}
}

func IsQa() bool {
	envString := os.Getenv("ENV")
	if envString == "qa" {
		return true
	} else {
		return false
	}
}

func IsLocal() bool {
	if IsProd() || IsQa() || IsStaging() {
		return false
	} else {
		return true
	}
}

func JsonEncode(inp interface{}) (string, error) {
	text, err := json.Marshal(inp)
	if err != nil {
		log.Errorf("Error %v in JsonEncode for input: %v", err, inp)
		return "", err
	}
	return string(text), nil
}

func JsonEncodeUnsafe(inp interface{}) string {
	text, err := json.Marshal(inp)
	if err != nil {
		log.Errorf("Error %v in JsonEncode for input: %v", err, inp)
		return ""
	}
	return string(text)
}

func JsonDecode(inp string) map[string]interface{} {
	sec := map[string]interface{}{}
	if err := json.Unmarshal([]byte(inp), &sec); err != nil {
		panic(err)
	}
	return sec
}

func JsonDecodeUnsafe(inp string, v interface{}) {
	json.Unmarshal([]byte(inp), v)
}

func NodeName() string {
	if NODE_NAME == "" {
		NODE_NAME = uuid.New().String()
		log.Info("Creating new node name:" + NODE_NAME)
	}
	return NODE_NAME
}

func Intersection(s1, s2 []string) (inter []string) {
	hash := make(map[string]bool)
	for _, e := range s1 {
		hash[e] = true
	}
	for _, e := range s2 {
		// If elements present in the hashmap then append intersection list.
		if hash[e] {
			inter = append(inter, e)
		}
	}
	//Remove dups from slice.
	inter = RemoveSliceDuplicates(inter)
	return
}

func RemoveSliceDuplicates(elements []string) (nodups []string) {
	encountered := make(map[string]bool)
	for _, element := range elements {
		if !encountered[element] {
			nodups = append(nodups, element)
			encountered[element] = true
		}
	}
	return
}

func RemoveStringFromSlice(s []string, r string) []string {
	for i, v := range s {
		if v == r {
			return append(s[:i], s[i+1:]...)
		}
	}
	return RemoveSliceDuplicates(s)
}

func RemoveStringsFromSlice(slice []string, elements []string) []string {
	for _, element := range elements {
		slice = RemoveStringFromSlice(slice, element)
	}
	return RemoveSliceDuplicates(slice)
}

func GetFirebaseCredFilePath() (error, string) {
	path, err := os.Getwd()
	if err != nil {
		log.Error(err)
		return err, ""
	}
	log.Info("root path is:" + path)
	if path == "/" || path == "" {
		path += "app/conf/"
	} else {
		path += "/conf/"
	}
	if IsStaging() {
		path += FIREBASE_CRED_FILE_STAGING
	} else {
		path += FIREBASE_CRED_FILE_PRODUCTION
	}
	return nil, path
}

func GetDefaultBucketName() string {
	return GetFirebaseProjectId() + ".appspot.com"
}

func GetFirebaseProjectId() string {
	// log.Info("FIREBASE_PROJECT_ID:" + os.Getenv("FIREBASE_PROJECT_ID"))
	return os.Getenv("FIREBASE_PROJECT_ID")
}

func GetUtilPath() string {
	_, b, _, _ := runtime.Caller(0)
	utilPath := filepath.Dir(b)

	return utilPath
}

func GetFirebaseCredentialFile(configFilePath string) string {
	log.Info("GetFirebaseCredentialFile: " + configFilePath)

	cmdCommand := "gcloud secrets versions access latest --secret=FIREBASE_CREDENTIAL --project=" + GetFirebaseProjectId() + " > " + configFilePath
	log.Info("cmdCommand: " + cmdCommand)

	cmd := exec.Command("bash", "-c", cmdCommand)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err1 := cmd.Output()

	if err1 != nil {
		log.Errorf("Command execution failed. Error: %v, Stderr: %s", err1, stderr.String())
		return err1.Error()
	}

	log.Infof("stdout: %s", string(stdout))

	// Print the output
	return string(stdout)
}

func GetConfFileContent(filePath string) ([]byte, error) {
	path, err := os.Getwd()
	if err != nil {
		log.Error(err)
		return nil, err
	}
	if path == "/" || path == "" {
		path += "app/conf/"
	} else {
		path += "/conf/"
	}
	path += filePath
	// log.Info("conf file path is:" + path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func Stringify(object interface{}) (string, error) {
	out, err := json.Marshal(object)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// define function to copy struct fields
func CopyStructFields(src, dest interface{}) {
	srcVal := reflect.ValueOf(src).Elem()
	destVal := reflect.ValueOf(dest).Elem()

	for i := 0; i < srcVal.NumField(); i++ {
		field := srcVal.Type().Field(i)
		val := srcVal.Field(i)
		destField := destVal.FieldByName(field.Name)

		if destField.IsValid() && destField.CanSet() {
			destField.Set(val)
		}
	}
}

func IsStringEqualCaseInsensitive(string1 string, string2 string) bool {
	return strings.EqualFold(strings.TrimSpace(string1), strings.TrimSpace(string2))
}

func GetDevicePlatform(deviceType string, deviceOs string) string {
	if deviceType == conf.DEVICE_TYPE_ANDROID {
		return conf.DEVICE_PLATFORM_ANDROID
	}
	if deviceOs == conf.DEVICE_TYPE_IOS ||
		deviceOs == conf.DEVICE_TYPE_IPAD {
		return conf.DEVICE_PLATFORM_IOS
	}
	// default fallback
	return conf.DEVICE_PLATFORM_ANDROID
}

func includeKeyIdx(slice []int, num int) bool {
	for _, n := range slice {
		if n == num {
			return true
		}
	}
	return false
}

func ContainAnyEmptyString(data []string, excludedIdx []int) bool {
	for idx, str := range data {
		if !includeKeyIdx(excludedIdx, idx) {
			if str == "" {
				return true
			}
		}
	}
	return false
}

func GetObjectKeys(obj interface{}) ([]string, error) {
	// Check if the object is a map
	if m, ok := obj.(map[string]interface{}); ok {
		keys := make([]string, 0, len(m))

		// Retrieve all the keys from the map
		for k := range m {
			keys = append(keys, k)
		}

		return keys, nil
	} else {
		return nil, fmt.Errorf("object is not a map[string]interface{}")
	}
}

func HashSortedKeyValue(object interface{}) (string, error) {
	byteResult, err := json.Marshal(object)
	if err != nil {
		fmt.Println("Error:", err)
		return "", err
	}
	return HashString(string(byteResult)), nil
}

func HashString(input string) string {
	hasher := sha256.New()
	hasher.Write([]byte(input))
	hash := hasher.Sum(nil)
	return hex.EncodeToString(hash)[:16] // Adjust the length as per your requirement
}

func CopyEnv() {

	// Copy .env file from upper folder to current folder
	err := copyFile("../.env", ".env")
	if err != nil {
		log.Fatal(err)
	}

	// Copy 'conf' folder from upper folder to current folder
	err = copyFolder("../conf", "conf")
	if err != nil {
		log.Fatal(err)
	}
}
func DeleteEnv() {

	// Delete the copied files and folder after finish
	err := os.Remove(".env")
	if err != nil {
		log.Println(err)
	}

	err = os.RemoveAll("conf")
	if err != nil {
		log.Println(err)
	}
}

// Copy a file from src to dst
func copyFile(src, dst string) error {
	source, err := os.Open(src)
	if err != nil {
		return err
	}
	defer source.Close()

	destination, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer destination.Close()

	_, err = io.Copy(destination, source)
	if err != nil {
		return err
	}

	err = destination.Sync()
	if err != nil {
		return err
	}

	return nil
}

// Copy a folder from src to dst
func copyFolder(src, dst string) error {
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relativePath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		newPath := filepath.Join(dst, relativePath)

		if info.IsDir() {
			err = os.MkdirAll(newPath, info.Mode())
			if err != nil {
				return err
			}
		} else {
			err = copyFile(path, newPath)
			if err != nil {
				return err
			}
		}

		return nil
	})

	if err != nil {
		return err
	}

	return nil
}
func IsString(value interface{}) bool {
	return reflect.TypeOf(value).Kind() == reflect.String
}

func CompareModels(model1, model2 interface{}) bool {
	// use reflection to get the value of each field in both models
	value1 := reflect.ValueOf(model1)
	value2 := reflect.ValueOf(model2)

	// check if the models have different types
	if value1.Type() != value2.Type() {
		return false
	}

	// loop through each field of the models and compare their values
	for i := 0; i < value1.NumField(); i++ {
		field1 := value1.Field(i)
		field2 := value2.Field(i)

		// compare the values of the fields
		if !reflect.DeepEqual(field1.Interface(), field2.Interface()) {
			return false
		}
	}

	return true
}

// structToMap converts a struct to a map by serializing it to JSON
// and then decoding it into a map.
func StructToMap(device interface{}) (map[string]interface{}, error) {
	data, err := json.Marshal(device)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	err = json.Unmarshal(data, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func RemoveSpecialChars(original string) string {
	var sb strings.Builder
	specialChars := `\` // can be extend to other characters : i.e `?*\<>`

	for _, r := range original {
		if !strings.ContainsRune(specialChars, r) {
			sb.WriteRune(r)
		}
	}

	return sb.String()
}

func SafeInterfaceToInt64(val interface{}) (int64, error) {
	if i64, ok := val.(int64); ok {
		return i64, nil
	} else if str64, ok := val.(string); ok {
		return strconv.ParseInt(str64, 10, 64)
	} else {
		return 0, fmt.Errorf("value is not an int64 / string that can be converted to int64")
	}
}

func UnmarshalSlice(fieldValue string, field reflect.Value) error {
	// Make sure that the field is settable; otherwise, Addr will cause a panic.
	if !field.CanSet() {
		return errors.New("field cannot be set")
	}

	// If fieldValue is empty, we don't need to unmarshal anything;
	// simply assign an empty slice of the correct type.
	if fieldValue == "" || fieldValue == ErrNilDataMessage || fieldValue == "{}" {
		field.Set(reflect.MakeSlice(field.Type(), 0, 0))
	} else {
		// Create a pointer to a new slice of the field's type so we can unmarshal into it.
		elemType := field.Type().Elem()
		newSlice := reflect.New(reflect.SliceOf(elemType)).Elem()

		err := json.Unmarshal([]byte(fieldValue), newSlice.Addr().Interface())
		if err != nil {
			return fmt.Errorf("error unmarshaling slice: %w", err)
		}

		// Assign the unmarshaled slice to the field.
		field.Set(newSlice)
	}
	return nil
}

func UnmarshalMap(fieldValue string, field reflect.Value) error {
	// Make sure that the field is settable; otherwise, Addr will cause a panic.
	if !field.CanSet() {
		return errors.New("field cannot be set")
	}

	// If fieldValue is empty, we don't need to unmarshal anything;
	// simply assign an empty map of the correct type.
	if fieldValue == "" || fieldValue == ErrNilDataMessage {
		field.Set(reflect.MakeMap(field.Type()))
	} else {
		// Create a pointer to a new map of the field's type so we can unmarshal into it.
		elemType := field.Type().Elem()
		newMap := reflect.New(reflect.MapOf(reflect.TypeOf(""), elemType)).Elem()

		err := json.Unmarshal([]byte(fieldValue), newMap.Addr().Interface())
		if err != nil {
			return fmt.Errorf("error unmarshaling map: %w", err)
		}

		// Assign the unmarshaled map to the field.
		field.Set(newMap)
	}
	return nil

}

// fieldNameFromJSONTag takes a JSON tag name and a target struct,
// and returns the corresponding struct field name.
func FieldNameFromJSONTag(tag string, target interface{}) (string, error) {
	val := reflect.ValueOf(target)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	// We accept only structs; if not a struct, return an error.
	if val.Kind() != reflect.Struct {
		return "", fmt.Errorf("target should be a struct or a pointer to struct")
	}

	typ := val.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		jsonTag := field.Tag.Get("json")
		if jsonTag == tag {
			return field.Name, nil
		}
	}

	return "", fmt.Errorf("no field with json tag '%s' found", tag)
}

func GetJsonKey(model interface{}, fieldName string) (string, error) {
	v := reflect.TypeOf(model)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	if v.Kind() != reflect.Struct {
		return "", fmt.Errorf("expected a struct as the model")
	}

	field, found := v.FieldByName(fieldName)
	if !found {
		return "", fmt.Errorf("field '%s' not found in the model", fieldName)
	}

	jsonTag := field.Tag.Get("json")
	if jsonTag == "" {
		return "", fmt.Errorf("no json tag found for field '%s'", fieldName)
	}

	return jsonTag, nil
}

func StripDoubleQuotes(s string) string {
	return strings.ReplaceAll(s, "\"", "")
}

func ReverseSlice(s []string) []string {
	newSlice := make([]string, len(s)) // Create a new slice with the same length as the input slice
	copy(newSlice, s)                  // Copy elements from the input slice to the new slice

	// Reverse the elements of the new slice
	for i, j := 0, len(newSlice)-1; i < j; i, j = i+1, j-1 {
		newSlice[i], newSlice[j] = newSlice[j], newSlice[i]
	}

	return newSlice // Return the new slice
}

func WeekdayFromTimestampInTimezone(timestamp int64, timezone string) (int64, error) {
	t := time.Unix(timestamp, 0)

	if strings.ToUpper(timezone) != "UTC" {
		loc, err := time.LoadLocation(timezone)
		if err != nil {
			return 0, err
		}

		t = t.In(loc)
	} else {
		t = t.UTC()
	}

	weekday := int(t.Weekday())
	return int64(weekday) + 1, nil
}

func RandomBetween(start int64, end int64) int64 {
	rand.Seed(time.Now().UnixNano())
	randUniform := rand.Int63n(end - start + 1)
	if randUniform < 0 {
		if start > 0 {
			randUniform = start
		} else {
			randUniform = 0
		}
	}
	return randUniform + start
}

func TodayMidnightTimestamp() int64 {

	today := time.Now().UTC()
	todayMidnight := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	return todayMidnight.Unix()

}

func GetTimeAtHourMinuteForTimezone(hour int64, minute int64, timezone string) (time.Time, error) {
	location, err := time.LoadLocation(timezone)
	if err != nil {
		return time.Time{}, err
	}

	currentTime := time.Now().In(location)
	// Construct a new time with specified hour and minute, keeping the original year, month, and day
	newTime := time.Date(currentTime.Year(), currentTime.Month(), currentTime.Day(),
		int(hour), int(minute), 0, 0, location)

	return newTime, nil
}

// CalculateMinutesOffset takes two integers in the format of hour*100 + minute
// and returns the total minute offset between them.
func CalculateMinutesOffset(start, end int) int {
	startHour := start / 100
	startMinute := start % 100
	endHour := end / 100
	endMinute := end % 100

	// Convert hours to minutes and add the minutes part to get total minutes
	totalStartMinutes := startHour*60 + startMinute
	totalEndMinutes := endHour*60 + endMinute

	// Calculate the difference in minutes
	minutesOffset := totalEndMinutes - totalStartMinutes

	return max(0, minutesOffset) // cant be negative
}

// AddMinutesToTime takes a start time in the format hour*100 + minute and an offset in minutes,
// and returns the new hour and minute.
func AddMinutesToTime(start int, minutesOffset int) (int64, int64) {
	startHour := max(0, start/100)        // cant be negative
	startMinute := max(0, start%100)      // cant be negative
	minutesOffset = max(0, minutesOffset) // cant be negative

	// Convert start time to minutes
	totalStartMinutes := startHour*60 + startMinute

	// Calculate new total minutes
	newTotalMinutes := totalStartMinutes + minutesOffset

	// To handle wrapping over midnight correctly,
	// we take the result modulo 1440, which is the number of minutes in a day
	newTotalMinutes = (newTotalMinutes % 1440)

	// Calculate the new hour and minute
	newHour := newTotalMinutes / 60
	newMinute := newTotalMinutes % 60

	return int64(newHour), int64(newMinute)
}

func GetLastestCloudRunRevisionName() string {

	cmdCommand := "gcloud run revisions list --service=moneymanager-1224 --region=us-central1 --format='value(metadata.name)' --limit=1"

	cmd := exec.Command("bash", "-c", cmdCommand)
	stdout, err1 := cmd.Output()

	if err1 != nil {
		fmt.Println(err1.Error())
		return err1.Error()
	}

	// Print the output
	return string(stdout)
}

func StringToInt64(str string) (int64, error) {
	return strconv.ParseInt(str, 10, 64)
}

func GetWeekdayAndDate(timezone string) (int, string) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		log.Error(err)
		return 0, ""
	}

	t := time.Now().In(loc)
	weekday := int(t.Weekday()) // 0-6
	weekday = weekday + 1       // 1-7
	date := t.Format("2006-01-02")

	return weekday, date
}

/*
*
date: 2024-12-31
hour: 14
minute: 30
timezone: Asia/Kolkata
return: 1704159000000  (epoch time in milliseconds)
*/
func GetEpochTimeInMillisecondsForTimezone(date string, hour int64, minute int64, timezone string) (int64, error) {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		log.Error(err)
		return 0, err
	}

	t, err := time.ParseInLocation("2006-01-02 15:04", date+" "+fmt.Sprintf("%02d:%02d", hour, minute), loc)
	if err != nil {
		log.Error(err)
		return 0, err
	}
	return t.Unix() * 1000, nil
}

/*
*
ex. 800/ 1200/ 1630 etc
return 8, 00/ 12, 00/ 16, 30
*/
func GetHourAndMinutesFromHumanTime(inp int64) (int64, int64) {
	hour := inp / 100
	minute := inp % 100
	return hour, minute
}

func GetRandomTimeBetweenTwoEpochTimes(start int64, end int64) int64 {
	var result int64
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("Recovered in GetRandomTimeBetweenTwoEpochTimes: %v", r)
			// Return start as a default value or any other appropriate value
			result = start
		}
	}()

	if start > end || start == end {
		return start
	}
	rand.Seed(time.Now().UnixNano())
	result = rand.Int63n(end-start) + start
	return result
}

/*
*
epochTime: 1718600400000
timezone: Asia/Kolkata
return: 2024-12-31 14:30
*/
func GetHumanDateTimeFromEpochTime(epochTime int64, timezone string) string {
	loc, err := time.LoadLocation(timezone)
	if err != nil {
		return ""
	}

	t := time.Unix(epochTime/1000, 0).In(loc)
	return t.Format("2006-01-02 15:04")
}

func GetDateInYYYY_MM_DD() string {
	return time.Now().Format("2006-01-02")
}

func Filter(ss []string, test func(string) bool) (ret []string) {
	for _, s := range ss {
		if test(s) {
			ret = append(ret, s)
		}
	}
	return
}

func GetRuneSubstring(s string, n int) string {
	if n <= 0 {
		return ""
	}

	runes := []rune(s)
	if len(runes) <= n {
		return s
	}

	return string(runes[:n])
}

// CleanInvalidUTF8 removes or replaces invalid UTF-8 sequences in a string
func CleanInvalidUTF8(s string) (string, bool) {
	// If valid, return original string
	if utf8.ValidString(s) {
		return s, false
	}

	buf := make([]rune, 0, len(s))
	stringChanged := false

	for i := 0; i < len(s); {
		r, size := utf8.DecodeLastRuneInString(s[i:])

		if r == utf8.RuneError {
			buf = append(buf, '�')
			stringChanged = true
		} else {
			buf = append(buf, r)
		}
		i += size
	}

	return string(buf), stringChanged
}

// remove given string from list of strings if contains
func RemoveFromStringArray(arr []string, str string) []string {
	for i, v := range arr {
		if v == str {
			return append(arr[:i], arr[i+1:]...)
		}
	}
	return arr
}

func ConvertToUtcMillis(givenDate string) (int64, bool) {
	givenTime, err := time.Parse(time.RFC3339, givenDate)
	if err != nil {
		return 0, false
	}
	ms := givenTime.UnixMilli()
	return ms, true
}
