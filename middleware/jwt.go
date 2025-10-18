package auth

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/moneymanager/moneymanager-backend/utils"
	log "github.com/sirupsen/logrus"

	"github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo/v4"
)

const JWT_EXPIRY_HOURS = 12 * 30 * 24

type (
	JWTConfig struct {
		Skipper    Skipper
		SigningKey interface{}
	}
	Skipper      func(c echo.Context) bool
	jwtExtractor func(echo.Context) (string, error)
)

var (
	ErrJWTMissing = echo.NewHTTPError(http.StatusUnauthorized, "missing or malformed jwt")
	ErrJWTInvalid = echo.NewHTTPError(http.StatusForbidden, "invalid or expired jwt")
)

/*
	Creates JWT token with given id

token will expire after 7 days
*/
func CreateToken(ID string, deviceId string) (string, error) {
	var err error
	//Creating Access Token
	// os.Setenv("ACCESS_SECRET", "jdnfksdmfksd") //this should be in an env file
	atClaims := jwt.MapClaims{}
	atClaims["authorized"] = true
	atClaims["pid"] = ID
	atClaims["did"] = deviceId
	// 7 days expiration time
	atClaims["exp"] = time.Now().Add(time.Hour * JWT_EXPIRY_HOURS).Unix()
	at := jwt.NewWithClaims(jwt.SigningMethodHS256, atClaims)
	// token, err := at.SignedString([]byte(os.Getenv("ACCESS_SECRET")))
	token, err := at.SignedString([]byte("secret"))
	if err != nil {
		log.Errorf("Error creating token: %v", err)
		return "", err
	}

	return token, nil
}

/* Verify given JWT
 */
func VerifyToken(r *http.Request) (*jwt.Token, error) {
	tokenString := ExtractToken(r)

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		//Make sure that the token method conform to "SigningMethodHMAC"
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		//    return []byte(os.Getenv("ACCESS_SECRET")), nil
		return []byte("secret"), nil
	})
	if err != nil {
		return nil, err
	}
	return token, nil
}

/* Extract JWT from request
 */
func ExtractToken(r *http.Request) string {
	bearToken := r.Header.Get("Authorization")
	//normally Authorization the_token_xxx
	strArr := strings.Split(bearToken, " ")
	if len(strArr) == 2 {
		return strArr[1]
	}
	return ""
}

/* Check if token still valid
 */
func TokenValid(r *http.Request) error {
	token, err := VerifyToken(r)
	if err != nil {
		return err
	}
	if _, ok := token.Claims.(jwt.Claims); !ok && !token.Valid {
		return err
	}
	return nil
}

func GetIdFromToken(r *http.Request) (uint64, error) {
	token, err := VerifyToken(r)
	if err != nil {
		return 0, err
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	id := uint64(claims["pid"].(float64))
	if ok {
		return id, err
	}

	return 0, err
}

func ValidateAuthToken(c echo.Context) echo.MiddlewareFunc {
	return JWTWithConfig(
		JWTConfig{
			Skipper: func(c echo.Context) bool {
				if c.Request().Method == "GET" {
					return true
				} else if c.Path() == "/users" || c.Path() == "/users/create" {
					return true
				}
				return false
			},
			SigningKey: "secret",
		},
	)
}

// jwtFromHeader returns a `jwtExtractor` that extracts token from the request header.
func jwtFromHeader(header string, authScheme string) jwtExtractor {
	return func(c echo.Context) (string, error) {
		auth := c.Request().Header.Get(header)
		l := len(authScheme)
		if len(auth) > l+1 && auth[:l] == authScheme {
			return auth[l+1:], nil
		}
		return "", ErrJWTMissing
	}
}

/*
	Process JWT

if skipper returns true, skip JTW parsing
throw error if parsing throws errors(invalid jwt or expired)
return profile_id if parsing succeeds
*/
func JWTWithConfig(config JWTConfig) echo.MiddlewareFunc {
	extractor := jwtFromHeader("Authorization", "Bearer")
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			auth, err := extractor(c)
			if err != nil {
				if config.Skipper != nil {
					if config.Skipper(c) {
						return next(c)
					}
				}
				log.Infof("jwt extractor failed. %v", err)
				return c.JSON(http.StatusUnauthorized, utils.NewError(err))
			}

			userId, err := VerifyIdToken(auth)
			if err != nil {
				log.Error(err)
				return c.JSON(http.StatusForbidden, utils.NewError(ErrJWTInvalid))
			}

			c.Set("userId", userId)
			// c.Set("deviceId", deviceId)
			return next(c)

			// token, err := jwt.Parse(auth, func(token *jwt.Token) (interface{}, error) {
			// 	if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			// 		return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			// 	}
			// 	return config.SigningKey, nil
			// })
			// if err != nil {
			// 	log.Info("jwt parse failed. jwt:%s, %v", auth, err)
			// 	return c.JSON(http.StatusForbidden, utils.NewError(ErrJWTInvalid))
			// }
			// if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
			// 	userID := string(claims["pid"].(string))
			// 	deviceId := string(claims["did"].(string))
			// 	c.Set("personId", userID)
			// 	c.Set("deviceId", deviceId)
			// 	return next(c)
			// }
			// log.Info("jwt invalid or missing claims. jwt:%s", auth)
			// return c.JSON(http.StatusForbidden, utils.NewError(ErrJWTInvalid))
		}
	}
}

func GetUserIdFromJWT(jwtString string) (string, error) {
	personId, err := VerifyIdToken(jwtString)

	if err != nil {
		log.Error(err)
		return "", err
	}

	return personId, nil
}
