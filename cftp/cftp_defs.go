package cftp

import (
	"net"
)


// 
// This file contains all types and definitions required in the cftp package.
// The following are defined in the file:
// 
// Constants:
// 	BUFSIZE
// 	res200
// 	res404
// 
// Maps:
// 	var REQUESTS map[string][]string
// 
// Types:
// 	type Responder
// 
// Structs:
// 	type clientCFTP struct
// 	type serverCFTP struct
// 




const (
	// Generic constants
	BUFSIZE = 1024

	// Acknowledgement responses for GET requests
	res200 = "200 OK\r\n"
	res404 = "404 Not Found\r\n"
	res500 = "500 Internal Server Error\r\n"
)


// All currently defined requests, mapped between command and format tokens
var REQUESTS = map[string][]string{
	"GET": []string{"GET", "<filename>", "<rport>"},
	"PUT": []string{"PUT", "<filename>"},
}


// Specific lambda type definitions
type Responder = func(string) error


// Type definitions
type ServerCFTP struct {
	Conn *net.UDPConn
	RootDir string
}

type ClientCFTP struct {
	Conn *net.UDPConn
}

