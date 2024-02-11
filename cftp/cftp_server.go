package cftp

include (
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
)


//
// This module contains the following:
// 
// Definitions:
// 	type ServerCFTP struct
// 	type Responder
// 
// Methods:
// 	func (server *ServerCFTP) HandleRequest(rts []string, clientAddr *net.Addr, responder Responder) error
// 	func (server *ServerCFTP) Port() string
// 	func (server *ServerCFTP) Run(network string) error
// 	func (server *ServerCFTP) ServiceGET(filepath, hostname, rport string, responder Responder)
// 
// Functions:
// 	func InitServerCFTP(network, rootdir string, nport, bufsize int) (*ServerCFTP, error)
// 




type ServerCFTP struct {
	Addr *net.Addr
	RootDir string
	BufSize uint32
}

type Responder = func(string) error




// (c) Run()
// 
// @param network: protocol to use during **transaction** stage, NOT negotiation
// 
// @return err
// 
// Runs the server, handling incoming CFTP requests. Ensure all configurations are made before
// invoking this method. Currently, only TCP based services available (as per assignment :D)
//
func (server *ServerCFTP) Run(network string) error {

	// Initialize a listening UDPconnection
	conn, err := net.ListenUDP(server.Addr.Network(), server.Addr)
	if err != nil {
		return err
	}

	defer conn.Close()

	// Keep connection listening for connection requests
	for {
		var data [server.BufSize]byte

		// Read incoming requests (blocking call)
		_, addr, err := conn.ReadFromUDP(data[0:])
		if err != nil {
			fmt.Println(err)
			continue
		}

		// Parse tokens
		rts := strings.Split(string(data[0:]), " ")
		if len(rts) < 2 && len(rts) > 3 {
			fmt.Println("ERROR: Invalid request found")
			continue
		}

		// Invoke request handling (block until response sent)
		err = server.HandleRequest(rts, addr, responder)
		if err != nil {
			fmt.Println(err)
		}
	}
}




// (c) HandleRequest()
// 
// @param rts: Request Token Splice
// @param clientAddr: the client's negotiation address structure
// @param responder: raw response sending handle to the client's negotiation port
// 
// @return err
// 
// Validates incoming requests, then concurrently provides the services to the client.
// 
func (server *ServerCFTP) HandleRequest(rts []string, clientAddr *net.Addr, responder Responder) error {

	const resERR = "ERROR: 500 Internal Server Error\n"

	filepath := server.RootDir+"/"+rts[1]

	// Extract client's hostname from address struct
	hostname, _, err := net.SplitHostPort(clientAddr.String())
	if err != nil {
		responder(resERR)
		return err
	}

	// Create a channel for concurrent transaction handling
	resChan := make(chan bool)

	// Need to wrap the responder to ensure this call blocks until responder envoked
	wrappedResponder = func(res string) error {
		err := responder(res)
		resChan <- err
		return err
	}

	// Switch handling by request type
	switch rts[0] {

	case "GET":
		if len(rts) != 3 {
			responder(resERR)
			return errors.New("ERROR: GET request expected 3 args, given " + len(rts))
		}
		go server.ServiceGET(filepath, hostname, rts[2], wrappedResponder)

	case "PUT":
		if len(rts) != 2 {
			responder(resERR)
			return errors.New("ERROR: PUT request expected 2 args, given " + len(rts))
		}
		go server.ServicePUT(filepath, hostname, wrappedResponder)

	default:
		responder(resERR)
		return errors.New("ERROR: Request of type " + rts[0] + " is invalid!\n")
	}

	// Synchronize with response send, return response error message
	return <-resChan
}




// (c) ServiceGET()
// 
// @param filepath: path to request filename from server's root directory
// @param hostname: name of client host
// @param rport: client TCP listening port
// @param responder: response sending handler
// 
// @return err
// 
// Carries out the GET service for the client; sends the requested file to the
// provided listening socket
// 
func (server *ServerCFTP) ServiceGET(filepath, hostname, rport string, responder Responder) error {

	const res200 = "200 OK\n"
	const res404 = "404 Not Found\n"


	// Check if file exists in server and send appropriate response
	_, err = os.Stat(filepath)
	if err != nil {
		responder(res404)
		return err
	}
	responder(res200)

	// Resolve TCP address of client's transaction port
	addr, err := net.ResolveTCPAddr("tcp", hostname+rport)
	if err != nil {
		return err
	}

	// Open TCP connection for transaction
	conn, err := net.DialTCP("tcp", nil, addr)
	if err != nil {
		return err
	}

	defer conn.Close()

	// ...
	return nil
}




// (c) Port()
// 
// @return (nport,err)
// 
// Returns the server's listening negotiation port, formated as ":#####".
// 
func (server *ServerCFTP) Port() string {
	return ":"+strconv.Itoa(server.Addr.(*net.UDPAddr).Port)
}




// InitServerCFTP()
// 
// @param network: negotiation protocol (udp, tcp, ...)
// @param rootdir: name of root directory
// @param nport: negotiation port number; use number > 1024, or nport=0 for random port
// @param bufSize: number of bytes per negotitation buffer message
// 
// @return (&server,err)
// 	if success: err==nil | if fail: &server==nil && err!=nil
// 
// This function initializes a CFTP server for CS 456 file transfer service
// 
func InitServerCFTP(network, rootdir string, nport, bufsize int) (*ServerCFTP, error) {

	// Check if parameters are valid
	_, err = os.Stat(rootdir)
	if err != nil {
		return nil,err
	}

	if nport <= 1024 && nport != 0 {
		return nil,errors.New("ERROR: Invalid port number, expected 0 or any valid port# >1024\n")
	}

	// Resolve server address
	addr, err := net.ResolveAddr(network, ":"+strconv.Itoa(nport))
	if err != nil {
		return nil,err
	}

	// Complete initialization
	server := ServerCFTP{addr, rootdir, bufsize}

	return &server,nil
}

