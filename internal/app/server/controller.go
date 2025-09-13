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
	g.PUT("/", c.update)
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
		return nil
	}

	httpres.SendResponse(e.Response(), http.StatusOK, phonebook, nil)
	return nil
}

func (c Controller) list(e echo.Context) error {
	input := httpreq.ParseAndValidateInput[ListPhonebook](e.Response(), e.Request())
	if input == nil {
		return nil
	}

	phonebooks, err := c.service.list(e.Request().Context(), *input)
	if err != nil {
		msg := err.Error()
		httpres.SendResponse(e.Response(), http.StatusBadRequest, nil, &msg)
		return nil
	}

	httpres.SendResponse(e.Response(), http.StatusOK, phonebooks, nil)
	return nil
}

func (c Controller) update(e echo.Context) error {
	input := httpreq.ParseAndValidateInput[UpdatePhonebook](e.Response(), e.Request())
	if input == nil {
		return nil
	}

	phonebook, err := c.service.update(e.Request().Context(), *input)
	if err != nil {
		msg := err.Error()
		httpres.SendResponse(e.Response(), http.StatusBadRequest, nil, &msg)
		return nil
	}

	httpres.SendResponse(e.Response(), http.StatusOK, phonebook, nil)
	return nil
}
