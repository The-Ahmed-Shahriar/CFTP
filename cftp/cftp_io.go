package cftp

import (
	"io"
	"net"
	"os"
	"strings"
)


// 
// This file contains common network IO operations in the cftp package.
// The following are defined in the file:
// 
// UDP Functions:
// 	func ReadBufUDP(conn *net.UDPConn) (string,*net.UDPAddr,error)
// 	func WriteBufUDP(conn *net.UDPConn, msg string, addr *net.UDPAddr) error
// 
// TCP Functions:
// 	func ReceiveFileTCP(conn *net.TCPConn, filename string) (int,error)
// 	func SendFileTCP(conn *net.TCPConn, filename string) (int,error)
// 




// ReadBufUDP()
// 
// @param conn: UDP connection to read from
// 
// @return (msg,addr,err)
// 
// Read and conventionalize incoming buffered messages on given UDP connection.
// 
func ReadBufUDP(conn *net.UDPConn) (string,*net.UDPAddr,error) {

	var data [BUFSIZE]byte

	// Read incoming data (blocking call)
	_, addr, err := conn.ReadFromUDP(data[0:])
	if err != nil {
		return "",nil,err
	}

	// Format the response
	msg := strings.TrimRight(string(data[0:]), " \r\n\t\000")
	DebugMsg("UDP Received: " + msg + "\n")

	return msg,addr,nil
}




// WriteBufUDP()
// 
// @param conn: UDP connection to write to
// @param msg: message to write
// @param addr: destination address; if addr==nil, then use default addr in connection
// 
// @return err
// 
// Convetionalize and write outgoing buffered message on given UDP connection.
// 
func WriteBufUDP(conn *net.UDPConn, msg string, addr *net.UDPAddr) error {

	var err error

	data := []byte(msg+"\r\n")
	DebugMsg("UDP Sending: " + msg)

	// Send off request message
	if addr == nil {
		_, err = conn.Write(data[0:])
	} else {
		_, err = conn.WriteToUDP(data[0:], addr)
	}

	return err
}




// (f) ReceiveFileTCP()
// 
// @param conn: TCP connection to get file from
// @param filename: name of file to write to
// 
// @return (n,err): the number of bytes read
// 
// Pipe data from TCP connection source to local file destination.
// 
func ReceiveFileTCP(conn *net.TCPConn, filename string) (int,error) {

	var size int = 0

	// Open file with write only permissions
	// Create file if not exists, and do not append otherwise
	wfile, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE, 0644)
	if err != nil {
		return size,err
	}

	defer wfile.Close()

	// Receive file at BUFSIZE sized chunks
	for {
		n, err := io.CopyN(wfile, conn, int64(BUFSIZE))
		if err != nil && err != io.EOF {
			return size,err
		}

		size += int(n)
		if n < BUFSIZE {
			break
		}
	}

	DebugMsg("File Received\n")
	return size,nil
}




// (f) SendFileTCP()
// 
// @param conn: TCP connection to send file to
// @param filename: name of file to read from
// 
// @return (n,err): the number of bytes read
// 
// Pipe data from local file source to TCP connection.
// 
func SendFileTCP(conn *net.TCPConn, filename string) (int,error) {

	var size int = 0

	// Open file with read only permissions
	rfile, err := os.OpenFile(filename, os.O_RDONLY, 0000)
	if err != nil {
		return size,err
	}

	defer rfile.Close()

	// Send file over by BUFSIZE sized chunks
	for {
		n, err := io.CopyN(conn, rfile, int64(BUFSIZE))
		if err != nil && err != io.EOF {
			return size,err
		}

		size += int(n)
		if n < BUFSIZE {
			break
		}
	}

	DebugMsg("File Sent\n")
	return size,nil
}

