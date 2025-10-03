package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("/var/www/html"))
	fmt.Println("Servidor Online na Porta 9000...")
	log.Fatal(http.ListenAndServe(":9000", fs))
}
