package main

import "aft/backend/internal/transport/rest"

func main() {
	restApi := rest.New()
	restApi.Listen(":8888")
}
