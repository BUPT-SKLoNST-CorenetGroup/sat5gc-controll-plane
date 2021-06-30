package transport

import (
	"fmt"
	"log"
	"net"
	"strconv"
	"time"
	"unsafe"

	"../../../../../../vendor/github.com/wmnsk/go-pfcp/ie"
	"../../../../../../vendor/github.com/wmnsk/go-pfcp/message"
)
type Callback func(hbreq []byte)

func SendPfcpHeartbeatRequest(callback Callback) {
	//var seq uint32 = 1
	hbreq, err := message.NewHeartbeatRequest(   // get heartbeat packet
		seq,
		ie.NewRecoveryTimeStamp(time.Now()),
		ie.NewSourceIPAddress(net.ParseIP("127.0.0.1"), net.ParseIP("2001::1"), 0),
	).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	straddress := &callback
	strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	fmt.Println("connection is", strPiniter)
	intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	var pointer *Callback
	pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	(Callback)(*pointer)(hbreq)
}

func SendPfcpHeartbeatResponse() []byte{
	//var seq uint32 = 1
	hbres, err := message.NewHeartbeatResponse(seq, ie.NewRecoveryTimeStamp(time.Now())).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("send the response messages to the client\n")
	return hbres
}

func SendPfcpAssociationSetupRequest(callback Callback) {
	//var seq uint32 = 1
	hbreq, err := message.NewAssociationSetupRequest(seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewRecoveryTimeStamp(time.Now()),
		ie.NewUPFunctionFeatures(0x01, 0x02),
		ie.NewCPFunctionFeatures(0x3f),
		ie.NewAlternativeSMFIPAddress(net.ParseIP("127.0.0.1"), net.ParseIP("2001::1")),
		ie.NewSMFSetID("go-pfcp.epc.3gppnetwork.org"),
		ie.NewPFCPSessionRetentionInformation(
			ie.NewCPPFCPEntityIPAddress(net.ParseIP("127.0.0.1"), nil),
		),
		ie.NewUEIPAddressPoolInformation(
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
			ie.NewNetworkInstance("some.instance.example"),
		),
		ie.NewGTPUPathQoSControlInformation(
			ie.NewRemoteGTPUPeer(0x0e, "127.0.0.1", "", ie.DstInterfaceAccess, "some.instance.example"),
			ie.NewGTPUPathInterfaceType(1, 1),
			ie.NewQoSReportTrigger(1, 1, 1),
			ie.NewTransportLevelMarking(0x1111),
			ie.NewMeasurementMethod(1, 1, 1),
			ie.NewAveragePacketDelay(10*time.Second),
			ie.NewMinimumPacketDelay(10*time.Second),
			ie.NewMaximumPacketDelay(10*time.Second),
			ie.NewTimer(20*time.Hour),
		),
		ie.NewClockDriftControlInformation(
			ie.NewRequestedClockDriftInformation(1, 1),
			ie.NewTSNTimeDomainNumber(255),
			ie.NewTimeOffsetThreshold(10*time.Second),
			ie.NewCumulativeRateRatioThreshold(0xffffffff),
		),
		ie.NewNFInstanceID([]byte{0x11, 0x11, 0x11, 0x11, 0x22, 0x22, 0x22, 0x22, 0x33, 0x33, 0x33, 0x33, 0x44, 0x44, 0x44, 0x44})).Marshal()

	if err != nil {
		log.Fatal(err)
	}

	straddress := &callback
	strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	fmt.Println("connection is", strPiniter)
	intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	var pointer *Callback
	pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	(Callback)(*pointer)(hbreq)
}

func SendPfcpAssociationSetupResponse() []byte{
	//var seq uint32 = 1
	hbres, err := message.NewAssociationSetupResponse(
		seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewRecoveryTimeStamp(time.Now()),
		ie.NewUPFunctionFeatures(0x01, 0x02),
		ie.NewCPFunctionFeatures(0x3f),
		ie.NewAlternativeSMFIPAddress(net.ParseIP("127.0.0.1"), net.ParseIP("2001::1")),
		ie.NewPFCPASRspFlags(0x01),
		ie.NewUEIPAddressPoolInformation(
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
			ie.NewNetworkInstance("some.instance.example"),
		),
		ie.NewGTPUPathQoSControlInformation(
			ie.NewRemoteGTPUPeer(0x0e, "127.0.0.1", "", ie.DstInterfaceAccess, "some.instance.example"),
			ie.NewGTPUPathInterfaceType(1, 1),
			ie.NewQoSReportTrigger(1, 1, 1),
			ie.NewTransportLevelMarking(0x1111),
			ie.NewMeasurementMethod(1, 1, 1),
			ie.NewAveragePacketDelay(10*time.Second),
			ie.NewMinimumPacketDelay(10*time.Second),
			ie.NewMaximumPacketDelay(10*time.Second),
			ie.NewTimer(20*time.Hour),
		),
		ie.NewClockDriftControlInformation(
			ie.NewRequestedClockDriftInformation(1, 1),
			ie.NewTSNTimeDomainNumber(255),
			ie.NewTimeOffsetThreshold(10*time.Second),
			ie.NewCumulativeRateRatioThreshold(0xffffffff),
		),
		ie.NewNFInstanceID([]byte{0x11, 0x11, 0x11, 0x11, 0x22, 0x22, 0x22, 0x22, 0x33, 0x33, 0x33, 0x33, 0x44, 0x44, 0x44, 0x44})).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("send the response messages to the client\n")
	return hbres
}

