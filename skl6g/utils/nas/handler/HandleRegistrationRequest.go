package handler

import "C"
import (
	"encoding/hex"
	"errors"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/utils"
	"strconv"
	"strings"
)

//如果网络接受初始注册请求，则 AMF 应向 UE 发送 REGISTRATION ACCEPT 消息。
//对于每个信息元素：5GMM 能力，S1UE 网络能力和 UE 安全能力，AMF 应将从 UE 接收的所有八位字节存储
//在 REGISTRATION REQUEST 消息中，直到为相应信息元素定义的最大长度。
//注 1：该信息在 AMF 间切换期间被转发到新的 AMF，或者在系统间切换到 S1 模式期间被转发到
//新的 MME。

//AMF 应在 REGISTRATION ACCEPT 消息中分配和包括 TAI 列表作为 UE 注册的注册区域。 AMF 不应分配包
//含 NB-N1 模式中的跟踪区域和不处于 NB-N1 模式的跟踪区域的 TAI 列表。一旦接收到 REGISTRATION
//ACCEPT 消息，UE 将删除其旧的 TAI 列表并存储接收的 TAI 列表。如果通过非 3GPP 接入接收到
//REGISTRATION REQUEST 消息，则 AMF 应仅包括 TAI 列表中的 N3GPP TAI。

//AMF 可以在 REGISTRATION ACCEPT 消息中的服务区域列表 IE 中包括服务区域限制。一旦接收到具有服务
//区域限制的 REGISTRATION ACCEPT 消息，UE 将按照子条款 5.3.5 中的描述起作用。

//AMF 应包括 LADN 信息，该信息包括所确定的 UE 的 LADN DNN 和在 REGISTRATION ACCEPT 消息的
//LADN 信息 IE 中的当前注册区域中可用的 LADN 服务区域。

//UE 在接收到具有 LADN 信息的 REGISTRATION ACCEPT 消息时，应存储接收的 LADN 信息。如果存在一个
//或多个 LADN DNN，其包括在 REGISTRATION REQUEST 消息的 LADN 指示 IE 中并且不包括在
//REGISTRATION ACCEPT 消息的 LADN 信息 IE 中，则 UE 认为这样的 LADN DNN 在当前注册区域中不可
//用。

//5G-GUTI 重新分配应是初始注册程序的一部分。在初始注册过程期间，如果 AMF 尚未通过通用 UE 配置更新
//过程分配新的 5G-GUTI，则 AMF 应在 REGISTRATION ACCEPT 消息中包括新分配的 5G-GUTI 以及分配的
//TAI 列表。

//如果在 REGISTRATION ACCCEPT 消息中包含 5G-GUTI 或 SOR 透明容器 IE，则 AMF 应启动定时器 T3550 并
//按照子条款 5.1.3.2.3.3 中的描述进入 5GMM-COMMON-PROCEDURE-INITIATED 状态。

//仅当 REGISTRATION REQUEST 消息是通过 3GPP 接入发送时，AMF 才应在 REGISTRATION ACCEPT 消息
//中包括 T3512 值 IE。

//仅当针对非 3GPP 接入发送了 REGISTRATION REQUEST 消息时，AMF 才应在 REGISTRATION ACCEPT 消
//息中包括非 3GPP 注销定时器值 IE。

//收到 REGISTRATION COMPLETE 消息后，AMF 应停止定时器 T3550 并切换到 5GMM-REGISTERED 状态。
//如果在 REGISTRATION ACCEPT 消息中发送，则 5G-GUTI 应被视为有效。

//如果5GS 更新类型 IE 包含在 REGISTRATION REQUEST 消息中，视情况判断。

//AMF 应在 REGISTRATION ACCEPT 消息中包含 5GS 注册结果 IE。

//AMF 应包括当前 PLMN 的允许 NSSAI，并且如果 UE 包括所请求的 NSSAI，则应在 REGISTRATION
//ACCEPT 消息中包括来自 UE 的所请求的 NSSAI 中包含的允许的 NSSAI 的映射的 S-NSSAI（如果可用）。
//REGISTRATION REQUEST 消息和 AMF 允许所请求的 NSSAI 中的一个或多个 S-NSSAI。 AMF 还可以在
//REGISTRATION ACCEPT 消息中包括被拒绝的 NSSAI。被拒绝的 NSSAI 包含 S-NSSAI，其被包括在所请求的
//NSSAI 中但被与拒绝原因相关联的网络拒绝。

