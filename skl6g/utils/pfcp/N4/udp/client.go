package udp

import (
	"log"
	"net"
	"time"

	"../../../../../../vendor/github.com/wmnsk/go-pfcp/message"
)

func SendPFCP(hbreq []byte){
	//var (
	//	server = flag.String("-s", "127.0.0.2:8805", "server's addr/port")
	//)
	//flag.Parse()

	//raddr, err := net.ResolveUDPAddr("udp", *server) // get server udp address
	raddr, err := net.ResolveUDPAddr("udp", "127.0.0.2:8805") // get server udp address
	if err != nil {
		log.Fatal(err)
	}

	conn, err := net.DialUDP("udp", nil, raddr) // connect; return udpconn:(contain udpconn read\write from the server)
	if err != nil {
		log.Fatal(err)
	}

	if _, err := conn.Write(hbreq); err != nil { // write down the data to client
		log.Fatal(err)
	}
	msgtyp, err:= message.Parse(hbreq)
	if err != nil {
		log.Printf("ignored undecodable message: %x, error: %s", hbreq, err)
	}
	log.Printf("sent: %s to: %s", msgtyp.MessageTypeName(), raddr)

	if err := conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		log.Fatal(err)
	}

	buf := make([]byte, 3500) // define buf to recieve the data from the server
	waiting := true
	for waiting {
		n, addr, err := conn.ReadFrom(buf) // use conn to recieve data from the server
		if err != nil {
			log.Fatal(err)
		}

		msg, err := message.Parse(buf[:n]) // use message parse to parse the data
		if err != nil {
			log.Printf("ignored undecodable message: %x, error: %s", buf[:n], err)
			continue
		}

		//hbres, ok := msg.(*message.HeartbeatResponse) // get the parsed data's message
		//if !ok {
		//	log.Printf("got unexpected message: %s, from: %s", msg.MessageTypeName(), addr)
		//	continue
		//}

		waiting = false
		//ts, err := hbres.RecoveryTimeStamp.RecoveryTimeStamp() // get the data's recoverytimestamp
		//if err != nil {
		//	log.Printf("got: %s with invalid TS: %s, from: %s", msg.MessageTypeName(), err, addr)
		//	break
		//}
		log.Printf("got: %s from: %s", msg.MessageTypeName(), addr) // print time and address
	}
}
