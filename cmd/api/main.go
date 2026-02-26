package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/Tonyblaise/url-shortener/internal/handlers"
	"github.com/Tonyblaise/url-shortener/internal/store"
)

func main(){
	db := store.NewMemoryStore()
	api:= &handlers.API{Store:db}
	mux := http.NewServeMux()
	
	mux.HandleFunc("/shorten", api.HandleShorten)
	mux.HandleFunc("/", api.HandleRedirect)

	port:= ":8080"
	fmt.Printf("Server is running on http://localhost:%s\n",port)


	err:= http.ListenAndServe(port, mux)

	if err!=nil{
		log.Fatalf("Server failed to start: %v",err)
	}


}