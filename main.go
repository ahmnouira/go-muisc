package main

import (
	"go-music/routes"
	"log"
)

func main() {
	log.Println("Main log....")
	log.Fatal(routes.RunAPI("127.0.0.1:8000"))
}
