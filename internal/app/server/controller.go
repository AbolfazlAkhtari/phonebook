package server

import (
	"errors"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
	"phonebook/pkg/httpreq"
	"phonebook/pkg/httpres"
)

type Controller struct {
	db      *gorm.DB
	service Service
	router  *echo.Echo
}

func NewController(db *gorm.DB, router *echo.Echo) Controller {
	return Controller{
		db:      db,
		service: NewService(db),
		router:  router,
	}
}

func (c Controller) InitRoutes() {
	g := c.router.Group("/phonebook")

	g.POST("/", c.create)
	g.GET("/", c.list)
	g.DELETE("/:id", c.destroy)
}

func (c Controller) create(e echo.Context) error {
	input := httpreq.ParseAndValidateInput[StorePhonebook](e.Response(), e.Request())
	if input == nil {
		return nil
	}

	phonebook, err := c.service.create(e.Request().Context(), *input)
	if err != nil {
		msg := err.Error()
		status := http.StatusBadRequest
		if errors.Is(err, PhoneNumberExistsErr) {
			status = http.StatusConflict
		}

		httpres.SendResponse(e.Response(), status, nil, &msg)
	}

	return e.JSON(http.StatusCreated, phonebook)
}

func (c Controller) list(e echo.Context) error {
	return e.JSON(http.StatusOK, nil)

}

func (c Controller) destroy(e echo.Context) error {
	return e.NoContent(http.StatusNoContent)
}
