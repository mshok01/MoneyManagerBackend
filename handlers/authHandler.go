package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	log "github.com/sirupsen/logrus"

	"github.com/moneymanager/moneymanager-backend/models"
	"github.com/moneymanager/moneymanager-backend/services"
)

type IdTokenData struct {
	Device    models.Device `json:"device"`
	AuthToken string        `json:"idToken"`
	User      models.User   `json:"user"`
}

type IdTokenDataNew struct {
	Device       models.Device `json:"device"`
	AuthToken    string        `json:"idToken"`
	PersonId     string        `json:"userId"`
	FirebaseUUID string        `json:"firebaseUUID"`
	AccessToken  string        `json:"accessToken"`
}

// SetUserId godoc
// @Summary Get detail of person
// @Tags Persons
// @Produce json
// @Success 200 {object} dto.SetUserIdResponse
// @Router /persons/createperson [get]
// @Failure 401 {object} dto.UnauthorizedResponse "missing jwt token or jwt token expired"
// @Failure 400 {object} dto.ErrordResponse "device, idToken and person are required"
// @Failure 500 {object} dto.ErrordResponse "unable to SetPersonIdClaim or unable to save device"
// func SetUserId(c echo.Context) error {
// 	log.Info("SetPersonid")

// 	row := new(IdTokenData)
// 	if err := c.Bind(row); err != nil {
// 		return err
// 	}

// 	log.Debugf("row.AuthToken: %s", row.AuthToken)
// 	log.Debugf("row.Device.Id: %s", row.Device.Id)

// 	user, customId, err := services.SetUserId(row.AuthToken, &row.Person)
// 	if err != nil {
// 		log.Error(err)
// 		return c.JSON(http.StatusInternalServerError, err)
// 	}

// 	newDevice, err := services.CreateNewDevice(row.Device, person.Id)
// 	log.Debugf("newDevice %s", newDevice.Id)
// 	if err != nil {
// 		return c.JSON(http.StatusInternalServerError, err)
// 	}

// 	return c.JSON(http.StatusCreated, map[string]interface{}{
// 		"user":     user,
// 		"device":   newDevice,
// 		"customId": customId,
// 	})
// }

// func UpdateFireIdAndCreateDevice(c echo.Context) error {
// 	log.Debugf("UpdateFireIdAndCreateDevice")

// 	row := new(IdTokenDataNew)
// 	if err := c.Bind(row); err != nil {
// 		return err
// 	}

// 	accessToken := row.AccessToken
// 	if !services.IsValidApiToken(accessToken) {
// 		return c.JSON(http.StatusUnauthorized, "Invalid access token")
// 	}

// 	log.Debugf("row.AuthToken: %s", row.AuthToken)
// 	log.Debugf("row.Device.Id: %s", row.Device.Id)

// 	user, customId, err := services.UpdateFireUUid(row.UserId, row.FirebaseUUID, row.AuthToken)
// 	if err != nil {
// 		log.Error(err)
// 		return c.JSON(http.StatusInternalServerError, err)
// 	}

// 	newDevice, err := services.CreateNewDevice(row.Device, user.Id)
// 	log.Debugf("newDevice %s", newDevice.Id)
// 	if err != nil {
// 		return c.JSON(http.StatusInternalServerError, err)
// 	}

// 	return c.JSON(http.StatusCreated, map[string]interface{}{
// 		"user":     user,
// 		"device":   newDevice,
// 		"customId": customId,
// 	})

// }

// Ping handlers for each service

func TransactionsPing(c echo.Context) error {
	log.Debugf("TransactionsPing handler called")
	response := services.TransactionsPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}
