package server

import (
	"errors"
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
	"phonebook/internal/pkg/phonebook"
	"phonebook/pkg/httpreq"
	"phonebook/pkg/httpres"
	"strconv"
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

	g.POST("", c.create)
	g.GET("", c.list)
	g.GET("/:id", c.show)
	g.PUT("", c.update)
}

func (c Controller) create(e echo.Context) error {
	input := httpreq.ParseAndValidateInput[phonebook.StorePhonebook](e.Response(), e.Request())
	if input == nil {
		return nil
	}

	contact, err := c.service.create(e.Request().Context(), *input)
	if err != nil {
		msg := err.Error()
		status := http.StatusBadRequest
		if errors.Is(err, PhoneNumberExistsErr) {
			status = http.StatusConflict
		}

		httpres.SendResponse(e.Response(), status, nil, &msg)
		return nil
	}

	httpres.SendResponse(e.Response(), http.StatusCreated, contact, nil)
	return nil
}

func (c Controller) list(e echo.Context) error {
	needle := e.Request().URL.Query().Get("needle")

	input := phonebook.ListPhonebook{Needle: needle}

	phonebooks, err := c.service.list(e.Request().Context(), input)
	if err != nil {
		msg := err.Error()
		httpres.SendResponse(e.Response(), http.StatusBadRequest, nil, &msg)
		return nil
	}

	httpres.SendResponse(e.Response(), http.StatusOK, phonebooks, nil)
	return nil
}

func (c Controller) show(e echo.Context) error {
	id := e.Param("id")
	intID, err := strconv.Atoi(id)
	if err != nil {
		msg := err.Error()
		httpres.SendResponse(e.Response(), http.StatusBadRequest, nil, &msg)
		return nil
	}

	contact, err := c.service.show(e.Request().Context(), intID)
	if err != nil {
		msg := err.Error()
		httpres.SendResponse(e.Response(), http.StatusBadRequest, nil, &msg)
		return nil
	}

	httpres.SendResponse(e.Response(), http.StatusOK, contact, nil)
	return nil
}

func (c Controller) update(e echo.Context) error {
	input := httpreq.ParseAndValidateInput[phonebook.UpdatePhonebook](e.Response(), e.Request())
	if input == nil {
		return nil
	}

	contact, err := c.service.update(e.Request().Context(), *input)
	if err != nil {
		msg := err.Error()
		httpres.SendResponse(e.Response(), http.StatusBadRequest, nil, &msg)
		return nil
	}

	httpres.SendResponse(e.Response(), http.StatusOK, contact, nil)
	return nil
}
