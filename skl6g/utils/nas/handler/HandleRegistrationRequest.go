package handler

import "C"
import (
	"errors"
	"source/skl6g/nf_services/amf/models"
	AMFHandler "source/skl6g/nf_services/amf/namf_communication/handler"
	"source/skl6g/utils/nas/utils"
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

	//TO-DO: 当registration request包含NAS container IE的时候，应该进行解密处理。见TS 24.501 8.2.6.21，TS 24.501 4.4.6

	//TO-DO: 向ue.RegistrationRequest中存入RegistrationRequest消息
	//ue.RegistrationRequest = registrationRequest // 深拷贝才对


	//TO-DO: 支持更多的注册类型
	ue.FiveGSRegistrationType = uint8(registrationRequest.fiveGSRegistrationType)
	switch ue.FiveGSRegistrationType {
	case utils.FiveGSRegistrationInitialRegistration:
		AMFHandler.Logger.Debug("[NAS]Registration Type = InitialRegistration")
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



}