func SendPfcpAssociationUpdateRequest(callback Callback) {
	//var seq uint32 = 1
	hbreq, err := message.NewAssociationUpdateRequest(seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewUPFunctionFeatures(0x01, 0x02),
		ie.NewCPFunctionFeatures(0x3f),
		ie.NewPFCPAssociationReleaseRequest(1, 1),
		ie.NewGracefulReleasePeriod(15*time.Minute),
		ie.NewPFCPAUReqFlags(0x01),
		ie.NewAlternativeSMFIPAddress(net.ParseIP("127.0.0.1"), net.ParseIP("2001::1")),
		ie.NewClockDriftControlInformation(
			ie.NewRequestedClockDriftInformation(1, 1),
			ie.NewTSNTimeDomainNumber(255),
			ie.NewTimeOffsetThreshold(10*time.Second),
			ie.NewCumulativeRateRatioThreshold(0xffffffff),
		),
		ie.NewUEIPAddressPoolInformation(
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
			ie.NewNetworkInstance("some.instance.example"),
		),
		ie.NewGTPUPathQoSControlInformation(
			ie.NewRemoteGTPUPeer(0x0e, "127.0.0.1", "", ie.DstInterfaceAccess, "some.instance.example"),
			ie.NewGTPUPathInterfaceType(1, 1),
			ie.NewQoSReportTrigger(1, 1, 1),
			ie.NewTransportLevelMarking(0x1111),
			ie.NewMeasurementMethod(1, 1, 1),
			ie.NewAveragePacketDelay(10*time.Second),
			ie.NewMinimumPacketDelay(10*time.Second),
			ie.NewMaximumPacketDelay(10*time.Second),
			ie.NewTimer(20*time.Hour),
		),
		ie.NewUEIPAddressUsageInformation(
			ie.NewSequenceNumber(0xffffffff),
			ie.NewMetric(0x01),
			ie.NewValidityTimer(10*time.Second),
			ie.NewNumberOfUEIPAddresses(0x01, 4, 0),
			ie.NewNetworkInstance("some.instance.example"),
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	straddress := &callback
	strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	fmt.Println("connection is", strPiniter)
	intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	var pointer *Callback
	pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	(Callback)(*pointer)(hbreq)
}

func SendPfcpAssociationUpdateResponse() []byte{
	//var seq uint32 = 1
	hbres, err := message.NewAssociationUpdateResponse(seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewUPFunctionFeatures(0x01, 0x02),
		ie.NewCPFunctionFeatures(0x3f)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("send the response messages to the client\n")
	return hbres
}

func SendPfcpAssociationReleaseRequest(callback Callback) {
	//var seq uint32 = 1
	hbreq, err := message.NewAssociationReleaseRequest(
		seq, ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org")).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	straddress := &callback
	strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	fmt.Println("connection is", strPiniter)
	intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	var pointer *Callback
	pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	(Callback)(*pointer)(hbreq)
}

func SendPfcpAssociationReleaseResponse() []byte{
	var seq uint32 = 1
	hbres, err := message.NewAssociationReleaseResponse(seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewCause(ie.CauseRequestAccepted)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("send the response messages to the client\n")
	return hbres
}

func SendPfcpSessionEstablishmentRequest(callback Callback) {
	//var seq uint32 = 1
	hbreq, err := message.NewSessionEstablishmentRequest(
		mp, fo, seid, seq, pri,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewFSEID(0x1111111122222222, net.ParseIP("127.0.0.1"), nil),
		ie.NewCreatePDR(
			ie.NewPDRID(0xffff),
			ie.NewPrecedence(0x11111111),
			ie.NewPDI(
				ie.NewSourceInterface(ie.SrcInterfaceAccess),
				ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
				ie.NewNetworkInstance("some.instance.example"),
				ie.NewRedundantTransmissionParametersInPDI(
					ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
					ie.NewNetworkInstance("some.instance.example"),
				),
				ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
				ie.NewTrafficEndpointID(0x01),
				ie.NewSDFFilter("aaaaaaaa", "bb", "cccc", "ddd", 0xffffffff),
				ie.NewApplicationID("https://github.com/wmnsk/go-pfcp/"),
				ie.NewEthernetPDUSessionInformation(0x01),
				ie.NewEthernetPacketFilter(
					ie.NewEthernetFilterID(0xffffffff),
					ie.NewEthernetFilterProperties(0x01),
					ie.NewMACAddress(mac1, mac2, mac3, mac4),
					ie.NewEthertype(0xffff),
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					ie.NewSDFFilter("aaaaaaaa", "bb", "cccc", "ddd", 0xffffffff),
				),
			),
			ie.NewOuterHeaderRemoval(0x01, 0x02),
			ie.NewFARID(0xffffffff),
			ie.NewURRID(0xffffffff),
			ie.NewQERID(0xffffffff),
			ie.NewActivatePredefinedRules("go-pfcp"),
			ie.NewActivationTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewDeactivationTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewMARID(0x1111),
			ie.NewPacketReplicationAndDetectionCarryOnInformation(0x0f),
			ie.NewIPMulticastAddressingInfo(
				ie.NewIPMulticastAddress(net.ParseIP("127.0.0.1"), nil, net.ParseIP("127.0.0.1"), nil),
				ie.NewSourceIPAddress(net.ParseIP("127.0.0.1"), nil, 24),
			),
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
		),
		ie.NewCreateFAR(
			ie.NewFARID(0xffffffff),
			ie.NewApplyAction(0x04),
			ie.NewForwardingParameters(
				ie.NewDestinationInterface(ie.DstInterfaceAccess),
				ie.NewNetworkInstance("some.instance.example"),
				ie.NewRedirectInformation(ie.RedirectAddrIPv4AndIPv6, "127.0.0.1", "2001::1"),
				ie.NewOuterHeaderCreation(0x0100, 0x11223344, "127.0.0.1", "", 0, 0, 0),
				ie.NewTransportLevelMarking(0x1111),
				ie.NewForwardingPolicy("go-pfcp"),
				ie.NewHeaderEnrichment(ie.HeaderTypeHTTP, "name", "value"),
				ie.NewTrafficEndpointID(0x01),
				ie.NewProxying(1, 1),
				ie.NewTGPPInterfaceType(ie.TGPPInterfaceTypeS1U),
				ie.NewDataNetworkAccessIdentifier("go-pfcp"),
			),
			ie.NewDuplicatingParameters(
				ie.NewDestinationInterface(ie.DstInterfaceAccess),
				ie.NewOuterHeaderCreation(0x0100, 0x11223344, "127.0.0.1", "", 0, 0, 0),
				ie.NewTransportLevelMarking(0x1111),
				ie.NewForwardingPolicy("go-pfcp"),
			),
			ie.NewBARID(0xff),
			ie.NewRedundantTransmissionParametersInFAR(
				ie.NewOuterHeaderCreation(0x0100, 0x11223344, "127.0.0.1", "", 0, 0, 0),
				ie.NewNetworkInstance("some.instance.example"),
			),
		),
		ie.NewCreateURR(
			ie.NewURRID(0xffffffff),
			ie.NewMeasurementMethod(1, 1, 1),
			ie.NewReportingTriggers(0x1122),
			ie.NewMeasurementPeriod(10*time.Second),
			ie.NewVolumeThreshold(0x07, 0x3333333333333333, 0x1111111111111111, 0x2222222222222222),
			ie.NewVolumeQuota(0x07, 0xffffffffffffffff, 0xffffffffffffffff, 0xffffffffffffffff),
			ie.NewEventThreshold(0xffffffff),
			ie.NewEventQuota(0xffffffff),
			ie.NewTimeThreshold(0x11111111),
			ie.NewTimeQuota(10*time.Second),
			ie.NewQuotaHoldingTime(10*time.Second),
			ie.NewDroppedDLTrafficThreshold(true, true, 0xffffffffffffffff, 0xffffffffffffffff),
			ie.NewQuotaValidityTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewMonitoringTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewSubsequentVolumeThreshold(0x07, 0x3333333333333333, 0x1111111111111111, 0x2222222222222222),
			ie.NewSubsequentTimeThreshold(0x11111111),
			ie.NewSubsequentVolumeQuota(0x07, 0x3333333333333333, 0x1111111111111111, 0x2222222222222222),
			ie.NewSubsequentTimeQuota(10*time.Second),
			ie.NewSubsequentEventThreshold(0xffffffff),
			ie.NewSubsequentEventQuota(0xffffffff),
			ie.NewInactivityDetectionTime(0x11111111),
			ie.NewLinkedURRID(0xffffffff),
			ie.NewMeasurementInformation(0x1f),
			ie.NewTimeQuotaMechanism(ie.BTITCTP, 10*time.Second),
			ie.NewAggregatedURRs(
				ie.NewAggregatedURRID(0xffffffff),
				ie.NewMultiplier(0xffffffffffffffff, 0x11223344),
			),
			ie.NewFARID(0xffffffff),
			ie.NewEthernetInactivityTimer(10*time.Second),
			ie.NewAdditionalMonitoringTime(
				ie.NewMonitoringTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
				ie.NewSubsequentVolumeThreshold(0x01, 0x1111111111111111, 0, 0),
				ie.NewSubsequentTimeThreshold(0x11111111),
				ie.NewSubsequentVolumeQuota(0x01, 0x1111111111111111, 0, 0),
				ie.NewSubsequentTimeQuota(10*time.Second),
				ie.NewEventThreshold(0xffffffff),
				ie.NewEventQuota(0xffffffff),
			),
			ie.NewNumberOfReports(0x1111),
		),
		ie.NewCreateQER(
			ie.NewQERID(0xffffffff),
			ie.NewQERCorrelationID(0x11111111),
			ie.NewGateStatus(ie.GateStatusOpen, ie.GateStatusOpen),
			ie.NewMBR(0x1111111111, 0x2222222222),
			ie.NewGBR(0x1111111111, 0x2222222222),
			ie.NewPacketRate(0x03, ie.TimeUnitMinute, 0x1122, ie.TimeUnitMinute, 0x3344),
			ie.NewPacketRateStatus(0x07, 0x1111, 0x2222, 0x3333, 0x4444, time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewDLFlowLevelMarking(0x03, 0x1122, 0x3344),
			ie.NewQFI(0x01),
			ie.NewRQI(0x01),
			ie.NewPagingPolicyIndicator(1),
			ie.NewAveragingWindow(0xffffffff),
			ie.NewQERControlIndications(1, 1, 1),
		),
		ie.NewCreateBAR(
			ie.NewBARID(0xff),
			ie.NewDownlinkDataNotificationDelay(100*time.Millisecond),
			ie.NewSuggestedBufferingPacketsCount(0x01),
			ie.NewMTEDTControlInformation(1),
		),
		ie.NewCreateTrafficEndpoint(
			ie.NewTrafficEndpointID(0x01),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewNetworkInstance("some.instance.example"),
			ie.NewRedundantTransmissionParametersInPDI(
				ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
				ie.NewNetworkInstance("some.instance.example"),
			),
			ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
			ie.NewEthernetPDUSessionInformation(0x01),
			ie.NewFramedRoute("go-pfcp"),
			ie.NewFramedRouting(ie.FramedRoutingNone),
			ie.NewFramedIPv6Route("go-pfcp"),
			ie.NewQFI(0x01),
		),
		ie.NewPDNType(ie.PDNTypeIPv4),
		ie.NewFQCSID("127.0.0.1", 1),
		ie.NewUserPlaneInactivityTimer(10*time.Second),
		ie.NewUserID(0x0f, "123451234567890", "123451234567890", "123451234567890", "go-pfcp@github.com"),
		ie.NewTraceInformation("001", "01", "123", []byte{0xde, 0xad, 0xbe, 0xef}, 0xff, []byte{0xde, 0xad, 0xbe, 0xef}, net.ParseIP("127.0.0.1")),
		ie.NewAPNDNN("some.apn.example"),
		ie.NewCreateMAR(
			ie.NewMARID(0x1111),
			ie.NewSteeringFunctionality(ie.SteeringFunctionalityATSSSLL),
			ie.NewSteeringMode(ie.SteeringModeActiveStandby),
			ie.NewTGPPAccessForwardingActionInformation(
				ie.NewFARID(0xffffffff),
				ie.NewWeight(0x01),
				ie.NewPriority(ie.PriorityActive),
				ie.NewURRID(0xffffffff),
			),
			ie.NewNonTGPPAccessForwardingActionInformation(
				ie.NewFARID(0xffffffff),
				ie.NewWeight(0x01),
				ie.NewPriority(ie.PriorityActive),
				ie.NewURRID(0xffffffff),
			),
		),
		ie.NewPFCPSEReqFlags(0x01),
		ie.NewCreateBridgeInfoForTSC(1),
		ie.NewCreateSRR(
			ie.NewSRRID(255),
			ie.NewAccessAvailabilityControlInformation(
				ie.NewRequestedAccessAvailabilityInformation(1),
			),
			ie.NewQoSMonitoringPerQoSFlowControlInformation(
				ie.NewQFI(0x01),
				ie.NewRequestedQoSMonitoring(1, 1, 1),
				ie.NewReportingFrequency(1, 1, 1),
				ie.NewPacketDelayThresholds(0x07, 0x11111111, 0x22222222, 0x33333333),
				ie.NewMinimumWaitTime(10*time.Second),
				ie.NewMeasurementPeriod(10*time.Second),
			),
		),
		ie.NewProvideATSSSControlInformation(
			ie.NewMPTCPControlInformation(1),
			ie.NewATSSSLLControlInformation(1),
			ie.NewPMFControlInformation(1),
		),
		ie.NewRecoveryTimeStamp(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
		ie.NewSNSSAI(0x11, 0x223344),
		ie.NewProvideRDSConfigurationInformation(
			ie.NewRDSConfigurationInformation(0x01),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	straddress := &callback
	strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	fmt.Println("connection is", strPiniter)
	intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	var pointer *Callback
	pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	(Callback)(*pointer)(hbreq)
}

func SendPfcpSessionEstablishmentResponse()[]byte{
	//var seq uint32 = 1
	hbres, err := message.NewSessionEstablishmentResponse(
		mp, fo, seid, seq, pri,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause),
		ie.NewFSEID(0x1111111122222222, net.ParseIP("127.0.0.1"), nil),
		ie.NewCreatedPDR(
			ie.NewPDRID(0xffff),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
		),
		ie.NewLoadControlInformation(ie.NewSequenceNumber(0xffffffff), ie.NewMetric(0x01)),
		ie.NewOverloadControlInformation(
			ie.NewSequenceNumber(0xffffffff),
			ie.NewMetric(0x01),
			ie.NewTimer(20*time.Hour),
			ie.NewOCIFlags(0x01),
		),
		ie.NewFQCSID("127.0.0.1", 1),
		ie.NewFailedRuleID(ie.RuleIDTypePDR, 0xffff),
		ie.NewCreatedTrafficEndpoint(
			ie.NewTrafficEndpointID(0x01),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
		),
		ie.NewCreatedBridgeInfoForTSC(
			ie.NewDSTTPortNumber(0xffffffff),
			ie.NewNWTTPortNumber(0xffffffff),
			ie.NewTSNBridgeID(mac1),
		),
		ie.NewProvideATSSSControlInformation(
			ie.NewMPTCPControlInformation(1),
			ie.NewATSSSLLControlInformation(1),
			ie.NewPMFControlInformation(1),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("send the response messages to the client\n")
	return hbres
}

func SendPfcpSessionModificationRequest(callback Callback) {
	//var seq uint32 = 1
	hbreq, err := message.NewSessionModificationRequest(
		mp, fo, seid, seq, pri,
		ie.NewFSEID(0x1111111122222222, net.ParseIP("127.0.0.1"), nil),
		ie.NewRemovePDR(
			ie.NewPDRID(0xffff),
		),
		ie.NewRemoveFAR(
			ie.NewFARID(0xffffffff),
		),
		ie.NewRemoveURR(
			ie.NewURRID(0xffffffff),
		),
		ie.NewRemoveQER(
			ie.NewQERID(0xffffffff),
		),
		ie.NewRemoveBAR(
			ie.NewBARID(0xff),
		),
		ie.NewRemoveTrafficEndpoint(
			ie.NewTrafficEndpointID(0x01),
		),
		ie.NewCreatePDR(
			ie.NewPDRID(0xffff),
			ie.NewPrecedence(0x11111111),
			ie.NewPDI(
				ie.NewSourceInterface(ie.SrcInterfaceAccess),
				ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
				ie.NewNetworkInstance("some.instance.example"),
				ie.NewRedundantTransmissionParametersInPDI(
					ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
					ie.NewNetworkInstance("some.instance.example"),
				),
				ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
				ie.NewTrafficEndpointID(0x01),
				ie.NewSDFFilter("aaaaaaaa", "bb", "cccc", "ddd", 0xffffffff),
				ie.NewApplicationID("https://github.com/wmnsk/go-pfcp/"),
				ie.NewEthernetPDUSessionInformation(0x01),
				ie.NewEthernetPacketFilter(
					ie.NewEthernetFilterID(0xffffffff),
					ie.NewEthernetFilterProperties(0x01),
					ie.NewMACAddress(mac1, mac2, mac3, mac4),
					ie.NewEthertype(0xffff),
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					ie.NewSDFFilter("aaaaaaaa", "bb", "cccc", "ddd", 0xffffffff),
				),
			),
			ie.NewOuterHeaderRemoval(0x01, 0x02),
			ie.NewFARID(0xffffffff),
			ie.NewURRID(0xffffffff),
			ie.NewQERID(0xffffffff),
			ie.NewActivatePredefinedRules("go-pfcp"),
			ie.NewActivationTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewDeactivationTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewMARID(0x1111),
			ie.NewPacketReplicationAndDetectionCarryOnInformation(0x0f),
			ie.NewIPMulticastAddressingInfo(
				ie.NewIPMulticastAddress(net.ParseIP("127.0.0.1"), nil, net.ParseIP("127.0.0.1"), nil),
				ie.NewSourceIPAddress(net.ParseIP("127.0.0.1"), nil, 24),
			),
			ie.NewUEIPAddressPoolIdentity("go-pfcp"),
		),
		ie.NewCreateFAR(
			ie.NewFARID(0xffffffff),
			ie.NewApplyAction(0x04),
			ie.NewForwardingParameters(
				ie.NewDestinationInterface(ie.DstInterfaceAccess),
				ie.NewNetworkInstance("some.instance.example"),
				ie.NewRedirectInformation(ie.RedirectAddrIPv4AndIPv6, "127.0.0.1", "2001::1"),
				ie.NewOuterHeaderCreation(0x0100, 0x11223344, "127.0.0.1", "", 0, 0, 0),
				ie.NewTransportLevelMarking(0x1111),
				ie.NewForwardingPolicy("go-pfcp"),
				ie.NewHeaderEnrichment(ie.HeaderTypeHTTP, "name", "value"),
				ie.NewTrafficEndpointID(0x01),
				ie.NewProxying(1, 1),
				ie.NewTGPPInterfaceType(ie.TGPPInterfaceTypeS1U),
				ie.NewDataNetworkAccessIdentifier("go-pfcp"),
			),
			ie.NewDuplicatingParameters(
				ie.NewDestinationInterface(ie.DstInterfaceAccess),
				ie.NewOuterHeaderCreation(0x0100, 0x11223344, "127.0.0.1", "", 0, 0, 0),
				ie.NewTransportLevelMarking(0x1111),
				ie.NewForwardingPolicy("go-pfcp"),
			),
			ie.NewBARID(0xff),
			ie.NewRedundantTransmissionParametersInFAR(
				ie.NewOuterHeaderCreation(0x0100, 0x11223344, "127.0.0.1", "", 0, 0, 0),
				ie.NewNetworkInstance("some.instance.example"),
			),
		),
		ie.NewCreateURR(
			ie.NewURRID(0xffffffff),
			ie.NewMeasurementMethod(1, 1, 1),
			ie.NewReportingTriggers(0x1122),
			ie.NewMeasurementPeriod(10*time.Second),
			ie.NewVolumeThreshold(0x07, 0x3333333333333333, 0x1111111111111111, 0x2222222222222222),
			ie.NewVolumeQuota(0x07, 0xffffffffffffffff, 0xffffffffffffffff, 0xffffffffffffffff),
			ie.NewEventThreshold(0xffffffff),
			ie.NewEventQuota(0xffffffff),
			ie.NewTimeThreshold(0x11111111),
			ie.NewTimeQuota(10*time.Second),
			ie.NewQuotaHoldingTime(10*time.Second),
			ie.NewDroppedDLTrafficThreshold(true, true, 0xffffffffffffffff, 0xffffffffffffffff),
			ie.NewQuotaValidityTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewMonitoringTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewSubsequentVolumeThreshold(0x07, 0x3333333333333333, 0x1111111111111111, 0x2222222222222222),
			ie.NewSubsequentTimeThreshold(0x11111111),
			ie.NewSubsequentVolumeQuota(0x07, 0x3333333333333333, 0x1111111111111111, 0x2222222222222222),
			ie.NewSubsequentTimeQuota(10*time.Second),
			ie.NewSubsequentEventThreshold(0xffffffff),
			ie.NewSubsequentEventQuota(0xffffffff),
			ie.NewInactivityDetectionTime(0x11111111),
			ie.NewLinkedURRID(0xffffffff),
			ie.NewMeasurementInformation(0x1f),
			ie.NewTimeQuotaMechanism(ie.BTITCTP, 10*time.Second),
			ie.NewAggregatedURRs(
				ie.NewAggregatedURRID(0xffffffff),
				ie.NewMultiplier(0xffffffffffffffff, 0x11223344),
			),
			ie.NewFARID(0xffffffff),
			ie.NewEthernetInactivityTimer(10*time.Second),
			ie.NewAdditionalMonitoringTime(
				ie.NewMonitoringTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
				ie.NewSubsequentVolumeThreshold(0x01, 0x1111111111111111, 0, 0),
				ie.NewSubsequentTimeThreshold(0x11111111),
				ie.NewSubsequentVolumeQuota(0x01, 0x1111111111111111, 0, 0),
				ie.NewSubsequentTimeQuota(10*time.Second),
				ie.NewEventThreshold(0xffffffff),
				ie.NewEventQuota(0xffffffff),
			),
			ie.NewNumberOfReports(0x1111),
		),
		ie.NewCreateQER(
			ie.NewQERID(0xffffffff),
			ie.NewQERCorrelationID(0x11111111),
			ie.NewGateStatus(ie.GateStatusOpen, ie.GateStatusOpen),
			ie.NewMBR(0x1111111111, 0x2222222222),
			ie.NewGBR(0x1111111111, 0x2222222222),
			ie.NewPacketRate(0x03, ie.TimeUnitMinute, 0x1122, ie.TimeUnitMinute, 0x3344),
			ie.NewPacketRateStatus(0x07, 0x1111, 0x2222, 0x3333, 0x4444, time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewDLFlowLevelMarking(0x03, 0x1122, 0x3344),
			ie.NewQFI(0x01),
			ie.NewRQI(0x01),
			ie.NewPagingPolicyIndicator(1),
			ie.NewAveragingWindow(0xffffffff),
			ie.NewQERControlIndications(1, 1, 1),
		),
		ie.NewCreateBAR(
			ie.NewBARID(0xff),
			ie.NewDownlinkDataNotificationDelay(100*time.Millisecond),
			ie.NewSuggestedBufferingPacketsCount(0x01),
			ie.NewMTEDTControlInformation(1),
		),
		ie.NewCreateTrafficEndpoint(
			ie.NewTrafficEndpointID(0x01),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewNetworkInstance("some.instance.example"),
			ie.NewRedundantTransmissionParametersInPDI(
				ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
				ie.NewNetworkInstance("some.instance.example"),
			),
			ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
			ie.NewEthernetPDUSessionInformation(0x01),
			ie.NewFramedRoute("go-pfcp"),
			ie.NewFramedRouting(ie.FramedRoutingNone),
			ie.NewFramedIPv6Route("go-pfcp"),
			ie.NewQFI(0x01),
		),
		ie.NewUpdatePDR(
			ie.NewPDRID(0xffff),
			ie.NewOuterHeaderRemoval(0x01, 0x02),
			ie.NewPrecedence(0x11111111),
			ie.NewPDI(
				ie.NewSourceInterface(ie.SrcInterfaceAccess),
				ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
				ie.NewNetworkInstance("some.instance.example"),
				ie.NewRedundantTransmissionParametersInPDI(
					ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
					ie.NewNetworkInstance("some.instance.example"),
				),
				ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
				ie.NewTrafficEndpointID(0x01),
				ie.NewSDFFilter("aaaaaaaa", "bb", "cccc", "ddd", 0xffffffff),
				ie.NewApplicationID("https://github.com/wmnsk/go-pfcp/"),
				ie.NewEthernetPDUSessionInformation(0x01),
				ie.NewEthernetPacketFilter(
					ie.NewEthernetFilterID(0xffffffff),
					ie.NewEthernetFilterProperties(0x01),
					ie.NewMACAddress(mac1, mac2, mac3, mac4),
					ie.NewEthertype(0xffff),
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					ie.NewSDFFilter("aaaaaaaa", "bb", "cccc", "ddd", 0xffffffff),
				),
			),
			ie.NewFARID(0xffffffff),
			ie.NewURRID(0xffffffff),
			ie.NewQERID(0xffffffff),
			ie.NewActivatePredefinedRules("go-pfcp"),
			ie.NewDeactivatePredefinedRules("go-pfcp"),
			ie.NewActivationTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewDeactivationTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewIPMulticastAddressingInfo(
				ie.NewIPMulticastAddress(net.ParseIP("127.0.0.1"), nil, net.ParseIP("127.0.0.1"), nil),
				ie.NewSourceIPAddress(net.ParseIP("127.0.0.1"), nil, 24),
			),
		),
		ie.NewUpdateFAR(
			ie.NewFARID(0xffffffff),
			ie.NewApplyAction(0x04),
			ie.NewUpdateForwardingParameters(
				ie.NewDestinationInterface(ie.DstInterfaceAccess),
				ie.NewNetworkInstance("some.instance.example"),
				ie.NewRedirectInformation(ie.RedirectAddrIPv4AndIPv6, "127.0.0.1", "2001::1"),
				ie.NewOuterHeaderCreation(0x0100, 0x11223344, "127.0.0.1", "", 0, 0, 0),
				ie.NewTransportLevelMarking(0x1111),
				ie.NewForwardingPolicy("go-pfcp"),
				ie.NewHeaderEnrichment(ie.HeaderTypeHTTP, "name", "value"),
				ie.NewPFCPSMReqFlags(0x03),
				ie.NewTrafficEndpointID(0x01),
				ie.NewTGPPInterfaceType(ie.TGPPInterfaceTypeS1U),
				ie.NewDataNetworkAccessIdentifier("go-pfcp"),
			),
			ie.NewUpdateDuplicatingParameters(
				ie.NewDestinationInterface(ie.DstInterfaceAccess),
				ie.NewOuterHeaderCreation(0x0100, 0x11223344, "127.0.0.1", "", 0, 0, 0),
				ie.NewTransportLevelMarking(0x1111),
				ie.NewForwardingPolicy("go-pfcp"),
			),
			ie.NewBARID(0xff),
			ie.NewRedundantTransmissionParametersInFAR(
				ie.NewOuterHeaderCreation(0x0100, 0x11223344, "127.0.0.1", "", 0, 0, 0),
				ie.NewNetworkInstance("some.instance.example"),
			),
		),
		ie.NewUpdateURR(
			ie.NewURRID(0xffffffff),
			ie.NewMeasurementMethod(1, 1, 1),
			ie.NewReportingTriggers(0x1122),
			ie.NewMeasurementPeriod(10*time.Second),
			ie.NewVolumeThreshold(0x07, 0x3333333333333333, 0x1111111111111111, 0x2222222222222222),
			ie.NewVolumeQuota(0x07, 0xffffffffffffffff, 0xffffffffffffffff, 0xffffffffffffffff),
			ie.NewEventThreshold(0xffffffff),
			ie.NewEventQuota(0xffffffff),
			ie.NewTimeThreshold(0x11111111),
			ie.NewTimeQuota(10*time.Second),
			ie.NewQuotaHoldingTime(10*time.Second),
			ie.NewDroppedDLTrafficThreshold(true, true, 0xffffffffffffffff, 0xffffffffffffffff),
			ie.NewQuotaValidityTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewMonitoringTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewSubsequentVolumeThreshold(0x07, 0x3333333333333333, 0x1111111111111111, 0x2222222222222222),
			ie.NewSubsequentTimeThreshold(0x11111111),
			ie.NewSubsequentVolumeQuota(0x07, 0x3333333333333333, 0x1111111111111111, 0x2222222222222222),
			ie.NewSubsequentTimeQuota(10*time.Second),
			ie.NewSubsequentEventThreshold(0xffffffff),
			ie.NewSubsequentEventQuota(0xffffffff),
			ie.NewInactivityDetectionTime(0x11111111),
			ie.NewLinkedURRID(0xffffffff),
			ie.NewMeasurementInformation(0x1f),
			ie.NewTimeQuotaMechanism(ie.BTITCTP, 10*time.Second),
			ie.NewAggregatedURRs(
				ie.NewAggregatedURRID(0xffffffff),
				ie.NewMultiplier(0xffffffffffffffff, 0x11223344),
			),
			ie.NewFARID(0xffffffff),
			ie.NewEthernetInactivityTimer(10*time.Second),
			ie.NewAdditionalMonitoringTime(
				ie.NewMonitoringTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
				ie.NewSubsequentVolumeThreshold(0x01, 0x1111111111111111, 0, 0),
				ie.NewSubsequentTimeThreshold(0x11111111),
				ie.NewSubsequentVolumeQuota(0x01, 0x1111111111111111, 0, 0),
				ie.NewSubsequentTimeQuota(10*time.Second),
				ie.NewEventThreshold(0xffffffff),
				ie.NewEventQuota(0xffffffff),
			),
			ie.NewNumberOfReports(0x1111),
		),
		ie.NewUpdateQER(
			ie.NewQERID(0xffffffff),
			ie.NewQERCorrelationID(0x11111111),
			ie.NewGateStatus(ie.GateStatusOpen, ie.GateStatusOpen),
			ie.NewMBR(0x1111111111, 0x2222222222),
			ie.NewGBR(0x1111111111, 0x2222222222),
			ie.NewPacketRate(0x03, ie.TimeUnitMinute, 0x1122, ie.TimeUnitMinute, 0x3344),
			ie.NewPacketRateStatus(0x07, 0x1111, 0x2222, 0x3333, 0x4444, time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewDLFlowLevelMarking(0x03, 0x1122, 0x3344),
			ie.NewQFI(0x01),
			ie.NewRQI(0x01),
			ie.NewPagingPolicyIndicator(1),
			ie.NewAveragingWindow(0xffffffff),
			ie.NewQERControlIndications(1, 1, 1),
		),
		ie.NewUpdateBARWithinSessionModificationRequest(
			ie.NewBARID(0xff),
			ie.NewDownlinkDataNotificationDelay(100*time.Millisecond),
			ie.NewSuggestedBufferingPacketsCount(0x01),
			ie.NewMTEDTControlInformation(1),
		),
		ie.NewUpdateTrafficEndpoint(
			ie.NewTrafficEndpointID(0x01),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewNetworkInstance("some.instance.example"),
			ie.NewRedundantTransmissionParametersInPDI(
				ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
				ie.NewNetworkInstance("some.instance.example"),
			),
			ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
			ie.NewFramedRoute("go-pfcp"),
			ie.NewFramedRouting(ie.FramedRoutingNone),
			ie.NewFramedIPv6Route("go-pfcp"),
			ie.NewQFI(0x01),
		),
		ie.NewPFCPSMReqFlags(0x03),
		ie.NewQueryURR(
			ie.NewURRID(0xffffffff),
		),
		ie.NewFQCSID("127.0.0.1", 1),
		ie.NewUserPlaneInactivityTimer(10*time.Second),
		ie.NewQueryURRReference(0xffffffff),
		ie.NewTraceInformation("001", "01", "123", []byte{0xde, 0xad, 0xbe, 0xef}, 0xff, []byte{0xde, 0xad, 0xbe, 0xef}, net.ParseIP("127.0.0.1")),
		ie.NewRemoveMAR(
			ie.NewMARID(0x1111),
		),
		ie.NewUpdateMAR(
			ie.NewMARID(0x1111),
			ie.NewSteeringFunctionality(ie.SteeringFunctionalityATSSSLL),
			ie.NewSteeringMode(ie.SteeringModeActiveStandby),
			ie.NewUpdateTGPPAccessForwardingActionInformation(
				ie.NewFARID(0xffffffff),
				ie.NewWeight(0x01),
				ie.NewPriority(ie.PriorityActive),
				ie.NewURRID(0xffffffff),
			),
			ie.NewUpdateNonTGPPAccessForwardingActionInformation(
				ie.NewFARID(0xffffffff),
				ie.NewWeight(0x01),
				ie.NewPriority(ie.PriorityActive),
				ie.NewURRID(0xffffffff),
			),
			ie.NewTGPPAccessForwardingActionInformation(
				ie.NewFARID(0xffffffff),
				ie.NewWeight(0x01),
				ie.NewPriority(ie.PriorityActive),
				ie.NewURRID(0xffffffff),
			),
			ie.NewNonTGPPAccessForwardingActionInformation(
				ie.NewFARID(0xffffffff),
				ie.NewWeight(0x01),
				ie.NewPriority(ie.PriorityActive),
				ie.NewURRID(0xffffffff),
			),
		),
		ie.NewCreateMAR(
			ie.NewMARID(0x1111),
			ie.NewSteeringFunctionality(ie.SteeringFunctionalityATSSSLL),
			ie.NewSteeringMode(ie.SteeringModeActiveStandby),
			ie.NewTGPPAccessForwardingActionInformation(
				ie.NewFARID(0xffffffff),
				ie.NewWeight(0x01),
				ie.NewPriority(ie.PriorityActive),
				ie.NewURRID(0xffffffff),
			),
			ie.NewNonTGPPAccessForwardingActionInformation(
				ie.NewFARID(0xffffffff),
				ie.NewWeight(0x01),
				ie.NewPriority(ie.PriorityActive),
				ie.NewURRID(0xffffffff),
			),
		),
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewPortManagementInformationForTSCWithinSessionModificationRequest(
			ie.NewPortManagementInformationContainer("go-pfcp"),
		),
		ie.NewRemoveSRR(
			ie.NewSRRID(255),
		),
		ie.NewCreateSRR(
			ie.NewSRRID(255),
			ie.NewAccessAvailabilityControlInformation(
				ie.NewRequestedAccessAvailabilityInformation(1),
			),
			ie.NewQoSMonitoringPerQoSFlowControlInformation(
				ie.NewQFI(0x01),
				ie.NewRequestedQoSMonitoring(1, 1, 1),
				ie.NewReportingFrequency(1, 1, 1),
				ie.NewPacketDelayThresholds(0x07, 0x11111111, 0x22222222, 0x33333333),
				ie.NewMinimumWaitTime(10*time.Second),
				ie.NewMeasurementPeriod(10*time.Second),
			),
		),
		ie.NewUpdateSRR(
			ie.NewSRRID(255),
			ie.NewAccessAvailabilityControlInformation(
				ie.NewRequestedAccessAvailabilityInformation(1),
			),
			ie.NewQoSMonitoringPerQoSFlowControlInformation(
				ie.NewQFI(0x01),
				ie.NewRequestedQoSMonitoring(1, 1, 1),
				ie.NewReportingFrequency(1, 1, 1),
				ie.NewPacketDelayThresholds(0x07, 0x11111111, 0x22222222, 0x33333333),
				ie.NewMinimumWaitTime(10*time.Second),
				ie.NewMeasurementPeriod(10*time.Second),
			),
		),
		ie.NewProvideATSSSControlInformation(
			ie.NewMPTCPControlInformation(1),
			ie.NewATSSSLLControlInformation(1),
			ie.NewPMFControlInformation(1),
		),
		ie.NewEthernetContextInformation(
			ie.NewMACAddressesDetected(
				ie.NewCTAG(0x07, 1, 1, 4095),
				ie.NewSTAG(0x07, 1, 1, 4095),
				mac1, mac2, mac3, mac4,
			),
		),
		ie.NewAccessAvailabilityInformation(3, 3),
		ie.NewQueryPacketRateStatusWithinSessionModificationRequest(
			ie.NewQERID(0xffffffff),
		),
		ie.NewSNSSAI(0x11, 0x223344)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	straddress := &callback
	strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	fmt.Println("connection is", strPiniter)
	intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	var pointer *Callback
	pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	(Callback)(*pointer)(hbreq)
}

func SendPfcpSessionModificationResponse()[]byte{
	//var seq uint32 = 1
	hbres, err := message.NewSessionModificationResponse(
		mp, fo, seid, seq, pri,
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause),
		ie.NewCreatedPDR(
			ie.NewPDRID(0xffff),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
		),
		ie.NewCreatedPDR(
			ie.NewPDRID(0xeeee),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
		),
		ie.NewLoadControlInformation(ie.NewSequenceNumber(0xffffffff), ie.NewMetric(0x01)),
		ie.NewOverloadControlInformation(
			ie.NewSequenceNumber(0xffffffff),
			ie.NewMetric(0x01),
			ie.NewTimer(20*time.Hour),
			ie.NewOCIFlags(0x01),
		),
		ie.NewUsageReportWithinSessionModificationResponse(
			ie.NewURRID(0xffffffff),
			ie.NewURSEQN(0xffffffff),
			ie.NewUsageReportTrigger(0xff, 0xff, 0xff),
			ie.NewStartTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewEndTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewVolumeMeasurement(0x3f, 0x1111111111111111, 0x2222222222222222, 0x3333333333333333, 0x4444444444444444, 0x5555555555555555, 0x6666666666666666),
			ie.NewDurationMeasurement(10*time.Second),
			ie.NewTimeOfFirstPacket(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewTimeOfLastPacket(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewUsageInformation(1, 1, 1, 1),
			ie.NewQueryURRReference(0xffffffff),
			ie.NewEthernetTrafficInformation(
				ie.NewMACAddressesDetected(
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					mac1, mac2, mac3, mac4,
				),
				ie.NewMACAddressesRemoved(
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					mac1, mac2, mac3, mac4,
				),
			),
		),
		ie.NewFailedRuleID(ie.RuleIDTypePDR, 0xffff),
		ie.NewAdditionalUsageReportsInformation(0x00ff),
		ie.NewCreatedTrafficEndpoint(
			ie.NewTrafficEndpointID(0x01),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
			ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
		),
		ie.NewCreatedBridgeInfoForTSC(
			ie.NewDSTTPortNumber(0xffffffff),
			ie.NewNWTTPortNumber(0xffffffff),
			ie.NewTSNBridgeID(mac1),
		),
		ie.NewATSSSControlParameters(
			ie.NewMPTCPParameters(
				ie.NewMPTCPAddressInformation(ie.MPTCPProxyTransportConverter, 8080, net.ParseIP("127.0.0.1"), net.ParseIP("2001::1")),
				ie.NewUELinkSpecificIPAddress(net.ParseIP("127.0.0.1"), net.ParseIP("2001::1"), net.ParseIP("127.0.0.1"), net.ParseIP("2001::1")),
			),
			ie.NewATSSSLLParameters(
				ie.NewATSSSLLInformation(1),
			),
			ie.NewPMFParameters(
				ie.NewPMFAddressInformation(net.ParseIP("127.0.0.1"), net.ParseIP("2001::1"), 8080, 8081, mac1, mac2),
			),
		),
		ie.NewUpdatedPDR(
			ie.NewPDRID(0xffff),
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
		),
		ie.NewPacketRateStatusReportWithinSessionModificationResponse(
			ie.NewQERID(0xffffffff),
			ie.NewPacketRateStatus(0x07, 0x1111, 0x2222, 0x3333, 0x4444, time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("send the response messages to the client\n")
	return hbres
}

func SendPfcpSessionDeletionRequest(callback Callback) {
	//var seq uint32 = 1
	hbreq, err := message.NewSessionDeletionRequest(mp, fo, seid, seq, pri).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	straddress := &callback
	strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	fmt.Println("connection is", strPiniter)
	intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	var pointer *Callback
	pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	(Callback)(*pointer)(hbreq)
}

func SendPfcpSessionDeletionResponse() []byte{
	//var seq uint32 = 1
	hbres, err := message.NewSessionDeletionResponse(
		mp, fo, seid, seq, pri,
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause),
		ie.NewLoadControlInformation(ie.NewSequenceNumber(0xffffffff), ie.NewMetric(0x01)),
		ie.NewOverloadControlInformation(
			ie.NewSequenceNumber(0xffffffff),
			ie.NewMetric(0x01),
			ie.NewTimer(20*time.Hour),
			ie.NewOCIFlags(0x01),
		),
		ie.NewUsageReportWithinSessionDeletionResponse(
			ie.NewURRID(0xffffffff),
			ie.NewURSEQN(0xffffffff),
			ie.NewUsageReportTrigger(0xff, 0xff, 0xff),
			ie.NewStartTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewEndTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewVolumeMeasurement(0x3f, 0x1111111111111111, 0x2222222222222222, 0x3333333333333333, 0x4444444444444444, 0x5555555555555555, 0x6666666666666666),
			ie.NewDurationMeasurement(10*time.Second),
			ie.NewTimeOfFirstPacket(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewTimeOfLastPacket(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewUsageInformation(1, 1, 1, 1),
			ie.NewEthernetTrafficInformation(
				ie.NewMACAddressesDetected(
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					mac1, mac2, mac3, mac4,
				),
				ie.NewMACAddressesRemoved(
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					mac1, mac2, mac3, mac4,
				),
			),
		),
		ie.NewAdditionalUsageReportsInformation(0x00ff)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("send the response messages to the client\n")
	return hbres
}

func SendPfcpSessionSetDeletionRequest(callback Callback) {
	//var seq uint32 = 1
	hbreq, err := message.NewSessionSetDeletionRequest(
		seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewFQCSID("127.0.0.1", 1)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	straddress := &callback
	strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	fmt.Println("connection is", strPiniter)
	intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	var pointer *Callback
	pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	(Callback)(*pointer)(hbreq)
}

func SendPfcpSessionSetDeletionResponse() []byte{
	//var seq uint32 = 1
	hbres, err := message.NewSessionSetDeletionResponse(
		seq,
		ie.NewNodeID("", "", "go-pfcp.epc.3gppnetwork.org"),
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("send the response messages to the client\n")
	return hbres
}

func SendPfcpSessionReportRequest(callback Callback) {
	//var seq uint32 = 1
	hbreq, err := message.NewSessionReportRequest(
		mp, fo, seid, seq, pri,
		ie.NewReportType(1, 1, 1, 1),
		ie.NewDownlinkDataReport(
			ie.NewPDRID(0xffff),
			ie.NewDownlinkDataServiceInformation(true, true, 0xff, 0xff),
			ie.NewDLDataPacketsSize(0xffff),
		),
		ie.NewUsageReportWithinSessionReportRequest(
			ie.NewURRID(0xffffffff),
			ie.NewURSEQN(0xffffffff),
			ie.NewUsageReportTrigger(0xff, 0xff, 0xff),
			ie.NewStartTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewEndTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewVolumeMeasurement(0x3f, 0x1111111111111111, 0x2222222222222222, 0x3333333333333333, 0x4444444444444444, 0x5555555555555555, 0x6666666666666666),
			ie.NewDurationMeasurement(10*time.Second),
			ie.NewApplicationDetectionInformation(
				ie.NewApplicationID("https://github.com/wmnsk/go-pfcp/"),
				ie.NewApplicationInstanceID("go-pfcp"),
				ie.NewFlowInformation(ie.FlowDirectionDownlink, "go-pfcp"),
				ie.NewPDRID(0xffff),
			),
			ie.NewUEIPAddress(0x02, "127.0.0.1", "", 0, 0),
			ie.NewTimeOfFirstPacket(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewTimeOfLastPacket(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewUsageInformation(1, 1, 1, 1),
			ie.NewQueryURRReference(0xffffffff),
			ie.NewEventTimeStamp(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			ie.NewEthernetTrafficInformation(
				ie.NewMACAddressesDetected(
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					mac1, mac2, mac3, mac4,
				),
				ie.NewMACAddressesRemoved(
					ie.NewCTAG(0x07, 1, 1, 4095),
					ie.NewSTAG(0x07, 1, 1, 4095),
					mac1, mac2, mac3, mac4,
				),
			),
			ie.NewJoinIPMulticastInformationWithinUsageReport(
				ie.NewIPMulticastAddress(net.ParseIP("127.0.0.1"), nil, net.ParseIP("127.0.0.1"), nil),
				ie.NewSourceIPAddress(net.ParseIP("127.0.0.1"), nil, 24),
			),
			ie.NewLeaveIPMulticastInformationWithinUsageReport(
				ie.NewIPMulticastAddress(net.ParseIP("127.0.0.1"), nil, net.ParseIP("127.0.0.1"), nil),
				ie.NewSourceIPAddress(net.ParseIP("127.0.0.1"), nil, 24),
			),
		),
		ie.NewErrorIndicationReport(
			ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
		),
		ie.NewLoadControlInformation(ie.NewSequenceNumber(0xffffffff), ie.NewMetric(0x01)),
		ie.NewOverloadControlInformation(
			ie.NewSequenceNumber(0xffffffff),
			ie.NewMetric(0x01),
			ie.NewTimer(20*time.Hour),
			ie.NewOCIFlags(0x01),
		),
		ie.NewAdditionalUsageReportsInformation(0x00ff),
		ie.NewPFCPSRReqFlags(0x01),
		ie.NewFSEID(0x1111111122222222, net.ParseIP("127.0.0.1"), nil),
		ie.NewPacketRateStatusReport(
			ie.NewQERID(0xffffffff),
			ie.NewPacketRateStatus(0x07, 0x1111, 0x2222, 0x3333, 0x4444, time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
		),
		ie.NewPortManagementInformationForTSCWithinSessionReportRequest(
			ie.NewPortManagementInformationContainer("go-pfcp"),
		),
		ie.NewSessionReport(
			ie.NewSRRID(255),
			ie.NewAccessAvailabilityControlInformation(
				ie.NewRequestedAccessAvailabilityInformation(1),
			),
			ie.NewQoSMonitoringReport(
				ie.NewQFI(0x01),
				ie.NewQoSMonitoringMeasurement(0x0f, 0x11111111, 0x22222222, 0x33333333),
				ie.NewEventTimeStamp(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
				ie.NewStartTime(time.Date(2019, time.January, 1, 0, 0, 0, 0, time.UTC)),
			),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	straddress := &callback
	strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	fmt.Println("connection is", strPiniter)
	intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	var pointer *Callback
	pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	(Callback)(*pointer)(hbreq)
}

func SendPfcpSessionReportResponse() []byte{
	//var seq uint32 = 1
	hbres, err := message.NewSessionReportResponse(
		mp, fo, seid, seq, pri,
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause),
		ie.NewUpdateBARWithinSessionReportResponse(
			ie.NewBARID(0xff),
			ie.NewDownlinkDataNotificationDelay(100*time.Millisecond),
			ie.NewDLBufferingDuration(30*time.Second),
			ie.NewDLBufferingSuggestedPacketCount(0xffff),
			ie.NewSuggestedBufferingPacketsCount(0x01),
		),
		ie.NewPFCPSRRspFlags(0x01),
		ie.NewFSEID(0x1111111122222222, net.ParseIP("127.0.0.1"), nil),
		ie.NewFTEID(0x01, 0x11111111, net.ParseIP("127.0.0.1"), nil, 0),
		ie.NewAlternativeSMFIPAddress(net.ParseIP("127.0.0.1"), nil)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("send the response messages to the client\n")
	return hbres
}

func SendPfcpPfdManagementRequest(callback Callback) {
	//var seq uint32 = 1
	hbreq, err := message.NewPFDManagementRequest(seq,
		ie.NewApplicationIDsPFDs(
			ie.NewApplicationID("https://github.com/wmnsk/go-pfcp/"),
			ie.NewPFDContext(
				ie.NewPFDContents("aa", "bb", "cc", "dd", "ee", []string{"11", "22"}, []string{"33", "44"}, []string{"55", "66"}),
			),
		)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	straddress := &callback
	strPiniter := fmt.Sprintf("%d", unsafe.Pointer(straddress))
	fmt.Println("connection is", strPiniter)
	intPointer, _ := strconv.ParseInt(strPiniter, 10, 0)
	var pointer *Callback
	pointer = *(**Callback)(unsafe.Pointer(&intPointer))
	(Callback)(*pointer)(hbreq)
}

func SendPfcpPfdManagementResponse() []byte{
	//var seq uint32 = 1
	hbres, err := message.NewPFDManagementResponse(
		seq,
		ie.NewCause(ie.CauseRequestAccepted),
		ie.NewOffendingIE(ie.Cause)).Marshal()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("send the response messages to the client\n")
	return hbres
}