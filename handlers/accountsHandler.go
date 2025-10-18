package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func AccountsPing(c echo.Context) error {
	log.Debugf("AccountsPing handler called")
	response := services.AccountsPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}
