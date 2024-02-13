package cftp

import (
	"net"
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
// 	func ReceiveFileTCP(conn *net.TCPConn, filename string) error
// 	func SendFileTCP(conn *net.TCPConn, filename string) error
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



/*
func ReceiveFileTCP(conn *net.TCPConn, filename string) (int,error) {
	a
}




func SendFileTCP(conn *net.TCPConn, filename string) (int,error) {
	a
}
*/
