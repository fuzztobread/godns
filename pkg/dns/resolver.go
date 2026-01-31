package dns 

import (
	"bufio"
	"crypto/rand"
	"math/big"
	"fmt"
	"net"
	"golang.org/x/net/dns/dnsmessage"
)
const ROOT_SERVERS = "198.41.0.4,199.9.14.201,192.33.4.12,199.7.91.13,192.203.230.10,192.5.5.241,192.112.36.4,198.97.190.53"

func handlePacket(pc net.PacketConn, addr net.Addr, buf []byte) error{
	p := dnsmessage.Parser{}
	header,err :=p.Start(buf)
	if err != nil {
		return err
	}
	question,err:= p.Question()
	if err != nil {
		return err
	}
	response, err := dnsQuery(getRootServers(),question)
	if err != nil {
		return err
	}
	response.Header.ID = header.ID
	responseBuffer, err := response.Pack()
	if err != nil {
		return err
	}
	_,err = pc.WriteTo(responseBuffer,addr)
	if err != nil {
		return err
	}
	return nil

}

func dnsQuery(servers []net.IP, question dnsmessage.Question) (dnsmessage.Message,error){
	return nil, nil
}
func HandlePacket(pc net.PacketConn, addr net.Addr, buf []byte){
	if err := handlePacket(pc, addr, buf); err != nil {
		fmt.Printf("Error Handling Packet [%s]: %s\n", addr.String(),err)
	}
}

func outgoingDnsQuery(servers []net.IP, question dnsmessage.Question) (*dnsmessage.Parser, *dnsmessage.Header,error){
	fmt.Printf("New Outgoing DNS Query for %s, servers: %+v\n", question.Name.String(),servers)
	max := ^uint16(0)
	randomNumber, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return nil,nil,err
	}
	message := dnsmessage.Message{
		Header: dnsmessage.Header{
		ID:	uint16(randomNumber.Int64()),
		Response: false,
		Opcode: dnsmessage.OpCode(0),
		},
		Questions: []dnsmessage.Question{question},
	}
	buf, err := message.Pack()
	if err != nil {
		return nil,nil,err
	}
	var conn net.Conn
	for _, server := range servers {
		conn,err :=	net.Dial("udp",server.String() + ":53")
		if err == nil {
		break
		}
	}
	if conn == nil {
		return fmt.Errorf("failed to make connection to Servers Available %s\n", err)
	}

	_,err := conn.Write(buf)
	if err != nil {
		return nil,nil,err
	}
	answer := make([]byte, 512)
	n, err := bufio.NewReader(conn).Read(answer)
	if err != nil {
		return nil,nil,err
	}
	conn.Close()
	var p dnsmessage.Parser

	header,err :=p.Start(answer[:n])
	if err != nil {
		return nil,nil,fmt.Errorf("failed to parse DNS Response %s\n", err)
	}
	questions, err := p.Questions()
	if err != nil {
		return nil, nil, err
	}
	if len(questions) != len(message.Questions) {
		return nil, nil, fmt.Errorf("Questions mismatch")
	}

	err := p.SkipQuestions()
	if err != nil {
		return nil, nil, err
	}

	return &p,&header,nil
}
func getRootServers() []net.IP{
	rootServers := []net.IP{}
	for _,rootServer := range strings.Split(ROOT_SERVERS,","){
		rootServers = append(rootServers,net.ParseIP(rootServer))
	}
	return rootServers
}
