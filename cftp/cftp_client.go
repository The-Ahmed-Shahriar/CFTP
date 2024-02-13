package cftp

import (
	"fmt"
	"net"
	"strconv"
)


//
// This file contains all client-side cftp implementation.
// This following are defined in the file:
// 
// Methods:
// 	func (client *ClientCFTP) Close() error
// 	func (client *ClientCFTP) NegotiateRequest(req string) (string,error)
// 	func (client *ClientCFTP) Request(cmd, filename string) (int,error)
// 	func (client *ClientCFTP) RequestGET(filename string) (int,error)
// 	func (client *ClientCFTP) RequestPUT(filename string) (int,error)
// 
// Functions:
// 	func InitClientCFTP(network, hostname string, nport int) (*ClientCFTP, error) 
// 




// (m) Request()
// 
// @param cmd: the request command
// @param filename: the name of the file involved in request
// 
// @return (n,err): the number of bytes that were handled during the request
// 
// Dispatch any of client's CFTP requests.
// 
func (client *ClientCFTP) Request(cmd, filename string) (int,error) {

	var size = 0
	var err = InvalidCmdErr

	// Branch to specific handler by command type
	switch cmd {
	case "GET":
		size, err = client.RequestGET(filename)
	case "PUT":
		size, err = client.RequestPUT(filename)
	}

	return size,err
}




// (m) RequestGET()
// 
// @param filename: the name of the file involved in request
// 
// @return (n,err): the number of bytes that were handled during the request
// 
// Dispatch a CFTP GET request to download file.
// 
func (client *ClientCFTP) RequestGET(filename string) (int,error) {

	size := 0

	// Reserve a TCP listener connection
	tcpAddr, err := net.ResolveTCPAddr("tcp", ":0")
	if err != nil {
		return size,err
	}

	listener, err := net.ListenTCP("tcp", tcpAddr)
	if err != nil {
		return size,err
	}

	DebugMsg("Client TCP listening\n")
	defer listener.Close()

	// Extract listener port and prepare request message
	rport := ":"+strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	req := "GET " + filename + " " + rport + "\r\n"

	// Negotiate request connection	
	res, err := client.NegotiateRequest(req)
	if err != nil {
		return size,err
	}

	// Interpret response
	switch res+"\r\n" {
	case res200:
		fmt.Println(res200)
	case res404:
		return size,Err404
	default:
		return size,Err500
	}

	// Await (block), then accept server connection
	conn, err := listener.AcceptTCP()
	if err != nil {
		return size,err
	}

	defer conn.Close()

	// Finish by receiving file
	// return ReceiveFileTCP(conn, filename)

	return size,err
}




// (m) RequestPUT()
// 
// @param filename: the name of the file involved in request
// 
// @return (n,err): the number of bytes that were handled during the request
// 
// Dispatch a CFTP PUT request to upload file.
// 
func (client *ClientCFTP) RequestPUT(filename string) (int,error) {

	size := 0

	// Prepare request and negotiate connection
	req := "PUT " + filename + "\r\n"
	rport, err := client.NegotiateRequest(req)
	if err != nil {
		return size,err
	}

	// Interpret response
	_, err = strconv.Atoi(rport)
	if err != nil {
		return size,Err500
	}

	// Extract server address from UDP conn
	hostname, _, err := net.SplitHostPort(client.Conn.RemoteAddr().String())
	if err != nil {
		return size,err
	}

	// Establish TCP connection to server's new rport
	tcpAddr, err := net.ResolveTCPAddr("tcp", hostname+":"+rport)
	if err != nil {
		return size,err
	}
	DebugMsg("\n")

	conn, err := net.DialTCP("tcp", nil, tcpAddr)
	if err != nil {
		return size,err
	}
	DebugMsg("Client TCP connected\n")

	defer conn.Close()

	// Finish by sending file
	// return SendFileTCP(conn, filename)

	return size,err
}




// (m) NegotiateRequest()
// 
// @param req: the request message
// 
// @return (res,err): the response/acknowledgement message
// 
// Handles the negotiation/handshake stage of request (using UDP).
// 
func (client *ClientCFTP) NegotiateRequest(req string) (string,error) {

	// Send request
	err := WriteBufUDP(client.Conn, req, nil)
	if err != nil {
		return "",err
	}

	// Receive response
	res, _, err := ReadBufUDP(client.Conn)
	return res,err
}




// (x) Close()
// 
// @return err
// 
// Close the UDP connection with the server. This disables the client struct
// instance, so only use once client session requirements are complete.
// 
func (client *ClientCFTP) Close() error {
	DebugMsg("Client Closed...\n\n")
	return client.Conn.Close()
}




// (i) InitClientCFTP()
// 
// @param network: negotiation protocol (udp, udp4, udp6)
// @param hostname: name of server host
// @param nport: negotiation port number as provided by server
// 
// @return (&client,err)
// 	if success: err==nil | if fail: &server==nil && err!=nil
// 
// This function initializes a CFTP client for file transfer service. Client
// request negotiation only supports UDP for now.
// 
func InitClientCFTP(network, hostname string, nport int) (*ClientCFTP, error) {

	// Check if parameters are valid
	if nport <= 1024 {
		return nil,InvalidPortErr
	}

	// Resolve server address
	addrStr := hostname+":"+strconv.Itoa(nport)
	addr, err := net.ResolveUDPAddr(network, addrStr)
	if err != nil {
		return nil,err
	}

	// Initialize UDP connection with server's negotiation port
	conn, err := net.DialUDP(network, nil, addr)
	if err != nil {
		return nil,err
	}

	// Complete initialization
	client := ClientCFTP{conn}
	DebugMsg("Client initialized\n")

	return &client,nil
}

// IsValidClient()
