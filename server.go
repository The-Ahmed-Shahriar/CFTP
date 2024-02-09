package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

const localhost = "127.0.0.1"
const rootPort = ":4096"
const udpBuf = 512	// 512 B
const tcpBuf = 8192	// 8 kB




func main() {

	// Acquire valid path name for root directory
	rootDir := ResolveArgs(os.Args)
	if rootDir == "0" {
		log.Fatal("Damn...")
	}

	// Resolve server addr and port	
	serverAddr, err := net.ResolveUDPAddr("udp", localhost+rootPort)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("SERVER_PORT=", rootPort)
	fmt.Println("SERVER_ADDR=", serverAddr.String())

	// Initialize a listening connection
	conn, err :=  net.ListenUDP("udp", serverAddr)
	if err != nil {
		log.Fatal(err)
	}

	// defer conn.Close()

	// Wrap listener with buffer IO streams
	reader := bufio.NewReader(conn)
	// writer := bufio.NewWriter(conn)

	// Keep listener running continuously
	// If multithreaded: this thread is main thread handling negotiation requests
	//   > transaction handled by child threads, forked from within loop
	for  {
		fmt.Println("NEW ITERATION...")

		// Read incoming requests (blocking call)
		data, err := reader.ReadString('\n')
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("> ", data)

		// Parse and handle request
		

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
