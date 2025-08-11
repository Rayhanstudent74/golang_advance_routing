package routing

import (
	"ecommerce/global_router"
	"ecommerce/handlers"
	"fmt"
	"net/http"
)

func Serve() {
	mux := http.NewServeMux() //router banalam

	// GET /products REST API
	// POST /createproducts REST API
	//
	mux.Handle("GET /products", http.HandlerFunc(handlers.GetProducts))    //route
	mux.Handle("POST /products", http.HandlerFunc(handlers.CreateProduct)) //route
	mux.Handle("GET /products/{productId}", http.HandlerFunc(handlers.GetProductByID))
	fmt.Println("Server running in : 8080") //server run korar age print kere dilam

	globalRouter := global_router.GlobalRouter(mux) //preflight request handle korte pare

	err := http.ListenAndServe(":8080", globalRouter) //Faled to start the server
	if err != nil {
		fmt.Println("Error starting the server", err)
	}
	//ekhon amar prottekta product ghure ghure dekte hobe je product id ta ache kina.

}
