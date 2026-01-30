package main

import (
	"fmt"
	"github.com/fuzztobread/dnsgo/pkg/dns"
	"net"
)


func main(){
	fmt.Printf("Starting DNS Resolver.....\n")
	packetConnection,err :=	net.ListenPacket("udp",":53")
	if err != nil {
		panic(err)
	}
	defer packetConnection.Close()
	for {
		buf := make([]byte, 512)
		bytesRead, addr, err := packetConnection.ReadFrom(buf)
		if err != nil {
			fmt.Printf("Error reading from packet connection from %s:  %s\n", addr.String(),err)
			continue
	}
		go dns.HandlePacket(packetConnection, addr, buf[:bytesRead]) 
	}


}
