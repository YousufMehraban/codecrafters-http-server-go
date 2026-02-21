package main

import (
	"fmt"
	"net"
	"os"
	"bufio"
	"strings"
)



func main(){

	// binding to port 4221
	listener, err := net.Listen("tcp", ":4221")
	if err != nil{
		fmt.Println("Server failed to start!", err.Error)
		return
	}

	defer listener.Close()

	// creating connection and accepting request from the clients
	
	for {
		conn, err := listener.Accept()
		if err != nil{
			fmt.Println("Connection error!", err.Error)
			continue
		}

	//It handles request to every path
		go handleConnection(conn)
	}


}


func handleConnection(connection net.Conn){
	defer connection.Close()

	reader := bufio.NewReader(connection)

	requestLine, err := reader.ReadString('\n')
	if err != nil{
		return
	}

	requestParts := strings.Split(requestLine, " ")
	if len(requestParts) < 2 {
		return
	}

	method := requestParts[0]
	path := requestParts[1]


	fmt.Println("Mehtod:", method)
	fmt.Println("Path:", path)


	var userAgent string
	for {
		headerLine, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		headerLine = strings.TrimSpace(headerLine)
		if headerLine == "" {
			break
		}
		headerParts := strings.SplitN(headerLine, ":", 2)
		if len(headerParts) == 2 {
			headerName := strings.TrimSpace(headerParts[0])
			headerValue := strings.TrimSpace(headerParts[1])
			if strings.EqualFold(headerName, "User-Agent") {
				userAgent = headerValue
			}
		}
	}

	// defineing "/" or main route
	if path == "/"{
		handleResponse(connection, "200 OK", "text/plain", "Hello, World!")
	} else if path == "/index.html"{
		htmlData, err := os.ReadFile("index.html")
		if err != nil{
			handleResponse(connection, "404 Page Not Found", "text/plain", "File not found")
			return
		}
		handleResponse(connection, "200 OK", "text/plain", string(htmlData))
	} else if len(path) > 6 && path[:6] == "/echo/"{
		handleResponse(connection, "200 OK", "text/plain", path[6:])
	} else if path == "/user-agent"{
		handleResponse(connection, "200 OK", "text/plain", userAgent)
	} else{
		handleResponse(connection, "404 Not Found", "text/plain", "Page Not Found")
	}

}


func handleResponse(connection net.Conn, status string, contentType string, body string){
	response := fmt.Sprintf("HTTP/1.1 %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n%s", status, contentType, len(body), body)

	connection.Write([]byte(response))
}



