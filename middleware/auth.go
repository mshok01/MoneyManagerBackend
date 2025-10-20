package auth

import (
	"context"
	"errors"
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/conf"
	log "github.com/sirupsen/logrus"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
)

var client *auth.Client

func Initialize(app *firebase.App) error {

	ctx := context.Background()

	cli, err := app.Auth(ctx)
	if err != nil {
		log.Error(err)
		return err
	}

	client = cli

	return nil
}

func IsValidToken(idToken string) bool {
	ctx := context.Background()
	// verify token
	_, err := client.VerifyIDToken(ctx, idToken)
	if err != nil {
		log.Error(err)
		return false
	}
	return true
}

func SetPersonIdClaim(idToken string, userId string) (string, error) {

	ctx := context.Background()
	// verify token
	sToken, err := client.VerifyIDToken(ctx, idToken)
	if err != nil {
		log.Error(err)
		return "", err
	}

	// sToken
	if _, userId := sToken.Claims["userId"]; userId {
		return "", errors.New("user already has a userId claim")
	}

	uid := sToken.UID

	claimsMap := map[string]interface{}{
		"userId": userId,
	}

	err = client.SetCustomUserClaims(ctx, uid, claimsMap)
	if err != nil {
		log.Error(err)
		return "", err
	}

	customToken, err := client.CustomToken(ctx, uid)
	if err != nil {
		log.Error(err)
		return "", err
	}

	return customToken, nil
}

// / Parses the idToken and:
// / - If it is valid and contains a userId claim, it returns userId, nil
// / - Otherwise, it return nil, error
func VerifyIdToken(idToken string) (string, error) {
	log.Infof("Verifying id token: %s", idToken)
	ctx := context.Background()
	sToken, err := client.VerifyIDToken(ctx, idToken)
	if err != nil {
		log.Error(err)
		return "", err
	}

	// sToken
	if _, hasUserId := sToken.Claims["userId"]; hasUserId {
		uid := sToken.Claims["userId"].(string)

		return uid, nil
	}
	return "", errors.New("user does not have userId claim")

}

func GetUID(idToken string) (string, error) {

	ctx := context.Background()
	// verify token
	sToken, err := client.VerifyIDToken(ctx, idToken)
	if err != nil {
		log.Error(err)
		return "", err
	}

	if _, hasUserID := sToken.Claims["user_id"]; hasUserID {
		user_id := sToken.Claims["user_id"].(string)

		return user_id, nil
	}

	return "", errors.New("user_id not found")
}

func DeleteUser(uid string) error {
	ctx := context.Background()

	err := client.DeleteUser(ctx, uid)
	if err != nil {
		log.Fatalf("error deleting user: %v\n", err)
		return err
	}
	log.Infof("Successfully deleted user: %s\n", uid)
	return nil
}

func JWTAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Extract Bearer token from Authorization header
		authHeader := c.Request().Header.Get("Authorization")
		if authHeader == "" {
			log.Warnf("Missing Authorization header")
			return echo.NewHTTPError(http.StatusUnauthorized, "Missing Authorization header")
		}

		// Parse Bearer token
		const bearerScheme = "Bearer "
		if len(authHeader) < len(bearerScheme) || authHeader[:len(bearerScheme)] != bearerScheme {
			log.Warnf("Invalid Authorization header format")
			return echo.NewHTTPError(http.StatusUnauthorized, "Invalid Authorization header format")
		}

		token := authHeader[len(bearerScheme):]

		// Verify token and extract userId
		userId, err := VerifyIdToken(token)
		if err != nil {
			log.Errorf("Token verification failed: %v", err)
			return echo.NewHTTPError(http.StatusForbidden, "Invalid or expired token")
		}

		// Set userId in context
		c.Set("userId", userId)

		return next(c)
	}
}

func APIKeyAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		// Check API key from header
		apiKey := c.Request().Header.Get("X-API-Key")
		if apiKey == "" {
			// If not in header, check query parameter
			apiKey = c.QueryParam("api_key")
		}

		if apiKey == "" {
			return echo.NewHTTPError(http.StatusUnauthorized, "Missing API key")
		}

		accessCode := os.Getenv(conf.API_KEY)
		if apiKey != accessCode {
			return echo.NewHTTPError(http.StatusUnauthorized, "Invalid API key")
		}

		return next(c)
	}
}

func GetUserInfo(uuid string) (*auth.UserRecord, error) {
	ctx := context.Background()
	user, err := client.GetUser(ctx, uuid)
	if err != nil {
		log.Error(err)
		return nil, err
	}
	return user, nil
}
