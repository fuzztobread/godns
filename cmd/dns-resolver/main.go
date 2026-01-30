package main

import "fmt"

func main(){
	fmt.Printf("Starting DNS Resolver.....\n")
	packetConnection,err :=	net.ListenPacket("udp",":53")
	if err != nil {
		panic(err)
	}
	defer packetConnection.Close()
	for {
		
	}

}
