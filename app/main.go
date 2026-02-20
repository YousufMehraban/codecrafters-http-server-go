// package main

// import (
// 	"fmt"
// 	"net"
// 	"os"
// )

// // Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
// var _ = net.Listen
// var _ = os.Exit

// func main() {
// 	// You can use print statements as follows for debugging, they'll be visible when running tests.
// 	fmt.Println("Logs from your program will appear here!")

// 	// TODO: Uncomment the code below to pass the first stage
// 	//
// 	l, err := net.Listen("tcp", "0.0.0.0:4221")
// 	    if err != nil {
// 	 	fmt.Println("Failed to bind to port 4221")
// 	 	os.Exit(1)
// 	 }
	
// 	 defer l.Close()

// 	 conn, err := l.Accept()
// 	 if err != nil {
// 	 	fmt.Println("Error accepting connection: ", err.Error())
// 	 	os.Exit(1)
// 	 }

// 	 defer conn.Close()

// 	 _, err = conn.Write([]byte("HTTP/1.1 200 OK\r\n\r\n"))
// 	 if err != nil {
// 		fmt.Println("Error writing response: ", err.Error())
// 		os.Exit(1)
// 	 }
// }



package main

import (
	"fmt"
	"net/http"

)

fund mainPage(w http.ResponseWriter, r *http.Request){
	http.ServeFile(w, "index.html")
}


func main(){

	http.HandleFunc("/", mainPage)

	fmt.Println("Server is running on port 4221")
	err := http.ListenAndServe(":4221", nil)
	if err != nil{
		http.Error("Server failed to start", err.Error)
	}

}