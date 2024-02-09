package main

import (
	// "bufio"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

const localhost = "127.0.0.1"
const rootPort = ":8192"
const udpBuf = 512	// 512 B
const tcpBuf = 8192	// 8 kB




func main() {

	// Acquire valid paramaters for sending request to server
    	hostname, nport, cmd, filename := ResolveArgs(os.Args)

	// Stage 1: Negotiation stage
	// Communicate request through a UDP connection to set addr
	rport := Negotiate(hostname, nport, cmd, filename)
	fmt.Println("RPORT=", rport)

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




func Negotiate(hostname, nport, cmd, filename string) string {

	// Resolve all addresses
	serverAddr, err := net.ResolveUDPAddr("udp", hostname+nport)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("SERVER_ADDR:", serverAddr)

	// Connect to server, acquiring a connection handle
	conn, err := net.DialUDP("udp", nil, serverAddr)
	if err != nil {
		log.Fatal(err)
	}

	// defer conn.Close()

	// Prepare request message
	req := cmd + " " + filename
	if cmd == "GET" {
		req = req + " " + Getport()
	}
	fmt.Println("Sending: ", req+"\n")

	// Send off request
	writer := bufio.NewWriter(conn)
	n, err := writer.WriteString(req+"\n")
	// n, err := conn.Write([]byte(req+"\n"))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Wrote ", n, " bytes\n")

	// Await and read response
	// If applicable, extract server's recieve port, <r_port>

	return nport
}




func Getport() string {
	return rootPort
}