//在以下情况下，AMF 可以在 REGISTRATION ACCEPT 消息中包括用于当前 PLMN 的新配置的 NSSAI：
//a）REGISTRATION REQUEST 消息不包括所请求的 NSSAI;

//b）REGISTRATION REQUEST 消息包括所请求的 NSSAI，其包含在服务 PLMN 中无效的 S-NSSAI;

//c）REGISTRATION REQUEST 消息包括所请求的包含具有错误映射的 S-NSSAI 的 S-NSSAI 的 NSSAI;
//要么

//d）REGISTRATION REQUEST 消息包括网络分片指示 IE，其中默认配置的 NSSAI 指示位设置为“从默
//认配置的 NSSAI 创建的请求的 NSSAI”。

//如果当前 PLMN 的新配置的 NSSAI 包括在 REGISTRATION ACCEPT 消息中，则 AMF 还应包括用于当前
//PLMN 的配置的 NSSAI 的映射的 S-NSSAI（如果在 REGISTRATION ACCEPT 消息中可用）。在这种情况下，
//AMF 应启动定时器 T3550，并进入 5.1.3.2.3.3 中所述的状态 5GMM-COMMON-PROCEDURE-INITIATED。

//如果 UDM 已经指示用于网络切片的订阅数据已经改变，则 AMF 将包括网络切片指示 IE，其中网络切片订阅
//改变指示被设置为 REGISTRATION ACCEPT 消息中的“Network slicing subscription changed”。在这种情况下，
//AMF 应启动定时器 T3550，并进入 5.1.3.2.3.3 中所述的状态 5GMM-COMMON-PROCEDURE-INITIATED。

