package context

import "github.com/wmnsk/go-pfcp/ie"

type PFCPSessionContext struct {
	PDRs       map[uint16]*PDR
	NodeID     string
	LocalSEID  uint64
	RemoteSEID uint64
}

var pfcpMap map[*PFCPSessionContext]string /*创建集合 */
//var pdrMap map[uint16]*PDR

func NewPfcpContext(NodeId string, SEID uint64) (pfcpcontext *PFCPSessionContext){
	pfcpcontext = new(PFCPSessionContext)
	pfcpcontext.NodeID = NodeId
	pfcpcontext.LocalSEID = SEID

	pfcpMap = make(map[*PFCPSessionContext]string)
	pfcpMap[pfcpcontext] = NodeId
	return pfcpcontext
}

func NewPdr(pdrid uint16) (pdr *PDR){
	pdr = new(PDR)
	pdr.PDRID = pdrid
	pdr.Precedence = 1
	pdr.PDI = PDI{
		SourceInterface: ie.SrcInterfaceAccess,
		LocalFTeid: 0x11111111,
		NetworkInstance: "some.instance.example",
		UEIPAddress: "127.0.0.1",
		SDFFilter: "aaaaaaaa",
		ApplicationID: "https://github.com/wmnsk/go-pfcp/",
	}
	return pdr
}

