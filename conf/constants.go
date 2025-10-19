package conf

import (
	"errors"
	"time"
)

const STATUS_INACTIVE = 0
const STATUS_ACTIVE = 1
const STATUS_BLOCKED = 2

const DEFAULT_PORT = 8090

const USER_REMOVED = "3"
const USER_EXITED = "4"

var ErrNotGroupMember = errors.New("not account member")
var ErrMissingPersonId = errors.New("missing user Id")
var ErrDeviceNotBelongToPerson = errors.New("device does not belongs to request user")

const (
	IOS string = "iOS"
)

const MAX_LENGTH = 256

const (
	TABLE_ACCOUNTS       = "accounts"
	TABLE_DEVICES        = "devices"
	TABLE_INVITES        = "invites"
	TABLE_USERS          = "users"
	TABLE_CATEGORIES     = "categories"
	TABLE_TRANSACTIONS   = "transactions"
	TABLE_PAYMENTSOURCES = "paymentSources"
)

const (
	INVALID_TOKEN = "invalid_token"
)
const (
	NodeIdKey                      = "NodeId"
	LastActiveKey                  = "LastActive"
	TimeZoneKey                    = "Timezone"
	TimeZoneOffsetKey              = "TimeZoneOffset"
	FirebaseCloudMessagingTokenKey = "FirebaseCloudMessagingTokenKey"
	DeviceTypeKey                  = "DeviceTypeKey"
	DeviceOsKey                    = "DeviceOsKey"
)

const (
	DEVICE_TYPE_IOS         = "iOS"
	DEVICE_TYPE_IPAD        = "iPadOS"
	DEVICE_TYPE_ANDROID     = "android"
	DEVICE_PLATFORM_IOS     = "iOS"
	DEVICE_PLATFORM_ANDROID = "android"
)

const (
	MEMBER_JOINED_ACTION  = "joined"
	MEMBER_REMOVED_ACTION = "removed"
	MEMBER_EXITED_ACTION  = "exited"
)

const (
	DEFAULT_SHOW_NOTIFICATION = true
	MUTE_NOTIFICATION         = false
	SHOULD_SHOW_NOTIFICATION  = "1"
)

const (
	CLIENT_TYPE_IOS_EXTENSION     = 0
	CLIENT_TYPE_ANDROID_EXTENSION = 1
)

const (
	NON_EXISTED = 0
	EXISTED     = 1
)

const (
	DEFAULT_TIMEZONE = "UTC"
)

const (
	PROCESS_MEDIA_INSERT = "insert"
	PROCESS_MEDIA_UPDATE = "update"
	PROCESS_MEDIA_DELETE = "delete"
	PROCESS_MEDIA_RESIZE = "resize"
)

const (
	PLATFORM_MOBILE  = "mobile"
	PLATFORM_DESKTOP = "desktop"
	PLATFORM_TAB     = "tab"
	PLATFORM_OTHERS  = "others"
)

const (
	NOTIFICATION_STATUS_FAILED = -1
	NOTIFICATION_STATUS_SENT   = 0
	NOTIFICATION_STATUS_ACTED  = 1
	NOTIFICATION_DELIVERED     = 3
)

const (
	NOTIFICATION_PENDING_PREFIX = "notification:pending:"
	NOTIFICATION_TTL            = 24 * time.Hour
	BATCH_SIZE                  = 100
)

const API_KEY = "API_ACCESS_CODE"