//目前只处理RegistrationRequest中的明文IE部分，见TS 24.501 4.4.6
func HandleRegistrationRequest(ue *models.AMFUe, accessType models.AccessType, procedureCode C.long, plainMsg C.struct_DecodeStruct) error {
	AMFHandler.Logger.Info("[NAS]handle Registration Request")

	if ue == nil {
		AMFHandler.Logger.Error("[NAS]UE context is nil")
		return errors.New("UE context is nil")
	}

	registrationRequest := plainMsg.paramRegistrationRequest

	//todo: 当registration request包含NAS container IE的时候，应该进行解密处理。见TS 24 501 8.2.6.21，TS 24 501 4.4.6

	//todo: 向ue.RegistrationRequest中存入RegistrationRequest消息
	//ue.RegistrationRequest = registrationRequest // 深拷贝才对

	//todo: 处理Request NSSAI

	//获取对应的NgKsi TS 24 501 9.11.3.32
	NgKsi := uint8(registrationRequest.ngKSI)
	tsc := NgKsi >> 3
	switch tsc {
	case 0x00:
		ue.NgKsi.Tsc = models.NATIVE
	case 0x01:
		ue.NgKsi.Tsc = models.MAPPED
	}
	ue.NgKsi.Ksi = int32(NgKsi & 0x07)
	//TS 24 501 9.11.3.32 : TSC does not apply for NAS key set identifier value "111"
	if ue.NgKsi.Ksi == 7 {
		ue.NgKsi.Tsc = models.NATIVE
	}

	//获取对应的5GS mobile identity TS 24 501 9.11.3.4
	//todo 其他mobile id的存储和使用
	fiveGSMobileIdentityType := uint8(registrationRequest.identityType)
	switch fiveGSMobileIdentityType {
	case utils.FiveGSMobileIdentityNoIdentity:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is NoIdentity")
		return errors.New("Not Supported 5GSMobileIdentityType")
	case utils.FiveGSMobileIdentitySUCI: //todo 测试解析结果
		// TS 24.501 9.11.3.4
		// suci(imsi) = "suci-0-${mcc}-${mnc}-${routingIndentifier}-${protectionScheme}-${homeNetworkPublicKeyIdentifier}-${schemeOutput}"
		// suci(nai) = "nai-${naiString}"
		var supiFormat = uint8(registrationRequest.supiFormat)
		if supiFormat == utils.SupiFormatNetworkSpecificIdentifier || supiFormat == utils.SupiFormatGCI || supiFormat == utils.SupiFormatGLI {
			//todo 支持其他supiFormat
			AMFHandler.Logger.Error("[NAS]supiFormat is unsupported")
			return errors.New("Not Supported supiFormat")
		} else {
			//supi format is IMSI
			//todo 解码后的registrationRequest结构似乎有问题，缺少SchemeOutput和supiformat
			var SchemeOutput = []byte{0x00, 0x00, 0x00, 0x00, 0x05} //MSIN似乎C的decode里面还没有

			//Plmn(MCC + MNC), MCC string, MNC string
			var mcc = uint(registrationRequest.mcc)
			var mnc = uint(registrationRequest.nnc)
			ue.PlmnId.Mcc = strconv.FormatUint(uint64(mcc), 16)
			ue.PlmnId.Mnc = strconv.FormatUint(uint64(mnc), 16)

			//Routing Indicator
			var routingIndicator = strconv.FormatUint(uint64(registrationRequest.routingIndicator), 16)

			//Protection Scheme Id
			var protectionSchemeId = strconv.FormatUint(uint64(registrationRequest.protectionSchemeId), 16)

			//Home Network Public Key Identifier
			var homeNetworkPKI = strconv.FormatUint(uint64(registrationRequest.homeNetworkPKI), 16)

			//Scheme Output
			var schemeOutput string
			if protectionSchemeId == strconv.Itoa(utils.ProtectionSchemeIdentifierNullScheme) {
				//获取MSIN
				schemeOutput = hex.EncodeToString(SchemeOutput)
			} else {
				schemeOutput = hex.EncodeToString(SchemeOutput) //todo 不同PSI的话，有不同的处理方式
			}
			//Suci
			ue.Suci = strings.Join([]string{"suci", "0", ue.PlmnId.Mcc, ue.PlmnId.Mnc, routingIndicator, protectionSchemeId, homeNetworkPKI, schemeOutput}, "-")
		}
		AMFHandler.Logger.Debug("[NAS]SUCI = " + ue.Suci)
	case utils.FiveGSMobileIdentity5GGUTI:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is 5G GUTI")
		return errors.New("Not Supported 5GSMobileIdentityType")
	case utils.FiveGSMobileIdentityIMEI:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is IMEI")
		return errors.New("Not Supported 5GSMobileIdentityType")
	case utils.FiveGSMobileIdentityIMEISV:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is IMEISV")
		return errors.New("Not Supported 5GSMobileIdentityType")
	case utils.FiveGSMobileIdentityMACADDRESS:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is MAC address")
		return errors.New("Not Supported 5GSMobileIdentityType")
	default:
		AMFHandler.Logger.Error("[NAS]5GSMobileIdentityType is UNKNOWN")
		return errors.New("Not Supported 5GSMobileIdentityType")
	}

	//todo 检查ue的tai是不是在amf的supportTaiList中,否则registration reject

	//UE security capability
	ue.SecurityCapability5GEA = uint8(registrationRequest.ueSecurityCapabilitySet1)
	ue.SecurityCapability5GIA = uint8(registrationRequest.ueSecurityCapabilitySet2)
	ue.SecurityCapabilityEEA = uint8(registrationRequest.ueSecurityCapabilitySet3)
	ue.SecurityCapabilityEIA = uint8(registrationRequest.ueSecurityCapabilitySet4)

	//todo 如果ue的Served AMF changed，TS 23 502 4.2.2.2 step 4

	//TS 23 501 4.2.2.2.2 step 1:
	//如果UE正在发送注册请求消息作为初始NAS消息且UE需要发送非明文IE，则应包括NAS消息容器，请参阅TS 24 501中的 4.4.6 节。如果UE不需要发送非明文IE，则UE将发送不包含NAS消息容器的注册请求消息。
	//如果UE没有有效的5G NAS安全上下文，则UE将发送注册请求消息而不包括NAS消息容器。 UE将在步骤9b中作为安全模式完成消息的一部分发送的NAS消息容器中包括整个注册请求消息（即包含明文IE和非明文IE）。
	if ue.NASFSM.Current() == "Deregistered" { //todo 可以先试试不判断行不行
		//启动AUTH过程
		err := ue.NASFSM.Event("StartAuth", ue, ue.NASFSM.Current())
		if err != nil {
			AMFHandler.Logger.Error("[NAS]FSM error: " + err.Error())
			return err
		}
	}

	//todo: 支持更多的注册类型
	ue.FiveGSRegistrationType = uint8(registrationRequest.fiveGSRegistrationType)
	switch ue.FiveGSRegistrationType {
	case utils.FiveGSRegistrationInitialRegistration:
		AMFHandler.Logger.Debug("[NAS]Registration Type = InitialRegistration")
		if err := handleInitialRegistration(ue, accessType, procedureCode, plainMsg); err != nil {
			return err
		}
	case utils.FiveGSRegistrationMobilityRegistrationUpdating:
		AMFHandler.Logger.Debug("[NAS]Registration Type = MobilityRegistrationUpdating")
		return errors.New("unsupported Registration Type")
	case utils.FiveGSRegistrationPeriodicRegistrationUpdating:
		AMFHandler.Logger.Debug("[NAS]Registration Type = PeriodicRegistrationUpdating")
		return errors.New("unsupported Registration Type")
	case utils.FiveGSRegistrationEmergencyRegistration:
		AMFHandler.Logger.Debug("[NAS]Registration Type = EmergencyRegistration")
		return errors.New("unsupported Registration Type")
	case utils.FiveGSRegistrationReserved:
		AMFHandler.Logger.Debug("[NAS]Registration Type = Reserved")
		return errors.New("unsupported Registration Type")
	default:
		AMFHandler.Logger.Debug("[NAS]Registration Type = others, changed it to InitialRegistration ")
		ue.FiveGSRegistrationType = utils.FiveGSRegistrationInitialRegistration
	}

	return nil
}

