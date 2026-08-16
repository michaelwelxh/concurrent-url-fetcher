package main

import (
	"fmt"
	"net/http"
	"time"
)

/*
https://gobyexample.com/context

server: hello handler started
^C
server: context canceled
server: hello handler ended
*/

func hello(w http.ResponseWriter, req *http.Request) { // Defines the function that handles requests to /hello.
	ctx := req.Context()
	fmt.Println("Server: hello handler stared")
	defer fmt.Println("server: hellow handler ended ")

	select {
	case <-time.After(10 * time.Second):
		fmt.Fprintf(w, "hello\n")
	case <-ctx.Done():

		err := ctx.Err()
		fmt.Println("server:", err)
		internalError := http.StatusInternalServerError
		http.Error(w, err.Error(), internalError)
	}

}

func main() {

	http.HandleFunc("/hello", hello)  // requests  hello as handler for requests /hello
	http.ListenAndServe(":8090", nil) // starts the http server listening pot
}
