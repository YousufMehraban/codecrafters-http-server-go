package main

import (
	"fmt"
	"net"
	"os"
	"bufio"
	"strings"
	"io"
	"strconv"
	"path/filepath"
	"bytes"
	"compress/gzip"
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

	for {
		requestLine, err := reader.ReadString('\n')
		if err != nil{
			return
		}

		// removing \n from end of the path
		requestLine = strings.TrimSpace(requestLine)
		requestParts := strings.Split(requestLine, " ")
		if len(requestParts) < 3 {
			return
		}

		method := requestParts[0]
		path := requestParts[1]
		version := requestParts[2]

		fmt.Println("Mehtod:", method)
		fmt.Println("Path:", path)


		var userAgent string
		var headers = make(map[string] string)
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
				
				headers[headerName] = headerValue
				
				if strings.EqualFold(headerName, "User-Agent") {
					userAgent = headerValue
				}
			}
		}

		// defineing "/" or main route
		if path == "/"{
			handleResponse(connection, "200 OK", "text/plain", headers, "Hello, World!")
		} else if path == "/index.html"{
			htmlData, err := os.ReadFile("index.html")
			if err != nil{
				handleResponse(connection, "404 Page Not Found", "text/plain", headers, "File not found")
				return
			}
			handleResponse(connection, "200 OK", "text/plain", headers, string(htmlData))
		} else if len(path) > 6 && path[:6] == "/echo/"{
			handleResponse(connection, "200 OK", "text/plain", headers, path[6:])
		} else if path == "/user-agent"{
			handleResponse(connection, "200 OK", "text/plain", headers, userAgent)
		} else if strings.HasPrefix(path, "/files/") && len(path) > 7 {
			fileName := path[7:]

			if method == "GET"{
				handleFileRequest(connection, headers, fileName)
			}
			if method == "POST"{
				handlePostRequest(connection, reader, headers, fileName)
			}

		}else{
			handleResponse(connection, "404 Not Found", "text/plain", headers, "Page Not Found")
		}

		if shouldConnectionClose(version, headers){
			fmt.Println("Closing connection as requested.")
			return
		}
	}
}


func shouldConnectionClose(version string, headers map[string]string) bool {
	
	// checking if http/1.1 keep conn
	if version == "HTTP/1.1"{
		return headers["Connection"] == "close"
	}
	// checking if http/1.0 close conn
	if version == "HTTP/1.0" {
		return headers["Connection"] != "keep-alive"
	}
	return true
}


func handlePostRequest(connection net.Conn, reader *bufio.Reader, headers map[string]string, fileName string){
	if strings.Contains(fileName, "..") || strings.ContainsAny(fileName, "/\\"){
		handleResponse(connection, "400 Bad Reqeust", "text/plain", headers, "Invalid file name")
		return
	}

	contentLenghtString := headers["Content-Length"]
	contentLength, err := strconv.Atoi(contentLenghtString)
	if err != nil{
		handleResponse(connection, "400 Bad Request", "text/plain", headers, "Invalid Content-Length or Header")
		return
	}
	body := make([]byte, contentLength)
	_, err = io.ReadFull(reader, body)
	if err != nil{
		handleResponse(connection, "400 Bad Request", "text/plain", headers, "Failed to read body")
		return
	}

	fullPath := filepath.Join(dir, fileName)

	err = os.WriteFile(fullPath, body, 0644)
	if err != nil{
		handleResponse(connection, "500 Internal Server Error", "text/plain", headers, "Failed to save file")
		return
	}

	handleResponse(connection, "201 Created", "text/plain", headers, "File uploaded successfully")
}


func handleResponse(connection net.Conn, status string, contentType string, headers map[string]string, body string,){
	
	var responseBody []byte
	encodingHeader := ""

	acceptEncoding := headers["Accept-Encoding"]

	if strings.Contains(acceptEncoding, "gzip") && shouldCompress(contentType){
		// creating a object in memory to store compressed data
		var bufferObject bytes.Buffer
		gz := gzip.NewWriter(&bufferObject)
		_, err := gz.Write([]byte(body))
		fmt.Println("....../>>>>>>>. Error is: ", err)
		if err == nil {
			gz.Close()
			responseBody = bufferObject.Bytes()
			encodingHeader = "gzip"
		} else {
			responseBody = []byte(body)
		}
	} else {
		responseBody = []byte(body)
	}

	connectionValue := "keep-alive"
	if strings.EqualFold(headers["Connection"], "close") {
		connectionValue = "close"
	}

	response := fmt.Sprintf(
		"HTTP/1.1 %s\r\nContent-Type: %s\r\nContent-Length: %d\r\nConnection: %s\r\n", 
		status, 
		contentType, 
		len(responseBody), 
		connectionValue,
	)

	if encodingHeader != "" {
		response += fmt.Sprintf("Content-Encoding: %s\r\n", encodingHeader)
	}

	response += "\r\n"

	connection.Write([]byte(response))
	connection.Write(responseBody)
}


func shouldCompress(contentType string) bool {
	return strings.HasPrefix(contentType, "text/") || 
		contentType == "application/json"
}


func handleFileRequest(connection net.Conn, headers map[string]string, fileName string){
	if strings.Contains(fileName, "..") || strings.ContainsAny(fileName, "/\\"){
		handleResponse(connection, "400 Bad Request", "text/plain", headers, "Invalid file path")
		return
	}


	fullPath := dir + fileName
	fileData, err := os.ReadFile(fullPath) 
	if err != nil{
		handleResponse(connection, "404 Not Found", "text/plain", headers, "File not found")
		return
	}
	contentType := detectContentType(fileName)

	respondInByte(connection, "200 OK", contentType, fileData, headers)
}

func respondInByte(connection net.Conn, status string, contentType string, body []byte, headers map[string]string,){
	connectionValue := "keep-alive"
	if strings.EqualFold(headers["Connection"], "close"){
		connectionValue = "close"
	}
	header := fmt.Sprintf(
		"HTTP/1.1 %s\r\nContent-Type: %s\r\nContent-Length: %d\r\nConnection: %s\r\n\r\n", 
		status, 
		contentType,
		len(body),
		connectionValue,
	)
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

