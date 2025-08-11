package handlers

import (
	"ecommerce/database"
	"ecommerce/util"
	"net/http"
)

func GetProducts(w http.ResponseWriter, r *http.Request) { //w= response writer, r = Request (GET & OPTIONS)
	util.SendData(w, database.ProductList, 200) // (Data) (GET)jodi get hoy productList Return kore disi browser e
}
