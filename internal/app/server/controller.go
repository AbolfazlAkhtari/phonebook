package server

import (
	"github.com/labstack/echo/v4"
	"gorm.io/gorm"
	"net/http"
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

	g.POST("/", create)
	g.GET("/", list)
	g.DELETE("/:id", destroy)
}

func create(c echo.Context) error {
	return c.JSON(http.StatusCreated, nil)
}

func list(c echo.Context) error {
	return c.JSON(http.StatusOK, nil)

}

func destroy(c echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}
