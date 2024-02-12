package main

import (
	"a1/cftp"
	"fmt"
	"os"
	"strconv"
	"strings"
)


func main() {

	// Resolve command line args
	if len(os.Args) != 5 {
		fmt.Println("usage: <client_script> <server_address> <n_port> <command> <filename>")
		os.Exit(1)
	}

	// Name the args
	hostname, filename := os.Args[1], os.Args[4]
	cmd := strings.ToUpper(os.Args[3])
	nport, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	// Initialize CFTP client instance
	client, err := cftp.InitClientCFTP("udp", hostname, nport)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	defer client.Close()

	// Execute request
	n, err := client.Request(cmd, filename)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println(strconv.Itoa(n), "bytes handled in request.")
}

