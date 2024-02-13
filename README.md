# CS 456 Assignment 1 Solution
Author: Ahmed Shahriar  




### Programming Language
For this submission, I chose to use the Go programming language. My source code is developed and tested on the school's servers. The versioning from the servers is listed below:
```
$ go version
go version go1.17.6 linux/amd64
```




### Submission Directory
After unzipping, the directory should contain the following files:
- `client.sh` and `server.sh`
- `client.go` and `server.go`
- `go.mod`
- `README.md`
- `cftp` package directory:
    - `cftp_client.go`
    - `cftp_defs.go`
    - `cftp_errs.go`
    - `cftp_io.go`
    - `cftp_server.go`




### Compiling
No preliminary commands need to be run to compile the code.




### Executing the Program
The commands are the same as those specified in the assignment description.
**Server**:
```
$ ./server.sh <dirname>
```
**Client**:
```
$ ./client.sh <hostname> <nport> <command> <filename>
```
Note that for the `<n_port>` parameter, entering just the port number (with ":", etc.) will suffice. Attempting to use any port number less than or equal to 1024 will cause the program to err.

If you are experiencing issues running with the different machines, try using either `ubuntu2204-012` and `ubuntu2204-014`. I've tested the code on these two servers mostly.




### Debugging
I have included a debugging mode to organize output messages. It is controlled by the boolean flag, `DEBUGGING_ON`. Out of the box, debugging mode is kept on. This flag is set in `cftp/cftp_errs.go`, line 65:
```
65      const DEBUGGING_ON = true
```
Debugging messages start with the prefix `\t>> ` on the command line. To turn off debugging output, manually set the above flag to false:
```
65      const DEBUGGING_ON = false
```

