package handlers

import (
	"micro-sayur/api-gateway/handlers/notification"
	"micro-sayur/api-gateway/handlers/order"
	"micro-sayur/api-gateway/handlers/payment"
	"micro-sayur/api-gateway/handlers/product"
	"micro-sayur/api-gateway/handlers/user"

	"github.com/labstack/echo/v4"
)

func RegisterPublicRoutes(g *echo.Group) {
	user.RegisterPublicRoutes(g)
	product.RegisterPublicRoutes(g)
}

func RegisterProtectedRoutes(g *echo.Group) {
	user.RegisterProtectedRoutes(g)
	product.RegisterProtectedRoutes(g)

	order.RegisterRoutes(g)
	payment.RegisterRoutes(g)

	notification.RegisterRoutes(g)
}

func RegisterAllRoutes(g *echo.Group, jwtMiddleware echo.MiddlewareFunc) {
	RegisterPublicRoutes(g)

	protected := g.Group("")
	protected.Use(jwtMiddleware)
	RegisterProtectedRoutes(protected)
}
