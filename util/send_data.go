package util

import (
	"encoding/json"
	"net/http"
)

// send data shudu data send kore.
func SendData(w http.ResponseWriter, data interface{}, statusCode int) { //data interface{} -> mane hocche jekuno data she kaj korbe.
	w.WriteHeader(statusCode)
	encoder := json.NewEncoder(w)
	encoder.Encode(data)
}