func handleInitialRegistration(ue *models.AMFUe, accessType models.AccessType, procedureCode C.long, plainMsg C.struct_DecodeStruct) error {
	AMFHandler.Logger.Info("[NAS]handle InitialRegistration")

	//TS 23 502 4.2.2.2.2 step 1:
	//todo 现在没有 Last Visited Registered TAI这个参数，暂时不写。
	//todo MICO相关的也不处理
	//todo DRX参数相关的也暂时不处理
	//todo LADN请求信息相关处理

	//Registration with AMF re-allocation TS 23 502 4.2.2.2.3

	//AMF向UDM请求UE的slice selection subscription数据，即：SubscribedNSSAI和defaultNssai
	if len(ue.SubscribedNssai) == 0 {
		getSubScribedNssai(ue)
	}

	//AMF解决Inital Registration中的RequestNssai问题，即向NSSF请求获取对应数据
	if len(ue.RequestNssai) == 0 {
		//选择SubscribedNssai中的default作为AllowedNssai吧
		if ue.AllowedNssai.AccessType == accessType {
			if len(ue.AllowedNssai.AllowedSnssaiList) == 0 {
				for _, subscribedSnssai := range ue.SubscribedNssai {
					if subscribedSnssai.DefaultIndication {
						allowedSNssai := models.AllowedSnssai{
							AllowedSnssai: *subscribedSnssai.SubscribedSnssai,
						}
						ue.AllowedNssai.AllowedSnssaiList = append(ue.AllowedNssai.AllowedSnssaiList, allowedSNssai)
					}
				}
			}
		}
	} else {
		//todo 向NSSF请求获取对应数据
		AMFHandler.Logger.Error("[NAS]Unsupported RequestNssai IE")
	}

	//处理inital Registration中的5GMM capabilities参数，直接存储。如果没有，则报错
	if ue.RegistrationRequest.mmCapabilityNum != nil {
		ue.FiveGMMCapability.Length = int(ue.RegistrationRequest.mmCapabilityNum)
		octet1 := uint8(ue.RegistrationRequest.mmCapabilitySet1)
		octet2 := uint8(ue.RegistrationRequest.mmCapabilitySet2)
		octet3 := uint8(ue.RegistrationRequest.mmCapabilitySet3)
		ue.FiveGMMCapability.Octet[0] = octet1
		ue.FiveGMMCapability.Octet[1] = octet2
		ue.FiveGMMCapability.Octet[2] = octet3
	} else {
		AMFHandler.Logger.Error("[NAS]Lack of 5GMMCapability IE")
		return errors.New("lack of 5GMMCapability IE")
	}

	//TS 23 502 step 10: 如果ue的AMF改变的话，则old AMF发送Namf_Communication_RegistrationCompleteNotify到new AMF
	if ue.ServingAmfChanged {
		//todo old AMF发送Namf_Communication_RegistrationCompleteNotify到new AMF
	}

	// TS 23 502 step 11: 获取ue的PEI，如果不存在，AMF发送IdentityRequest给UE
	// 对于accessType = 3gpp而言，pei就是imei或者imeisv；理论上会在Security Mode过程中获取
	if len(ue.Pei) == 0 {
		//todo AMF发送IdentityRequest给UE
	}

	//todo TS 23 502 step 14:
	// If the AMF has changed since the last Registration procedure,
	// or if the UE provides a SUPI which doesn't refer to a valid context in the AMF,
	// or if the UE registers to the same AMF it has already registered to a non-3GPP access
	// (i.e. the UE is registered over a non-3GPP access and initiates this Registration procedure to add a 3GPP access),
	// the new AMF registers with the UDM using Nudm_UECM_Registration for the access to be registered
	// (and subscribes to be notified when the UDM deregisters this AMF).
	// If the AMF does not have subscription data for the UE, the AMF retrieves
	// the Access and Mobility Subscription data,
	// SMF Selection Subscription data,
	// UE context in SMF data and LCS mobile origination using Nudm_SDM_Get.
	if ue.ServingAmfChanged || (ue.NASFSM.Current() == "Registered" && ue.AccessType[models.NON_3_GPP_ACCESS] == true) || !ue.ContextValid {
		if err1 := getAMSubscriptionData(ue); err1 != nil {
			AMFHandler.Logger.Error("[NAS]getAMSubscriptionData Failed")
			return errors.New("getAMSubscriptionData Failed")
		}
		if err2 := getSMFSubscriptionData(ue); err2 != nil {
			AMFHandler.Logger.Error("[NAS]getSMFSubscriptionData Failed")
			return errors.New("getSMFSubscriptionData Failed")
		}
		if err3 := getUEContextInSMFData(ue); err3 != nil {
			AMFHandler.Logger.Error("[NAS]UEContextInSMFData Failed")
			return errors.New("getUEContextInSMFData Failed")
		}
		if err4 := getLCSMobileOriginatedData(ue); err4 != nil {
			AMFHandler.Logger.Error("[NAS]getLCSMobileOriginatedData Failed")
			return errors.New("getLCSMobileOriginatedData Failed")
		}

		//todo TS 23 502 step 14a: the new AMF sends a separate Nudm_UECM_Registration to update UDM with Access Type

		//todo todo TS 23 502 step 14c: the AMF subscribes to be notified using Nudm_SDM_Subscribe

	}


	//todo TS 23 502 step 15-16: AMF向PCF获取对应的AM policy


	//todo TS 23 502 step 18: [Conditional] If the new AMF and the old AMF are in the same PLMN,
	// the new AMF sends a UE Context Modification Request to N3IWF/TNGF/W-AGF as specified in TS 29.413 [64].

	//todo TS 23 502 step 20: old amf向UDM发送 Nudm_SDM_unsubscribe取消ue的subscribe数据

	//todo 设置注册区域

	//todo 设置各种Timer

	//注册成功
	ue.NASFSM.Event("InitRegistrationSuccess", ue, ue.NASFSM.Current())

	return nil
}

