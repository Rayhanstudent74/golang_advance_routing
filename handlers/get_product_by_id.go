package handlers

import (
	"ecommerce/database"
	"ecommerce/util"
	"log"
	"net/http"
	"strconv"
)

func GetProductByID(w http.ResponseWriter, r *http.Request) {
	productID := r.PathValue("productId")

	pId, err := strconv.Atoi(productID)
	if err != nil { //jodi error hoy
		http.Error(w, "Please give me a valid product id sir", 400)
		return
	}

	for _, product := range database.ProductList {
		if product.ID == pId {
			util.SendData(w, product, 200)
			log.Println(product)
			return
		}
	}

	util.SendData(w, "Data pai nai", 404)

}

// jodi prottekta product er list log dekhte chai ->

// //for idx, product := range database.ProductList {
// 		log.Println(idx, product)
// 		log.Println("product-id", id)
// 	}

// 	util.SendData(w, id, 200)
