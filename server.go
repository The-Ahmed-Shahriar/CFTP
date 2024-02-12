package main

import (
	"a1/cftp"
	"fmt"
	"os"
)


func main() {

	// Resolve command line args
	if len(os.Args) != 2 {
		fmt.Println("usage: <server_script> <dirname>")
		os.Exit(1)
	}
	rootdir := os.Args[1]

	// Initialize CFTP server instance
	server, err := cftp.InitServerCFTP("udp", rootdir, 0)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Output the server's nport
	nport, err := server.Port()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("SERVER_PORT=" + nport)

	// Run the server (out of the box :D ) - should be fully blocking
	err = server.Run("tcp")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

