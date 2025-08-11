package handlers

import (
	"ecommerce/database"
	"ecommerce/util"
	"encoding/json"
	"fmt"
	"net/http"
)

func CreateProduct(w http.ResponseWriter, r *http.Request) { //POST & OPTIONS
	var newProduct database.Product
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&newProduct)
	if err != nil {
		fmt.Println(err)
		fmt.Println(w, "Plz give me the json", 400)
		return //return na korle niche chole jabe, valid json kina check korte parbe na
	}

	newProduct.ID = len(database.ProductList) + 1 //(Product er ID dilam)

	database.ProductList = append(database.ProductList, newProduct) //(Product take amra productlist e rakhlam , store korlam)

	util.SendData(w, database.ProductList, 201) //(j database take ami banaisi setare ami send kore dilam)
}
