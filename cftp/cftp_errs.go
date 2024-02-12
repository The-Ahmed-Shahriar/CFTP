package cftp

import (
	"errors"
	"fmt"
	"strconv"
)


// 
// This file contains all error handling resources for the cftp package.
// The following are defined in the file:
// 
// Errors:
// 	NullErr
// 	InvalidPortErr
// 
// Functions:
// 	func ValidateRequest(rts []string) error



// Generic error messages
var (
	NullErr = errors.New("ERROR: ...\r\n")
	InvalidPortErr = errors.New("ERROR: Invalid port number supplied.\r\n")
	InvalidCmdErr = errors.New("ERROR: Invalid command issued in request.\r\n")
)


// Request format checker
func ValidateRequest(rts []string) error {

	cmd := rts[0]

	format, ok := REQUESTS[cmd]
	if !ok {
		return NullErr
	}

	expected, given := len(format), len(rts)
	if expected == given {
		return nil
	}

	estr := strconv.Itoa(expected)
	gstr := strconv.Itoa(given)
	errmsg := "ERROR: "+cmd+" request expected "+estr+" args, given "+gstr+"\r\n"

	return errors.New(errmsg)
}

// For testing and debugging
const DEBUGGING_ON = true

func DebugMsg(msg string) {
	if DEBUGGING_ON {
		fmt.Print("\t>>", msg)
	}
}

