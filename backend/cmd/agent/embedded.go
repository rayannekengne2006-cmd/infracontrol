package main

import _ "embed"

// serverAddress is set once when building the client executable.
var serverAddress = "127.0.0.1:9090"

//go:embed server-ca.pem
var serverCA []byte
