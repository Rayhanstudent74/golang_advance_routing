package database

var ProductList []Product

// ID jodi boro hater hoy tobe public & choto hater hoy tobe private
type Product struct {
	ID          int     `json:"id"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	ImgUrl      string  `json:"imgurl"`
}

func init() {
	prod1 := Product{
		ID:          1,
		Title:       "Orange",
		Description: "Orange is delicious ,I love Orange",
		Price:       100,
		ImgUrl:      "https://www.shutterstock.com/shutterstock/photos/2053015835/display_1500/stock-photo-orange-with-sliced-and-green-leaves-isolated-on-white-background-2053015835.jpg",
	}

	prod2 := Product{
		ID:          2,
		Title:       "Apple",
		Description: "Apple  is tasty ,I love Apple",
		Price:       100,
		ImgUrl:      "https://media.istockphoto.com/id/184276818/photo/red-apple.jpg?s=612x612&w=0&k=20&c=NvO-bLsG0DJ_7Ii8SSVoKLurzjmV0Qi4eGfn6nW3l5w=",
	}

	prod3 := Product{
		ID:          3,
		Title:       "Banana",
		Description: "Banana  is healthy ,But i dont eat banana",
		Price:       100,
		ImgUrl:      "https://upload.wikimedia.org/wikipedia/commons/thumb/8/8a/Banana-Single.jpg/2324px-Banana-Single.jpg",
	}

	prod4 := Product{
		ID:          4,
		Title:       "Angur fol",
		Description: "Angur fol is good for patient , But i dont eat angur fol",
		Price:       150,
		ImgUrl:      "https://www.planetayurveda.com/pa-wp-images/grapes.jpg",
	}

	prod5 := Product{
		ID:          5,
		Title:       "Mango",
		Description: "Mango is tasty , I love to eat Mango",
		Price:       500,
		ImgUrl:      "https://media.istockphoto.com/id/980812590/photo/fresh-raw-mangoes.jpg?s=612x612&w=0&k=20&c=cMyKeUk3tv0r295jMTZiWLCZ_WAAsajJqR9cnafq7PA=",
	}

	prod6 := Product{
		ID:          6,
		Title:       "JackFruit",
		Description: "JackFruit is seosonal , I don't like so much",
		Price:       500,
		ImgUrl:      "https://t3.ftcdn.net/jpg/03/12/06/56/360_F_312065659_U2VTxKl7eLCsIpxohSbPSXf4lAQh76LS.jpg",
	}

	ProductList = append(ProductList, prod1)
	ProductList = append(ProductList, prod2)
	ProductList = append(ProductList, prod3)
	ProductList = append(ProductList, prod4)
	ProductList = append(ProductList, prod5)
	ProductList = append(ProductList, prod6)

}
