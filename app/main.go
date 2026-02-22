package main

import (
	"fmt"
	"net"
	"os"
	"bufio"
	"strings"
)

var dir string

func main(){

	// binding to port 4221
	listener, err := net.Listen("tcp", ":4221")
	if err != nil{
		fmt.Println("Server failed to start!", err.Error)
		return
	}

	defer listener.Close()

	 if len(os.Args) > 2 && os.Args[1] == "--directory" {
        dir = os.Args[2]
    }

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
	} else if strings.HasPrefix(path, "/files/") && len(path) > 7 {
		fileName := path[7:]
		handleFileRequest(connection, fileName)
	}else{
		handleResponse(connection, "404 Not Found", "text/plain", "Page Not Found")
	}

}


func handleResponse(connection net.Conn, status string, contentType string, body string){
	response := fmt.Sprintf("HTTP/1.1 %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n%s", status, contentType, len(body), body)

	connection.Write([]byte(response))
}

// const baseDirectory = "/Users/yousufmehraban/Workspace/codecrafters-http-server-go"
// // const baseDirectory = "/Users/yousufmehraban"


func handleFileRequest(connection net.Conn, fileName string){
	if strings.Contains(fileName, "..") || strings.ContainsAny(fileName, "/\\"){
		handleResponse(connection, "400 Bad Request", "text/plain", "Invalid file path")
		return
	}


	fullPath := dir + fileName
	fileData, err := os.ReadFile(fullPath) 
	if err != nil{
		fmt.Println("...........>>>>> fileData: ", fileData)
		fmt.Println("...........>>>>> full path: ", fullPath)
		handleResponse(connection, "404 Not Found", "text/plain", "File not found")
		return
	}
	contentType := detectContentType(fileName)

	respondInByte(connection, "200 OK", contentType, fileData)
}

func respondInByte(connection net.Conn, status string, contentType string, body []byte){
	header := fmt.Sprintf("HTTP/1.1 %s\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n", status, contentType, len(body),)
	connection.Write([]byte(header))
	connection.Write(body)
}

func detectContentType(fileName string) string {
	if strings.HasSuffix(fileName, ".html"){
		return "text/html"
	} else if strings.HasSuffix(fileName, ".txt"){
		return "text/plain"
	} else if strings.HasSuffix(fileName, ".json"){
		return "application/json"
	} else if strings.HasSuffix(fileName, ".jpg") || strings.HasSuffix(fileName, ".jpeg"){
		return "image/jpeg"
	} else if strings.HasSuffix(fileName, ".png"){
		return "image/png"
	} else {
		return "application/octet-stream"
	}
}

