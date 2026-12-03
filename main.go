package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"uuid"
	"encoding/json"
)

type server struct {
	addr string
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	//Get Users

	if r.Method == "GET" && r.URL.Path == "/users" {

		w.WriteHeader(http.StatusOK) //200 status code
		usersList := []User{}
		for _, user := range users {
		    usersList = append(usersList,user)
			
		}
		json.NewEncoder(w).Encode(usersList)
		return

	}

	//Post Users

	if r.Method == "POST" && r.URL.Path == "/users" {

		body, err := io.ReadAll(r.Body)
		if err != nil {
			log.Println(err)
			return
		}

		if string(body) == "" {
			http.Error(w, "The User name canot be empty!!!", http.StatusBadRequest)
			return
		}
		newID := uuid.New().String()
		

		newUser := User{
			ID:   newID,
			Name: string(body),
		}
        fmt.Println("hey the New User is--> ", newUser.ID ,newUser.Name)
		users[newID] = newUser

		w.WriteHeader(http.StatusCreated) // 201
		fmt.Fprintln(w, "User Created")
		return
	}

	//Get User by ID  /user/:id

	if r.Method == "GET"  {
		
		parts := strings.Split(r.URL.Path,"/")

        //  /users/42 -> ["","users","42"]
		if len(parts) == 3 && parts[1] == "users"{
			id := parts[2]

			user,exists := users[id]
			if !exists {
				http.Error(w,"user not found",http.StatusNotFound)
				return
			}
			
			json.NewEncoder(w).Encode(user)
			return 
		}
		
	}
	http.Error(w, "You are trying to accesss a Route that doesnot exist", http.StatusNotFound)

}

func main() {
	srv := &server{addr: ":8080"}

	log.Println("Server is Running")

	// ListenAndServe starts the server with the address and HTTP handler.
	if err := http.ListenAndServe(srv.addr, srv); err != nil {
		log.Fatal(err)
	}
}