func getLCSMobileOriginatedData(ue *models.AMFUe) error {
	//todo Use Nudm_SDM_Get.
	return nil
}

func getUEContextInSMFData(ue *models.AMFUe) error {
	//todo Use Nudm_SDM_Get.
	return nil
}

func getSMFSubscriptionData(ue *models.AMFUe) error {
	//todo Use Nudm_SDM_Get.
	return nil
}

func getAMSubscriptionData(ue *models.AMFUe) error {
	//todo Use Nudm_SDM_Get.
	return nil
}

func getSubScribedNssai(ue *models.AMFUe) {
	//todo 向NSSF获取对应的SubScribedNssai和default Nssai
	//目前生成写死的SubScribedNssai信息
	defaultSnssai1 := models.Snssai{Sst: 0x01, Sd: "010203"}
	subscribedSnssai1 := models.SubscribedSnssai{
		SubscribedSnssai: &models.Snssai{
			Sst: defaultSnssai1.Sst,
			Sd:  defaultSnssai1.Sd,
		},
		DefaultIndication: true,
	}
	defaultSnssai2 := models.Snssai{Sst: 0x01, Sd: "112233"}
	subscribedSnssai2 := models.SubscribedSnssai{
		SubscribedSnssai: &models.Snssai{
			Sst: defaultSnssai2.Sst,
			Sd:  defaultSnssai2.Sd,
		},
		DefaultIndication: true,
	}
	defaultSnssai3 := models.Snssai{Sst: 0x01, Sd: "111111"}
	subscribedSnssai3 := models.SubscribedSnssai{
		SubscribedSnssai: &models.Snssai{
			Sst: defaultSnssai3.Sst,
			Sd:  defaultSnssai3.Sd,
		},
		DefaultIndication: true,
	}
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai1)
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai2)
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai3)
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai1)
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai2)
	ue.SubscribedNssai = append(ue.SubscribedNssai, subscribedSnssai3)
}
