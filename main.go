package main

//This my backend API setup (Rizve)

import (
	"ecommerce/routing"
)

// The Main controller Of this Code
func main() {

	routing.Serve()
}

//Raf -> {

// next getPtoduct closure create kore.
// func corsMiddleware(next http.Handler) http.Handler {

// 	handleCors := func(w http.ResponseWriter, r *http.Request) {
// 		w.Header().Set("Access-Control-Allow-Origin", "*")
// 		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
// 		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Habib")
// 		w.Header().Set("Content-Type", "application/json")

// 		next.ServeHTTP(w, r)
// 	}

// 	handler := http.HandlerFunc(handleCors)
// 	return handler

// }
