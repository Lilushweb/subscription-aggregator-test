package http

import (
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger"

	_ "subscription-aggregator-test/docs" // регистрация Swagger spec для http-swagger
)

func swaggerHandler() http.HandlerFunc {
	return httpSwagger.WrapHandler
}
