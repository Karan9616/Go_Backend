package httpx


// this file contains the reusable utilities 
// A reusable Utilities - These are Function manuallu created because u can 
// put in all the recurring code into a single function and use it again . 
// It makes the code file look good

import (
	"net/http"
	"encoding/json"
	"fmt"
)


func WriteJson(w http.ResponseWriter, status int , data any ){
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err !=nil {
		fmt.Println("failed to write Json repsonse",err)
	}

}