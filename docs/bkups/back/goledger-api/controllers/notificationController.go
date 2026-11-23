package controllers

import (
	"github.com/labstack/echo/v4"
	"goledger/goledger-api/helpers"
)

type NotificationController struct {
}

func (n *NotificationController) Initialize(router *echo.Group) {
	notificationHelper := helpers.NotificationHelper{}
	notificationHelper.Initialize()
	router.GET("", notificationHelper.Handler)

	go notificationHelper.BroadCast()
}
