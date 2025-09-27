# Concurrent File Transfer Protocol (CFTP)
Author: Ahmed Shahriar  


### Purpose
The Concurrent File Transfer Protocol (CFTP) provides an abstract File Transfer Protocol (FTP) client-server infrastructure with concurrency inherent at *userspace* via go-routines. Hence, regardless of the underlying transport layer protocol, CFTP servers come with great scalability and robust service. The abstraction allows for any `net.conn` interfaced connection to just 'hook' onto the CFTP servers, ready to go! Currently, vanilla UDP and TCP connections (Go `net` package) are the only two implementations provided by default.




### Usage
Access the CFTP module by extracting the `cftp` directory along with the `go.mod` file, to integrate into your project. Alternatively, you can also import the `cftp` package directly from this Github repository.




### Program Language
This project uses the Go programming language, using the versioning listed below:
```
$ go version
go version go1.17.6 linux/amd64
```





### Directory Structure
The source directory contains the following files:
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
**Server**:
```
$ ./server.sh <dirname>
```
**Client**:
```
$ ./client.sh <hostname> <nport> <command> <filename>
```
Note that for the `<n_port>` parameter, entering just the port number (with ":", etc.) will suffice. Attempting to use any port number less than or equal to 1024 will cause the program to err.




### Debugging
The implementation currently has a primitive debugging mode to organize output messages. It is controlled by the boolean flag, `DEBUGGING_ON`. Out of the box, debugging mode is kept on. This flag is set in `cftp/cftp_errs.go`, line 65:
```
65      const DEBUGGING_ON = true
```
Debugging messages start with the prefix `\t>> ` on the command line. To turn off debugging output, manually set the above flag to false:
```
65      const DEBUGGING_ON = false
```

