package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
)

const BUFSIZE = 1024		// 1 kB
type any = interface{}




func main() {

	// Acquire valid paramaters for sending request to server
    	hostname, nport, cmd, filename := ResolveArgs(os.Args)

	// Stage 1: Negotiation stage
	// Communicate request through a UDP connection to set addr
	tcpInterface,rport := Negotiate(hostname, nport, cmd, filename)
	fmt.Println("RPORT=", rport)
	if tcpInterface != nil {
		tcpInterface.(*net.TCPListener).Close()
	}

	// Stage 2: Transaction Stage
}




func ResolveArgs(args []string) (string,string,string,string) {

	// Resolve command line args
	if len(args) != 5 {
		log.Fatal("usage: <client_script> <server_address> <n_port> <command> <filename>\n")
	}

	if string(args[2][0]) != ":" || len(args[2]) > 6 {
		log.Fatal("arg 2: expected <n_port> with format ':#####'\n")
	}

	cmd := strings.ToUpper(args[3])
	if cmd != "GET" && cmd != "PUT" {
		log.Fatal("arg 3: expected <command> with either 'GET' or 'PUT'\n")
	}

	return args[1], args[2], cmd, args[4]
}




func Negotiate(hostname, nport, cmd, filename string) (any,string) {

	var req, rport string
	var tcpInterface any

	// Resolve server address
	serverAddr, err := net.ResolveUDPAddr("udp", hostname+nport)
	if err != nil {
		log.Fatal(err)
	}

	// Initialize a connection with the server
	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	// Prepare request message
	req = cmd + " " + filename
	if cmd == "GET" {
		// For GET requests, reserve TCP listener connection beforehand
		// (hand-over-hand locking, but with sockets as resource?)
		tcpInterface, rport = ReserveListener()
		req = req + " " + rport
	}
	req = req + "\r\n"

	// Send off request
	_, err = conn.Write([]byte(req))
	if err != nil {
		log.Fatal(err)
	}

	// Await and read response
	// If applicable, extract server's recieve port, <r_port>

	return tcpInterface,rport
}




func ReserveListener() (*net.TCPListener, string) {

	// Resolve transaction address on client side
	// Port :0 automatically fetches free port on this host
	tcpAddr, err := net.ResolveTCPAddr("tcp", ":0")
	if err != nil {
		log.Fatal(err)
	}

	// Start listening for TCP connections
	listener, err := net.ListenTCP("tcp", tcpAddr)
	if err != nil {
		log.Fatal(err)
	}

	// Extract chosen port number
	rport := ":"+strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	fmt.Println("Port find test:", rport)

	return listener,rport
}
