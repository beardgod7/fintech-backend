package main

import (
	"goApp/internals/app"
	"log"

	_ "goApp/docs" // Import generated docs
)

// @title           Go App API
// @version         1.0
// @description     A simple Go API with authentication
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.

func main() {
	a := app.NewApp()

	if err := a.Run(); err != nil {
		log.Fatal(err)
	}
}
