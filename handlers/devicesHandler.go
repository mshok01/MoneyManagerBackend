package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func DevicesPing(c echo.Context) error {
	log.Debugf("DevicesPing handler called")
	response := services.DevicesPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}
