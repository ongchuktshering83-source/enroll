package main

import (
    "myapp/routes"
    _ "myapp/dataStore/postgres" // triggers init() – the underscore is important
)

func main() {
    routes.InitializeRoutes()
}