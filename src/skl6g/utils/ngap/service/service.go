package service

import (
	"encoding/hex"
	"github.com/ishidawataru/sctp"
	"io"
	"log"
	"net"
	"source/src/skl6g/nf_services/amf/models"
	"sync"
)

//以后加一个init(),放在run前面，读取对应的参数？InitMsg？

const NGAP_PPID uint32 = 0x3c000000
const readBufSize uint32 = 8192

type Handler func(conn net.Conn, msg []byte)

var sctpListener *sctp.SCTPListener
var connections sync.Map

func Run(addresses []string, port int, handler Handler) {
	ips := []net.IPAddr{}
	for _, addr := range addresses {
		if a, err := net.ResolveIPAddr("ip", addr); err == nil {
			log.Printf("Resolved address '%s' to %s", addr, a)
			ips = append(ips, *a)
		} else {
			log.Printf("Error resolving address '%s' : %v", addr, err)
		}
	}

	addr := &sctp.SCTPAddr{
		IPAddrs: ips,
		Port:    port,
	}
	log.Printf("raw addr: %+v\n", addr.ToRawSockAddrBuf())

	go ListenAndServe(addr, handler)
	//这样写肯定是不行的
	for true {

	}
}

func ListenAndServe(addr *sctp.SCTPAddr, handler Handler) {
	initMsg := sctp.InitMsg{NumOstreams: 3, MaxInstreams: 5, MaxAttempts: 4, MaxInitTimeout: 8}

	if listener, err := sctp.ListenSCTPExt("sctp", addr, initMsg); err != nil {
		log.Printf("Failed to accept: %+v", err)
		return
	} else {
		sctpListener = listener
	}

	log.Printf("Listen on %s", sctpListener.Addr())

	for {
		var conn *sctp.SCTPConn
		if tmpConn, err := sctpListener.AcceptSCTP(); err != nil {
			log.Printf("Fail to accept: %+v", err)
			continue
		} else {
			conn = tmpConn
		}

		var rcvInfo *sctp.SndRcvInfo
		if tmpInfo, err := conn.GetDefaultSentParam(); err != nil {
			log.Printf("Fail to accept: %+v", err)
			if err = conn.Close(); err != nil {
				log.Printf("error to close: %+v", err)
			}
		} else {
			rcvInfo = tmpInfo
		}

		rcvInfo.PPID = NGAP_PPID // NGAP_PPID is 0x3c000000

		if err := conn.SetDefaultSentParam(rcvInfo); err != nil {
			log.Printf("Fail to accept: %+v", err)
			if err = conn.Close(); err != nil {
				log.Printf("error to close: %+v", err)
			}
			continue
		} else {
			log.Printf("Set default sent param[value: %+v] successfully", rcvInfo)
		}

		if err := conn.SubscribeEvents(sctp.SCTP_EVENT_DATA_IO); err != nil {
			log.Printf("Fail to accept: %+v", err)
			if err = conn.Close(); err != nil {
				log.Printf("Close error: %+v", err)
			}
			continue
		} else {
			log.Printf("Subscribe SCTP event DATA_IO successfully")
		}

		if err := conn.SetReadBuffer(int(readBufSize)); err != nil {
			log.Printf("Fail to accept: %+v", err)
			if err = conn.Close(); err != nil {
				log.Printf("error to close: %+v", err)
			}
			continue
		} else {
			log.Printf("Set read buffer to %d bytes", readBufSize)
		}

		log.Printf("[AMF] SCTP Accept from: %s", conn.RemoteAddr().String())

		connections.Store(conn, conn)

		go func() {
			for {
				buf := make([]byte, readBufSize)

				n, rcvInfo, err := conn.SCTPRead(buf)
				if err != nil {
					if err == io.EOF || err == io.ErrUnexpectedEOF {
						log.Printf("Read EOF from client")
						break
					} else {
						log.Printf("read from connection[addr: %+v] error: %+v", conn.RemoteAddr(), err)
						break
					}
				}

				if rcvInfo == nil || rcvInfo.PPID != NGAP_PPID {
					log.Printf("Received SCTP PPID != 60, discard this packet")
					continue
				}
				log.Printf("Read %d bytes", n)
				log.Printf("Packet content:\n%+v", hex.Dump(buf[:n]))

				handler(conn, buf[0:n])
			}

			// if AMF call Stop() (terminate?!), then conn.Close() will return "bad file descriptor" error
			// because conn has been closed inside Stop()
			if err := conn.Close(); err != nil && err.Error() != "bad file descriptor" {
				log.Printf("close connection error: %+v", err)
			}
			connections.Delete(conn)
		}()

	}

}

func Terminate() {
	log.Printf("Close SCTP server")
	if err := sctpListener.Close(); err != nil {
		log.Printf("SCTP server close error: %+v", err)
	}

	connections.Range(func(key, value interface{}) bool {
		conn := value.(net.Conn)
		if err := conn.Close(); err != nil {
			log.Printf("Conn close error:  %+v", err)
		}
		return true
	})

	log.Printf("SCTP server closed")
}

func Send2RAN(ran *models.AMFRan, msg []byte) {
	if ran == nil {
		println("ran is nil")
		return
	}
	if len(msg) == 0 {
		println("msg is nil")
		return
	}

	if length, err := ran.Conn.Write(msg); err != nil {
		println("send to ran err: %+v", err)
		return
	} else {
		println("send %d bytes", length)
	}
	return
}

//TO-DO: 将报文发送至UE，与send2RAN区别在于首先获取对应ue的ran信息，如果没有则报错
func send2UE() {
	return
}
