package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func PaymentSourcesPing(c echo.Context) error {
	log.Debugf("PaymentSourcesPing handler called")
	response := services.PaymentSourcesPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}
