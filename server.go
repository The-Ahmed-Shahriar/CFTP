package main

import (
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

const nport = ":4096"
const BUFSIZE = 1024	// 1 kB




func main() {

	// Acquire valid path name for root directory
	root := ResolveArgs(os.Args)
	if root == "0" {
		log.Fatal("damn...(need to use root)")
	}

	// Resolve server addr and port	
	serverAddr, err := net.ResolveUDPAddr("udp", nport)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("SERVER_PORT=" + nport[1:])

	// Initialize a listening connection
	conn, err :=  net.ListenUDP("udp", serverAddr)
	if err != nil {
		log.Fatal(err)
	}

	defer conn.Close()

	// Keep listener running continuously
	// If multithreaded: this thread is main thread handling negotiation requests
	//   > transaction handled by child threads, forked from within loop
	for  {

		var data [BUFSIZE]byte

		// Read incoming requests (blocking call)
		_, clientAddr, err := conn.ReadFromUDP(data[0:])
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("> ", clientAddr.String())	// CLEANUP

		// Parse tokens and handle tokens
		rts := strings.Split(string(data[0:]), " ")
		switch {
		case rts[0] == "GET":
			NegotiateGET(rts)
		case rts[0] == "PUT":
			NegotiatePUT(rts)
		default:
			fmt.Println("ERROR: invalid command received")
			fmt.Println("\n============================\n")
			continue
		}

		// Prepare response
		// Send back response
		// Fork coroutine with channel for transaction || handle transaction serially
	}
}




func ResolveArgs(args []string) string {

	// Resolve command line args
	if len(args) != 2 {
		log.Fatal("usage: <server_script> <dirname>\n")
	}

	// Check if the directory exists and can be opened
	dir := args[1]
	_, err := os.Stat(args[1])

	if os.IsNotExist(err) {
		log.Fatal("arg1: given directory path <dirname> is not valid\n")
	}

	// Conventionalize directory name to accomadate file naming
	if string(dir[len(dir)-1]) != "/" {
		dir = dir + "/"
	}

	return dir
}




/*
func handleConnection(conn net.Conn) {
	defer conn.Close()

	for {
		// Read from the connection untill a new line is send
		data, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			fmt.Println(err)
			return
		}

		// Print the data read from the connection to the terminal
		fmt.Print("> ", string(data))

		// Write back the same message to the client
		conn.Write([]byte("Hello TCP Client\n"))
	}
}
*/
