package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func UsersPing(c echo.Context) error {
	log.Debugf("UsersPing handler called")
	response := services.PersonsPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}
