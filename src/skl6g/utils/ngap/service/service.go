package service

import (
	"encoding/hex"
	"github.com/ishidawataru/sctp"
	"io"
	"log"
	"net"
	"source/src/skl6g/nf_services/amf/models"
	AMFCommHandler "source/src/skl6g/nf_services/amf/namf_communication/handler"
	"strconv"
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
			AMFCommHandler.Logger.Info("[SCTP]Resolved address '" + addr + "' to " + a.String())
			ips = append(ips, *a)
		} else {
			AMFCommHandler.Logger.Error("[SCTP]Error resolving address '" + addr + "' : " + err.Error())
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
		AMFCommHandler.Logger.Info("[SCTP]Failed to accept: " + err.Error())
		return
	} else {
		sctpListener = listener
	}

	AMFCommHandler.Logger.Info("[SCTP]Listen on " + sctpListener.Addr().String())

	for {
		var conn *sctp.SCTPConn
		if tmpConn, err := sctpListener.AcceptSCTP(); err != nil {
			AMFCommHandler.Logger.Error("[SCTP]Fail to accept: " + err.Error())
			continue
		} else {
			conn = tmpConn
		}

		var rcvInfo *sctp.SndRcvInfo
		if tmpInfo, err := conn.GetDefaultSentParam(); err != nil {
			AMFCommHandler.Logger.Error("[SCTP]Fail to accept: " + err.Error())
			if err = conn.Close(); err != nil {
				AMFCommHandler.Logger.Error("[SCTP]error to close: " + err.Error())
			}
		} else {
			rcvInfo = tmpInfo
		}

		rcvInfo.PPID = NGAP_PPID // NGAP_PPID is 0x3c000000

		if err := conn.SetDefaultSentParam(rcvInfo); err != nil {
			AMFCommHandler.Logger.Error("[SCTP]Fail to accept: " + err.Error())
			if err = conn.Close(); err != nil {
				AMFCommHandler.Logger.Error("[SCTP]error to close: " + err.Error())
			}
			continue
		} else {
			AMFCommHandler.Logger.Info("[SCTP]Set default sent param successfully")
			//log.Printf("Set default sent param[value: %+v] successfully", rcvInfo)
		}

		if err := conn.SubscribeEvents(sctp.SCTP_EVENT_DATA_IO); err != nil {
			AMFCommHandler.Logger.Error("[SCTP]Fail to accept: " + err.Error())
			if err = conn.Close(); err != nil {
				AMFCommHandler.Logger.Error("[SCTP]error to close: " + err.Error())
			}
			continue
		} else {
			AMFCommHandler.Logger.Info("[SCTP]Subscribe SCTP event DATA_IO successfully")
		}

		if err := conn.SetReadBuffer(int(readBufSize)); err != nil {
			AMFCommHandler.Logger.Error("[SCTP]Fail to accept: " + err.Error())
			if err = conn.Close(); err != nil {
				AMFCommHandler.Logger.Error("[SCTP]error to close: " + err.Error())
			}
			continue
		} else {
			AMFCommHandler.Logger.Info("[SCTP]Set read buffer to " + strconv.Itoa(int(readBufSize)) + " bytes")
		}

		AMFCommHandler.Logger.Info("[SCTP] SCTP Accept from: " + conn.RemoteAddr().String())

		connections.Store(conn, conn)

		go func() {
			for {
				buf := make([]byte, readBufSize)

				n, rcvInfo, err := conn.SCTPRead(buf)
				if err != nil {
					if err == io.EOF || err == io.ErrUnexpectedEOF {
						AMFCommHandler.Logger.Info("[SCTP]Read EOF from client")
						break
					} else {
						AMFCommHandler.Logger.Error("[SCTP]read from connection[addr: " + conn.RemoteAddr().String() + "] error: " + err.Error())
						break
					}
				}

				if rcvInfo == nil || rcvInfo.PPID != NGAP_PPID {
					AMFCommHandler.Logger.Error("[SCTP]Received SCTP PPID != 60, discard this packet")
					continue
				}
				AMFCommHandler.Logger.Debug("[SCTP]Read " + strconv.Itoa(n) + " bytes")
				AMFCommHandler.Logger.Debug("[SCTP]Packet content: " + hex.Dump(buf[:n]))

				handler(conn, buf[0:n])
			}

			// if AMF call Stop() (terminate?!), then conn.Close() will return "bad file descriptor" error
			// because conn has been closed inside Stop()
			if err := conn.Close(); err != nil && err.Error() != "bad file descriptor" {
				AMFCommHandler.Logger.Error("[SCTP]error to close: " + err.Error())
			}
			connections.Delete(conn)
		}()

	}

}

func Terminate() {
	AMFCommHandler.Logger.Info("[SCTP]Close SCTP server")
	if err := sctpListener.Close(); err != nil {
		AMFCommHandler.Logger.Error("[SCTP]SCTP server close error: " + err.Error())
	}

	connections.Range(func(key, value interface{}) bool {
		conn := value.(net.Conn)
		if err := conn.Close(); err != nil {
			AMFCommHandler.Logger.Error("Conn close error: " + err.Error())
		}
		return true
	})

	AMFCommHandler.Logger.Info("[SCTP]SCTP server closed")
}

func Send2RAN(ran *models.AMFRan, msg []byte) {
	if ran == nil {
		AMFCommHandler.Logger.Error("[AMF]ran is nil")
		return
	}
	if len(msg) == 0 {
		AMFCommHandler.Logger.Error("[AMF]msg is nil")
		return
	}

	if length, err := ran.Conn.Write(msg); err != nil {
		AMFCommHandler.Logger.Error("[AMF]send to ran err: " + err.Error())
		return
	} else {
		AMFCommHandler.Logger.Debug("send " + strconv.Itoa(length) + " bytes")
	}
	return
}

//TO-DO: 将报文发送至UE，与send2RAN区别在于首先获取对应ue的ran信息，如果没有则报错
func send2UE() {
	return
}
