package cftp

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)


//
// This file contains all server-side cftp implementation.
// This following are defined in the file:
// 
// Methods:
// 	func (server *ServerCFTP) HandleRequest(rts []string, hostname string, addr *net.UDPAddr) error
// 	func (server *ServerCFTP) Port() (string,error)
// 	func (server *ServerCFTP) Run(network string) error
// 	func (server *ServerCFTP) ServiceGET(filename, hostname, rport string, responder Responder)
// 	func (server *ServerCFTP) ServicePUT(filename, hostname string, responder Responder)
// 
// Functions:
// 	func InitServerCFTP(network, rootdir string, nport int) (*ServerCFTP, error)
// 




// (m) Run()
// 
// @param network: protocol to use during **transaction** stage, NOT negotiation;
// 		only ("tcp", "tcp4", "tcp6") are currently viable
// 
// @return err
// 
// Runs the server, handling incoming CFTP requests. Ensure all configurations are made before
// invoking this method.
//
func (server *ServerCFTP) Run(network string) error {

	defer server.Conn.Close()

	// Change to server root directory to avoid naming redundancy
	err := os.Chdir(server.RootDir)
	if err != nil {
		return err
	}

	// Keep connection listening for connection requests
	DebugMsg("Server running\n")
	for {
		DebugMsg("\n")

		// Read incoming requests (blocking call)
		req, addr, err := ReadBufUDP(server.Conn)
		if err != nil {
			fmt.Println(err)
			continue
		}

		// Parse tokens; validate using request format checker
		rts := strings.Split(req, " ")
		if err := ValidateRequest(rts); err != nil {
			fmt.Println(err)
			continue
		}

		// Extract client's hostname from address struct
		hostname, _, err := net.SplitHostPort(addr.String())
		if err != nil {
			fmt.Println(err)
			continue
		}

		// Invoke request handling (block until response sent)
		err = server.HandleRequest(rts, hostname, addr)
		if err != nil {
			fmt.Println(err)
		}
	}

	return nil
}




// (m) HandleRequest()
// 
// @param rts: Request Token Splice
// @param clientAddr: the client's negotiation address structure
// @param addr: client negotiation destination address
// 
// @return err
// 
// Validates incoming requests, then concurrently provides the services to the client.
// 
func (server *ServerCFTP) HandleRequest(rts []string, hostname string, addr *net.UDPAddr) error {

	// Create a channel for concurrent transaction handling
	resChan := make(chan error)

	// Need to wrap the responder to ensure this call blocks until responder envoked
	responder := func(res string) error {
		err := WriteBufUDP(server.Conn, res, addr)
		resChan <- err
		return err
	}

	// Switch handling by request type
	switch rts[0] {
	case "GET":
		go server.ServiceGET(rts[1], hostname, rts[2], responder)
	case "PUT":
		go server.ServicePUT(rts[1], responder)
	}

	// Synchronize with response send, return response error message
	return <-resChan
}




// (m,c) ServiceGET()
// 
// @param filename: name of file in request
// @param hostname: name of client host
// @param rport: client TCP listening port
// @param responder: response sending handler
// 
// @return err
// 
// Carries out the GET service for the client; sends the requested file to the
// provided listening socket
// 
func (server *ServerCFTP) ServiceGET(filename, hostname, rport string, responder Responder) error {

	// Check if file exists in server and send appropriate response
	_, err := os.Stat(filename)
	if err != nil {
		responder(res404)
		fmt.Println(err)
		return err
	}
	responder(res200)

	// Resolve TCP address of client's transaction port
	addr, err := net.ResolveTCPAddr("tcp", hostname+rport)
	if err != nil {
		fmt.Println(err)
		return err
	}

	// Open TCP connection for transaction
	conn, err := net.DialTCP("tcp", nil, addr)
	if err != nil {
		fmt.Println(err)
		return err
	}

	DebugMsg("Server TCP connected (to " + hostname+rport + ")\n")
	defer conn.Close()

	// Finish by sending file
	_, err = SendFileTCP(conn, filename)
	return err

	// return nil
}




// (m,c) ServicePUT()
// 
// @param filename: name of file in request
// @param hostname: name of client host
// @param responder: response sending handler
// 
// @return err
// 
// Carries out the PUT service for the client; stores the file with given name
// 
func (server *ServerCFTP) ServicePUT(filename string, responder Responder) error {

	// Resolve TCP address on any local port
	addr, err := net.ResolveTCPAddr("tcp", ":0")
	if err != nil {
		responder(res500)
		fmt.Println(err)
		return err
	}

	// Open a TCP listener for client to send to
	listener, err := net.ListenTCP("tcp", addr)
	if err != nil {
		responder(res500)
		fmt.Println(err)
		return err
	}
	defer listener.Close()

	// Extract listener's rport
	_, rport, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		responder(res500)
		fmt.Println(err)
		return err
	}

	// Send rport back to client
	DebugMsg("Server TCP listening (port " + rport + ")\n")
	responder(rport+"\r\n")

	// Await (block), then accept client connection
	conn, err := listener.AcceptTCP()
	if err != nil {
		fmt.Println(err)
		return err
	}

	defer conn.Close()

	// Finish by receiving file
	_, err = ReceiveFileTCP(conn, filename)
	return err

	// return nil
}




// (m,x) Port()
// 
// @return (nport,err)
// 
// Returns the server's listening negotiation port, formated as ":#####".
// 
func (server *ServerCFTP) Port() (string,error) {

	addrStr := server.Conn.LocalAddr().String()

	_, nport, err := net.SplitHostPort(addrStr)
	if err != nil {
		return ":0",err
	}

	return nport,nil
}




// (i) InitServerCFTP()
// 
// @param network: negotiation protocol (udp, udp4, udp6)
// @param rootdir: name of root directory
// @param nport: negotiation port number; use number > 1024, or nport=0 for random port
// 
// @return (&server,err): upon success, err==nil; otherwise, &server==nil and err!=nil
// 
// This function initializes a CFTP server for file transfer service. Server
// request negotiation only supports UDP for now.
// 
func InitServerCFTP(network, rootdir string, nport int) (*ServerCFTP, error) {

	// Check if parameters are valid
	_, err := os.Stat(rootdir)
	if err != nil {
		return nil,err
	}

	if nport <= 1024 && nport != 0 {
		return nil,InvalidPortErr
	}

	// Resolve server address
	addr, err := net.ResolveUDPAddr(network, ":"+strconv.Itoa(nport))
	if err != nil {
		return nil,err
	}

	// Initialize a listening UDP connection
	conn, err := net.ListenUDP(network, addr)
	if err != nil {
		return nil,err
	}

	// Complete initialization
	server := ServerCFTP{conn, rootdir}
	DebugMsg("Server initialized\n")

	return &server,nil
}

