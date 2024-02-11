package main

import (
	"a1/cftp"
	"errors"
	"fmt"
	"os"
)


func main() {
	rootdir, err := ResolveArgs(os.Args)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	server, err := cftp.InitServerCFTP("udp", rootdir, 0)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	nport, err := server.Port()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("SERVER_PORT=" + nport)

	err = server.Run("tcp")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}


func ResolveArgs(args []string) (string,error) {

	// Resolve command line args
	if len(args) != 2 {
		return args[0],errors.New("usage: <server_script> <dirname>\n")
	}

	// Check if the directory exists and valid
	dir := args[1]
	_, err := os.Stat(args[1])

	if os.IsNotExist(err) {
		return args[0],errors.New("arg1: given directory <dirname> is not valid\n")
	}

	return dir,nil
}

