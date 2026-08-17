package main

import (
	"fmt"
	"net/http"
)

/*


go run http-servers.go
    -> do i need to compile this first ? go run creates a temp executable file with is abstracted so no and yes

curl localhost:8090/hello or

curl.exe http://localhost:8090/hello
curl.exe http://localhost:8090/blah
curl.exe http://localhost:8090/by
*/

func hello(w http.ResponseWriter, req *http.Request) { // Defines the function that handles requests to /hello.
	fmt.Fprintf(w, "hello\n") // writes hello to the http responce body
}
func blah(w http.ResponseWriter, req *http.Request) { // Defines the function that handles requests to /hello.
	fmt.Fprintf(w, "blah\n") // writes hello to the http responce body
}
func by(w http.ResponseWriter, req *http.Request) { // Defines the function that handles requests to /hello.
	fmt.Fprintf(w, "by\n") // writes hello to the http responce body
}

func headers(w http.ResponseWriter, req *http.Request) { // Defines the function that handles requests to /headers.

	for name, headers := range req.Header { // loop through every httpp header sent by client
		for _, h := range headers { // loops though every value sent
			fmt.Fprintf(w, "%v: %v\n", name, h) // writes each header name and values ott the response
		}
	}
}

func main() {

	http.HandleFunc("/hello", hello) // requests  hello as handler for requests /hello
	http.HandleFunc("/blah", blah)
	http.HandleFunc("/by", by)
	http.HandleFunc("/headers", headers) // requestsl header as a handler for requests to /headers

	http.ListenAndServe(":8090", nil) // starts the http server listening pot
}
