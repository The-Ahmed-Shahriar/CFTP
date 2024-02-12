package cftp

import (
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
		// size, err = client.RequestPUT(filename)
	}

	return size,err
}




// (m) RequestGET()
// 
// @param cmd: the name of the file involved in request
// 
// @return (n,err): the number of bytes that were handled during the request
// 
// Dispatch a CFTP GET request to fetch file.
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
	// ...
	DebugMsg("END; res: " + res)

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

	// Send off request message
	DebugMsg("Sending: " + req)
	_, err := client.Conn.Write([]byte(req))
	if err != nil {
		return req,err
	}

	// Await for response (blocking call)
	var data [BUFSIZE]byte
	_, err = client.Conn.Read(data[0:])
	if err != nil {
		return req,err
	}
	DebugMsg("Receiving: " + string(data[0:]))

	return string(data[0:]),nil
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
