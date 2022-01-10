package context

import (
	"log"
	"sync"
)

var seidSMContextMap sync.Map

type SMContext struct {
	Ref string

	LocalSEID  uint64
	RemoteSEID uint64

	//Tunnel    *UPTunnel
	//BPManager *BPManager
	//NodeID(string form) to PFCP Session Context
<<<<<<< HEAD
	PFCPContext map[string]*PFCPSessionContext
}

func GetSMContextBySEID(SEID uint64) (smContext *SMContext) {
=======
	PFCPContext     map[string]*PFCPSessionContext

}


func GetSMContextBySEID (SEID uint64) (smContext *SMContext) {
>>>>>>> smf
	if value, ok := seidSMContextMap.Load(SEID); ok {
		smContext = value.(*SMContext)
	}
	return
}

<<<<<<< HEAD
func NewSMContext(SEID uint64) (sm_context *SMContext) {
=======

func NewSMContext (SEID uint64) (sm_context *SMContext){
>>>>>>> smf
	sm_context = new(SMContext)
	sm_context.LocalSEID = SEID
	seidSMContextMap.Store(SEID, sm_context)

	return sm_context
}

<<<<<<< HEAD
func BuildGtpsession(smfcontext *PFCPSessionContext, upfcontext *PFCPSessionContext) {
	log.Printf("gtp build successful!")
}
=======

func BuildGtpsession(smfcontext *PFCPSessionContext, upfcontext *PFCPSessionContext){
	log.Printf("gtp build successful!")
}
>>>>>>> smf
