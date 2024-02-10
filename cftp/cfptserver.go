package cftp

include (
	"errors"
	"net"
	"os"
	"strconv"
	"strings"
)


//
// This module contains the following:
// 
// Structs:
// 	type CFTPServer struct
// 
// Methods:
// 	func (server *CFTPServer) Close() error
// 
// Functions:
// 	func InitCFTPServerUDP(network, rootdir string, nport, bufsize int) (*CFTPServer, error)
// 	[NOT IMPLEMENTED] func InitCFTPServerTCP(network, rootdir string, nport, bufsize int) (*CFTPServer, error)



type CFTPServer struct {
	Conn *net.UDPConn
	RootDir string
	BufSize uint32
	RequestMap []CFTPRequest
}




// (c) Close()
// 
// @return err
// 
// Safely closes the server, indicates err upon failure
// 
func (server *CFTPServer) Close() error {
	return server.Conn.Close()
}




// (c) Run()
// 
// @param
//
func (server *CFTPServer) Run(tokenizer func(string) []string) error {

	// Keep connection listening for connection requests
	for {
		var data [server.BufSize]byte

		// Read incoming requests (blocking call)
		_, addr, err := server.Conn.ReadFromUDP(data[0:])
		if err != nil {
			return err
		}

		// Parse tokens and handle tokens
		rts := tokenizer(string(data[0:]))




// InitCFTPServerUDP()
// 
// @param network: negotiation protocol (udp, udp4, udp6)
// @param rootdir: name of root directory
// @param nport: negotiation port number; use number > 1024, or nport=0 for random port
// @param bufSize: number of bytes per negotitation buffer message
// 
// @return (&server,err)
// 	if success: err==nil | if fail: &server==nil && err!=nil
// 
// This function initializes a CFTP server for CS 456 file transfer service using
// UDP as the underlying transport protocol.
// 
func InitCFTPServerUDP(network, rootdir string, nport, bufsize int) (*CFTPServer, error) {

	// Check if parameters are valid
	_, err = os.Stat(rootdir)
	if err != nil {
		return nil,err
	}

	if nport <= 1024 && nport != 0 {
		return nil,errors.New("ERROR: Invalid port number, expected 0 or any valid port# >1024\n")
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
	server := CFTPServer{conn, rootdir, bufsize}

	return &server,nil
}

