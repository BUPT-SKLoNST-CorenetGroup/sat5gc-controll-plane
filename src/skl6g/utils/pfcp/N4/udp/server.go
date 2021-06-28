package udp

import (
	"../../../../../../vendor/github.com/wmnsk/go-pfcp/message"
	"../dispatcher"
	"log"
	"net"
)
//type Callback func(message.Message, *net.UDPConn)

func GetPFCP() {
	//var (
	//	listen = flag.String("-s", "127.0.0.2:8805", "addr/port to listen on")
	//)
	//flag.Parse()

	//laddr, err := net.ResolveUDPAddr("udp", *listen) // get listen address
	laddr, err := net.ResolveUDPAddr("udp", "127.0.0.2:8805") // get listen address
	if err != nil {
		log.Fatal(err)
	}

	conn, err := net.ListenUDP("udp", laddr) // connect with the laddress
	if err != nil {
		log.Fatal(err)
	}

	buf := make([]byte, 3500)
	for {
		log.Printf("waiting for messages to come on: %s", laddr)
		n, addr, err := conn.ReadFrom(buf) // read the data from the client; data contains (message data;address)
		if err != nil {
			log.Fatal(err)
		}

		msg, err := message.Parse(buf[:n]) // parse the message data
		if err != nil {
			log.Printf("ignored undecodable message: %x, error: %s", buf[:n], err)
			continue
		}

		//To sent the response message
		hbres := dispatcher.Dispatch(msg)

		msgty, err := message.Parse(hbres)
		if err != nil {
			log.Printf("ignored undecodable message: %x, error: %s", hbres, err)
			continue
		}

		if _, err := conn.WriteTo(hbres, addr); err != nil { // write down the data to client
			log.Fatal(err)
		}
		log.Printf("sent: %s to: %s", msgty.MessageTypeName(), addr)
	}
}
