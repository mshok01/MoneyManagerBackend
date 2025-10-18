package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/moneymanager/moneymanager-backend/services"
	log "github.com/sirupsen/logrus"
)

func CategoriesPing(c echo.Context) error {
	log.Debugf("CategoriesPing handler called")
	response := services.CategoriesPing()
	return c.JSON(http.StatusOK, map[string]string{"message": response})
}
