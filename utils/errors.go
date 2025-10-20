package utils

import (
	"errors"

	"github.com/labstack/echo/v4"
)

type Error struct {
	Errors map[string]interface{} `json:"errors"`
}

// Error implements error.
func (e Error) Error() string {
	panic("unimplemented")
}

func NewError(err error) Error {
	e := Error{}
	e.Errors = make(map[string]interface{})
	switch v := err.(type) {
	case *echo.HTTPError:
		e.Errors["body"] = v.Message
	default:
		e.Errors["body"] = v.Error()
	}
	return e
}

var ErrFirestoreNotFound = errors.New("firestore record not found")
var ErrNetworking = errors.New("error when connecting to FlaiBot") // this message is used for alert. Please update GCP alert if you change this
var ErrBadRequest = errors.New("bad request")
var ErrInternalServerError = errors.New("internal server error")

const ErrFirestoreRPCNotFoundMessageIndicator = "rpc error: code = NotFound"
const ErrFCMInvalidToken = "Error 400: The registration token is not a valid FCM registration token"
const ErrFCMTokenNotfound = "Error 404: Requested entity was not found."

// https://firebase.google.com/docs/reference/fcm/rest/v1/ErrorCode
const (
	ErrCodeFcmUnspecifiedError    = "UNSPECIFIED_ERROR"      // (No more information is available about this error.)
	ErrCodeFcmInvalidArgument     = "INVALID_ARGUMENT"       // (HTTP error code = 400) Request parameters were invalid. An extension of type google.rpc.BadRequest is returned to specify which field was invalid.
	ErrCodeFcmUnregistered        = "UNREGISTERED"           // (HTTP error code = 404) App instance was unregistered from FCM. This usually means that the token used is no longer valid and a new one must be used.
	ErrCodeFcmSenderIdMismatch    = "SENDER_ID_MISMATCH"     // (HTTP error code = 403) The authenticated sender ID is different from the sender ID for the registration token.
	ErrCodeFcmQuotaExceeded       = "QUOTA_EXCEEDED"         // (HTTP error code = 429) Sending limit exceeded for the message target. An extension of type google.rpc.QuotaFailure is returned to specify which quota was exceeded.
	ErrCodeFcmUnavailable         = "UNAVAILABLE"            // (HTTP error code = 503) The server is overloaded
	ErrCodeFcmInternal            = "INTERNAL"               // (HTTP error code = 500) An unknown internal error occurred.	The server encountered an error while trying to process the request.
	ErrCodeFcmThirdPartyAuthError = "THIRD_PARTY_AUTH_ERROR" // (HTTP error code = 401) APNs certificate or web push auth key was invalid or missing.
)

const (
	ErrEmptyDeviceId = "empty deviceId"
)

var ErrUserNotFound = errors.New("user not found")
var ErrDeviceNotFound = errors.New("device not found")
var ErrDeviceNotActive = errors.New("device is not active")
var ErrAccountNotFound = errors.New("account not found")
var ErrPermissionDeniedNotGroupMember = errors.New("permission denied. Not a account member")
var ErrDispatchPayloadTypeMismatched = errors.New("payload type must be string")
var ErrNilDataMessage = "userdata: (nil)"
var ErrInvalidInput = errors.New("invalid input")
