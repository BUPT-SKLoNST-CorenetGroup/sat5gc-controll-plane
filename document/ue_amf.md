# UE注册流程

## UE——AMF协议栈

<img src="./images/wx_20210520160837.png" style="zoom:47%;" />

## UE注册简单流程

1. UE发送Registration Request到(R)AN，消息中包含注册类型、用户标识、UE能力及请求的切片等参数。

2. (R)AN接收到消息，<font color="red">根据用户</font><font color="blue">临时标识或切片</font>选择合适的AMF，如果(R)AN找不到合适的AMF，则将Registration Request发送给缺省AMF，由缺省AMF进行AMF重新选择流程。

3. (R)AN将Registration Request消息转发给AMF。

4. <font color="red">如果Registration Request中携带的是<font color="blue">5G-GUTI</font>，AMF发现不是自己分配的</font>，则会向调用Old AMF请求用户的上下文。

5. Old AMF响应New AMF，返回用户上下文信息。

6. <font color="red">如果UE没有提供<font color="blue">SUPI</font>，也没有从Old AMF处获取到SUPI</font>，AMF向UE发送Identity Request消息请求获取SUPI。

7. UE向AMF返回IdentityResponse消息，消息中包含SUPI。

8. ~~AMF根据SUPI或者SUCI选择一个AUSF，进行用户鉴权。~~

9. ~~AUSF执行对UE的鉴权过程。~~

10. 用户新注册AMF发生改变，则New AMF发送Namf_Communication_RegistrationStatusUpdate消息给Old AMF。

11. AMF向UE发送Identity Request消息，请求获取PEI。UE向AMF返回IdentityResponse消息。

12. ~~AMF向EIR发起PEI检查过程，EIR向AMF返回检查结果响应。~~

    <img src="./images/Snipaste_2021-05-20_15-34-17.png" align="left" style="zoom:67%;" />

13.  ~~New AMF根据SUPI选择UDM。~~

14. ~~a-c. AMF需要向UDM注册并获取签约数据，并订阅签约数据变更通知。~~

14d.~~New AMF向UDM注册成功后，UDM向Old AMF发送Nudm_UECM_DeregistrationNotify通知，携带通知原因值。~~

14e.~~Old AMF向UDM取消签约数据订阅。~~

15．~~如果AMF需要执行接入策略，则选择一个PCF。~~

16．New AMF和PCF进行接入策略交互。

17．如果AMF改变或UE的PDU Session Status与AMF保存的不一致，AMF更新SMF中会话上下文。

18、19. 国内部署不涉及。

21．New AMF向UE发送Registration Accept消息，接受UE发起的注册请求。如果New AMF为UE分配了新的5G-GUTI，一起下发。

21b. 如果UE请求了UE策略，则AMF需要和PCF执行UE策略交互。

21．如果AMF为UE分配了新的5G-GUTI，则UE向New AMF发送Registration Complete消息。

## UE注册流程图

<img src="./images/image003.png" style="zoom:70%;" />

## UE注册详细流程

FROM:TS23.502——4.2.2.2.2General Registration

### 1.UE--->RAN(Send Registration Request)

> UE to (R)AN: AN message (AN parameters, Registration Request (Registration type, SUCI or 5G-GUTI or PEI, [last visited TAI (if available)], Security parameters, [Requested NSSAI], [Mapping Of Requested NSSAI], [Default Configured NSSAI Indication], [UE Radio Capability Update], [UE MM Core Network Capability], [PDU Session status], [List Of PDU Sessions To Be Activated], [Follow-on request], [MICO mode preference], [Requested Active Time], [Requested DRX parameters for E-UTRA and NR], [Requested DRX parameters for NB-IoT], [extended idle mode DRX parameters], [LADN DNN(s) or Indicator Of Requesting LADN Information], [NAS message container], [Support for restriction of use of Enhanced Coverage], [Preferred Network Behaviour], [UE paging probability information], [UE Policy Container (the list of PSIs, indication of UE support for ANDSP and the operating system identifier)] and [UE Radio Capability ID], PEI)).

#### AN parameters(AN要用到的参数)

前提：NG-RAN(Next-Generation RAN)

1. **5G-S-TMSI**(5G-GUTI的缩短形式) or **GUAMI**
2. the Selected **PLMN** ID(or PLMN ID and NID, see TS 23.501 [2], clause 5.30)——编码格式，标识移动设备的运营商
3. **NSSAI**(Network Slice Selection Assistance Information) information
4. Establishment cause(请求建立RRC连接的原因)，AMF要处理此cause
5. IAB-Indication(如果UE是IAB-node accessing 5GS)

#### Registration Request

##### 必要项

###### Registration type

> 1. **Initial Registration**(i.e. the UE is in RM-DEREGISTERED state)
> 2. **Mobility Registration Update**(i.e. the UE is in RM-REGISTERED state and initiates a Registration procedure due to mobility or due to the UE needs to update its capabilities or protocol parameters, or to request a change of the set of network slices it is allowed to use)
> 3. **Periodic Registration Update** (i.e. the UE is in RM-REGISTERED state and initiates a Registration procedure due to the Periodic Registration Update timer expiry, see clause 4.2.2.2.1)
> 4. **Emergency Registration** (i.e. the UE is in limited service state)

四种注册方式——1. 初始注册 2. 移动性注册 3. 周期性注册 4. 紧急注册

###### SUCI or 5G-GUTI or PEI

> 1. When the UE is performing an **Initial Registration** the UE shall indicate its <font color="blue">UE identity</font> in the Registration Request message as follows listed in decreasing order of preference in the case of registration with a PLMN:
>
>    1. a 5G-GUTI mapped from an EPS GUTI, if the UE has a valid EPS GUTI.
>    2. a **native 5G-GUTI** assigned by the PLMN to which the UE is attempting to register, if available;
>    3. a native 5G-GUTI assigned by an equivalent PLMN to the PLMN to which the UE is attempting to register, if available;
>    4. a native 5G-GUTI assigned by any other PLMN, if available.
>
>    NOTE 2: This can also be a 5G-GUTIs assigned via another access type.(也可通过其它接入途径获取)
>
>    5. Otherwise, the UE shall include its SUCI in the Registration Request as defined in TS 33.501 [15].

总之，初始注册需要提供5G-GUTI，没有则提供SUCI

**IF**

​		EPS GUTI，native 5G-GUTI同时存在

**THEN**

​		native 5G-GUTI也要提供作为额外的GUTI

**IF**

​		SUM(native 5G-GUTI)>1

**THEN**

​		按上述次序降序选择

---

> When the UE is performing an **Initial Registration** (i.e., the UE is in RM-DEREGISTERED state) with a native 5G-GUTI then the UE shall indicate the related GUAMI information in the AN parameters. When the UE is performing an Initial Registration with its SUCI, the UE shall not indicate any GUAMI information in the AN parameters.

**IF**

​		 UE在Registration Request中使用native 5G-GUTI

**THEN**

​		UE要在AN parameters中需要标出相关的GUAMI信息

**ELIF**

​		UE在Registration Request中使用SUCI

**THEN**

​		UE要在AN parameters中**不**需要标出相关的GUAMI信息

---

###### Security parameters

> The **Security parameters** are used for Authentication and integrity protection, see TS 33.501 [15].

###### PEI

> The **PEI** may be retrieved in initial registration from the UE as described in clause 4.2.2.2.1.

##### 可选项

###### last visited TAI(Tracking Area identity) (if available)

> If available, the **last visited TAI** shall be included in order to help the AMF produce Registration Area for the UE.

###### Requested NSSAI

> The UE provides **Requested NSSAI** as described in TS 23.501 [2] clause 5.15.5.2.1, and in the case of **Initial Registration** or Mobility Registration Update, the UE includes the **Mapping Of Requested NSSAI** (if available), which is the mapping of each S-NSSAI of the Requested NSSAI to the HPLMN S-NSSAIs, to ensure that the network is able to verify whether the S-NSSAI(s) in the Requested NSSAI are permitted based on the Subscribed S-NSSAIs.

###### Mapping Of Requested NSSAI

如上

###### Default Configured NSSAI Indication

> The UE includes the **Default Configured NSSAI Indication** if the UE is using a Default Configured NSSAI, as defined in TS 23.501 [2].

###### UE Radio Capability Update

>    The UE provides **UE Radio Capability Update** indication as described in TS 23.501 [2].

###### UE MM Core Network Capability

> The **UE MM Core Network Capability** is provided by the UE and handled by AMF as defined in TS 23.501 [2] clause 5.4.4a. The UE includes in the UE MM Core Network Capability an indication if it supports Request Type flag "handover" for PDN connectivity request during the attach procedure as defined in clause 5.17.2.3.1 of TS 23.501 [2]. If the UE supports 'Strictly Periodic Registration Timer Indication', the UE indicates its capability of 'Strictly Periodic Registration Timer Indication' in the UE MM Core Network Capability. If the UE supports CAG, the UE indicates its capability of "CAG supported" in the UE MM Core Network Capability.
>
> The UE may indicate its Service Gap Control Capability in the UE MM Core Network Capability, see TS 23.501 [2] clause 5.31.16.

###### PDU Session status

> The **PDU Session status** indicates the previously established PDU Sessions in the UE. When the UE is connected to the two AMFs belonging to different PLMN via 3GPP access and non-3GPP access then the PDU Session status indicates the established PDU Session of the current PLMN in the UE.

###### List Of PDU Sessions To Be Activated

> In the case of **Mobility Registration Update**, the UE includes in the **List Of PDU Sessions To Be Activated** the PDU Sessions for which there are pending uplink data. When the UE includes the List Of PDU Sessions To Be Activated, the UE shall indicate PDU Sessions only associated with the access the Registration Request is related to. As defined in TS 24.501 [25] the UE shall include always-on PDU Sessions which are accepted by the network in the List Of PDU Sessions To Be Activated even if there are no pending uplink data for those PDU Sessions.
>
> NOTE 3: A PDU Session corresponding to a LADN(Local Area Data Network) is not included in the List Of PDU Sessions To Be Activated when the UE is outside the area of availability of the LADN.

**IF**

​		Registration Type == Mobility Registration Update

**THEN**

​		Registration Request需要List Of PDU Sessions To Be Activated参数

---

###### Follow-on request

> The **Follow-on request** is included when the UE has pending uplink signalling and the UE doesn't include List Of PDU Sessions To Be Activated, or the Registration type indicates the UE wants to perform an Emergency Registration. 

###### MICO mode preference

> The UE includes the **MICO(Mobile Initiated Connection Only) mode preference** and optionally a **Requested Active Time** value if the UE wants to use MICO Mode with Active Time.

###### Requested Active Time

如上

###### Requested DRX parameters for E-UTRA and NR

> In Initial Registration and Mobility Registration Update, UE provides the UE **Requested DRX** parameters, as defined in clause 5.4.5 of TS 23.501 [2].

###### Requested DRX parameters for NB-IoT

###### extended idle mode DRX parameters

> The UE may provide the **extended idle mode DRX parameters** as defined in clause 5.31.7.2 of TS 23.501 [2] to request extended idle mode DRX.

###### LADN DNN(s) or Indicator Of Requesting LADN Information

> The UE may provide either the **LADN DNN(s) or an Indication Of Requesting LADN Information** as described in TS 23.501 [2] clause 5.6.5.

###### NAS message container

> The **NAS message container** shall be included if the UE is sending a Registration Request message as an Initial NAS message and the UE has a valid 5G NAS security context and the UE needs to send non-cleartext IEs, see clause 4.4.6 in TS 24.501 [25]. 
>
> If the UE does not need to send non-cleartext(密文) IEs, the UE shall send a Registration Request message without including the NAS message container.
>
> If the UE does not have a valid 5G NAS security context, the UE shall send the Registration Request message without including the NAS message container. 
>
> The UE shall include the entire Registration Request message (i.e. containing cleartext IEs and non-cleartext IEs) in the NAS message container that is sent as part of the Security Mode Complete message in step 9b.

**IF**

​		1.UE发送Registration Request作为Initial NAS message

​		2.UE有有效的5G NAS security context

​		3.UE需要发送密文

**THEN**

​		Registration Request需要NAS message container参数

**IF**

​		UE不需要发送密文 **||** UE **没**有有效的5G NAS security context

**THEN**

​		Registration Request**不**需要NAS message container参数

---

###### Support for restriction of use of Enhanced Coverage

###### Preferred Network Behaviour

> When the UE is performing an **Initial Registration** or a **Mobility Registration** and if CIoT 5GS Optimisations are supported the UE shall indicate its Preferred Network Behaviour (see TS 23.501 [2] clause 5.31.2). If S1 mode is supported the UE's EPC Preferred Network Behaviour is included in the S1 UE network capabilities in the Registration Request message, see TS 24.501 [25], clause 8.2.6.1.

**IF** 

​		1.UE执行初始化注册或移动性注册

​		2.支持CIoT 5GS Optimisations

**THEN**

​		Registration Request需要Preferred Network Behaviour参数

---

###### UE paging probability information

> The UE may include **UE paging probability information** if it supports the assignment of WUS(Wake-Up Signal) Assistance Information from the AMF (see TS 23.501 [2]).

**IF**

​		UE支持AMF给的WUS Assistance Information

**THEN**

​		Registration Request需要UE paging probability information参数

---

###### UE Policy Container (the list of PSIs, indication of UE support for ANDSP and the operating system identifier)

> NOTE 1:   The **UE Policy Container** and its usage is defined in TS 23.503 [20].

###### UE Radio Capability ID

> If UE supports RACS(Radio Capabilities Signalling optimisation) and has been assigned **UE Radio Capability ID**(s), the UE shall indicate a UE Radio Capability ID as defined in TS 23.501 [2] clause 5.4.4.1a as non-cleartext IE.

**IF**

​		1.UE支持RACS

​		2.已被分配UE Radio Capability ID

**THEN**

​		Registration Request需要UE Radio Capability ID参数

---

### 2.RAN(AMF selection)

> If a 5G-S-TMSI or GUAMI is not included or the 5G-S-TMSI or GUAMI does not indicate a valid AMF the (R)AN, based on (R)AT and Requested NSSAI, if available, selects an AMF
>
>    The (R)AN selects an AMF as described in TS 23.501 [2], clause 6.3.5. If UE is in CM-CONNECTED state, the (R)AN can forward the Registration Request message to the AMF based on the N2 connection of the UE.
>
>    If the (R)AN cannot select an appropriate AMF, it forwards the Registration Request to an AMF which has been configured, in (R)AN, to perform AMF selection.



> AMF选择的具体的规则如下：
>
> 1） 如果UE既没有提供GUAMI或5G-S-TMSI，又没有提供NSSAI信息（如：UE使用SUCI进行注册），则gNB根据RAT类型将Registration Request消息路由到default AMF；
>
> 2） 如果UE提供了GUAMI或5G-S-TMSI，也提供NSSAI信息，如果gNB根据GUAMI或5G-S-TMSI能匹配到合适的AMF，则将Registration Request消息路由到该AMF；如果根据GUAMI或5G-S-TMSI没有匹配到合适的AMF，根据NSSAI信息选择一个AMF，将注册消息路由到该AMF；
>
> 3） 如果消息中UE只提供了NSSAI信息，则根据NSSAI信息选择AMF，并将注册消息路由到该AMF。
>
> 4） 其它匹配不到合适AMF的情况，根据RAT路由到default AMF。
>
> FROM：https://mp.weixin.qq.com/s/ecoDpUbupX2syA3ZggbRpQ

(GUAMI,5G-S-TMSI,NSSAI均由UE提供)

**IF** 

​		GUAMI，5G-S-TMSI，NSSAI均为空;（如：UE使用SUCI进行注册）

**THEN** 

​		gNB根据RAT类型转发Registration Request到default AMF；

 **ELIF ** 

​		GUAMI，5G-S-TMSI中有一个存在，NSSAI存在;

**THEN**

​				**IF**  

​						gNB根据GUAMI或5G-S-TMSI能匹配到AMF;

​				**THEN ** 

​						转发Registration Request到该AMF;

​				**ELIF** 

​						gNB根据GUAMI或5G-S-TMSI未匹配到AMF;

​				**THEN** 

​						根据NSSAI选择AMF并转发Registration Request;

**ELIF** 

​		GUAMI，5G-S-TMSI为空，NSSAI存在;

**THEN**

​		根据NSSAI选择AMF并转发Registration Request;

**ELSE**

​		根据RAT路由到default AMF;

### 3.RAN--->AMF(Send Registration Request)

> (R)AN to new AMF: N2 message (N2 parameters, Registration Request (as described in step 1) and [LTE-M Indication].



> When NG-RAN is used, the N2 parameters include the **Selected PLMN ID** (or PLMN ID and NID, see TS 23.501 [2], clause 5.30), **Location Information and Cell Identity** related to the cell in which the UE is camping, **UE Context Request** which indicates that a UE context including security information needs to be setup at the NG-RAN.
>
> When NG-RAN is used, the N2 parameters shall also include the **Establishment cause** and **IAB-Indication** if the indication is received in AN parameters in step 1.
>
>  Mapping Of Requested NSSAI is provided only if available.

RAN设置并发送**UE Context Request**，对应代码里的UeContextTransferReqData结构体

#### N2 parameters

1. Selected PLMN ID(or PLMN ID and NID, see TS 23.501 [2], clause 5.30，括号里的内容是独立非公共网 FROM：5gcore procedures doc)
2. Location Information and Cell Identity related to the cell in which the UE is camping
3. UE Context Request which indicates that a UE context including security information needs to be setup at the NG-RAN.(UE Context Request指示的是那些需要在NG-RAN这边设置安全信息的UE Context, 我们先忽略这种情况，FROM：5gcore procedures doc)
4. Establishment cause，**若step1中发送了，则要包含**
5. IAB-Indication，**若step1中发送了，则要包含**
6. 若Mapping Of Requested NSSAI**可用**，则要包含

> When the **Establishment cause** is associated with **priority services** (e.g. MPS, MCS), the AMF includes a Message Priority header to indicate priority information. Other NFs relay the priority information by including the Message Priority header in service-based interfaces, as specified in TS 29.500 [17].

注册原因中包含优先级服务

<font color="red">此处未实现</font>

---

> If the Registration type indicated by the UE is **Periodic Registration Update**, then steps 4 to 19 may be omitted.

对于周期性注册，4——19步可跳过

#### Registration Request

##### Preferred Network Behaviour

> If a UE includes a **Preferred Network Behaviour**, this defines the Network Behaviour the UE supports and is expecting to be available in the network as defined in TS 23.501 [2], clause 5.31.2.
>
> If the UE has included the **Preferred Network Behaviour**, and what the UE indicated it supports in Preferred Network Behaviour is incompatible with the network support, the AMF shall reject the Registration Request with an appropriate cause value (e.g. one that avoids retries on this PLMN).

**IF**

​		Registration Request中的**Preferred Network Behaviour**与网络支持不兼容

**THEN**

​		AMF应该以适当的cause值拒绝**Registration Request**

<font color="red">此处未实现</font>

---

##### Follow-on Request & Uplink data status

> If there is a Service Gap timer running in the UE Context in AMF for the UE, and **Follow-on Request** indication or **Uplink data status** is included in the Registration Request message, the AMF shall ignore the Follow-on Request indication and Uplink data status and not perform any of the actions related to the status.

**IF**

​		1.AMF为此UE在其UE Context中运行了Service Gap timer

​		2.Registration Request中有**Follow-on Request** 或**Uplink data status**

**THEN**

​		AMF忽略**Follow-on Request** 和**Uplink data status**，且不执行任何与状态相关的操作

##### UE Radio Capability ID

---

> If the UE has included a **UE Radio Capability ID** in step 1 and the AMF supports RACS, the AMF stores the Radio Capability ID in UE context.

**IF**

​		1.Registration Request中包含**UE Radio Capability ID**

​		2.AMF支持RACS

**THEN**

​		AMF在UE Context中存储**UE Radio Capability ID**

<font color="red">此处未实现</font>

---

#### LTE-M Indication(可选)

> The RAT Type the UE is using is determined (see clause 4.2.2.2.1) and based on it the AMF determines whether the UE is performing Inter-RAT mobility to or from NB-IoT. If the AMF receives the **LTE M indication**, then it considers that the RAT Type is LTE-M and stores the LTE-M Indication in UE Context.

UE的RAT类型由AMF来确定

**IF**

​		AMF收到了**LTE M indication**

**THEN**

​		AMF将UE的RAT Type设置为LTE-M



### 4.[conditional] New AMF--->Old AMF 

服务：Namf_Communication_UEContextTransfer

前提：当前服务UE的AMF（New AMF）与上次的（Old AMF）不同

目的：New AMF要从Old AMF中取得发来注册请求的UE的UE Context（相当于徒弟请教老师傅如何服务老客户）

#### With UDSF Deployment

> (With UDSF Deployment): If the UE's 5G-GUTI was included in the Registration Request and the serving AMF has changed since last Registration procedure, new AMF and old AMF are in the same AMF Set and UDSF is deployed, the new AMF retrieves the stored UE's SUPI and UE context directly from the UDSF using Nudsf_UnstructuredDataManagement_Query service operation or they can share stored UE context via implementation specific means if UDSF is not deployed. This includes also event subscription information by each NF consumer for the given UE. In this case, the new AMF uses **integrity protected complete Registration request NAS message** to perform and **verify integrity protection**.

**IF**

​		1.Registration Request中含有**UE's 5G-GUTI**

​		2.服务的AMF已经改变

​		3.New AMF和Old AMF在同一个AMF集合中

**THEN**

​		**IF**

​				UDSF已经部署

​		**THEN**

​				New AMF通过UDSF的Nudsf_UnstructuredDataManagement_Query服务恢复UE的SUPI和UE Context

​		**ELSE**

​				它们可以通过实现特定的方式共享存储的 UE Context

**上述情况中，New AMF使用完整性保护的完整注册请求NAS消息并验证完整性保护**

<font color="red">此处未实现</font>

#### Without UDSF Deployment

> (Without UDSF Deployment): If the **UE's 5G-GUTI** was included in the Registration Request and the **serving AMF has changed** since last Registration procedure, the new AMF may invoke the Namf_Communication_UEContextTransfer service operation on the old AMF including the complete Registration Request NAS message, which may be integrity protected, as well as the Access Type, to **request the UE's SUPI and UE Context**. See clause 5.2.2.2.2 for details of this service operation. In this case, the old AMF uses either 5G-GUTI and the integrity protected complete Registration request NAS message, or the SUPI and an indication that the UE is validated from the new AMF, to verify integrity protection if the context transfer service operation invocation corresponds to the UE requested. The old AMF also transfers the event subscriptions information by each NF consumer, for the UE, to the new AMF. If the old AMF has not yet reported a non-zero **MO Exception Data Counter** to the (H-)SMF, the Context Response also includes the MO Exception Data Counter.

MO Exception Data Counter对应于结构体UEContext中的SmallDataRateStatusInfos，see clause 5.31.14.3 of TS 23.501 [2].

**IF**

​		1.Registration Request中含有**UE's 5G-GUTI**

​		2.服务的AMF已经改变

**THEN**

​		1.New AMF调用Old AMF的Namf_Communication_UEContextTransfer服务接口

​		2.发送的消息要包含完整的**可能进行完整性保护**Registration Request NAS message和接入类型

---

> If the old AMF has PDU Sessions for another access type (different from the Access Type indicated in this step)  and if the old AMF determines that there is no possibility for relocating the N2 interface to the new AMF, the  old AMF returns UE's SUPI and indicates that the Registration Request has been validated for **integrity  protection**, but does not include the rest of the UE context.

**IF**

​		1.Old AMF有不同接入方式的PDU会话（不同于这一步中说明的注册方式）

​		2.Old AMF确定无法分配N2接口给New AMF

**THEN**

​		Old AMF返回UE的SUPI并表示已经验证了完整性保护，但不包含UE context的其它部分

注：TS29.518中的流程与以上基本吻合

---

> For inter PLMN mobility, UE Context information includes HPLMN S-NSSAIs corresponding to the Allowed  NSSAI for each Access Type, without Allowed NSSAI of old PLMN.

<font color="red">此处未实现</font>，未找到UE Context中对应HPLMN S-NSSAIs的变量

---

> If the new AMF has already received UE contexts from the old AMF during handover procedure, then step 4,5  and 10 shall be skipped. 

**IF**

​		New AMF已经在handover procedure中收到了Old AMF发来的 UE Context

**THEN**

​		步骤4,5和10可以跳过

> For an Emergency Registration, if the UE identifies itself with a 5G-GUTI that is not known to the AMF, steps 4  and 5 are skipped and the AMF immediately requests the SUPI from the UE. If the UE identifies itself with PEI,  the SUPI request shall be skipped. Allowing Emergency Registration without a user identity is dependent on  local regulations. 

**IF**

​		1.注册方式为**紧急注册**

​		2.UE表示的5G-GUTI AMF无法识别

**THEN**

​		1.步骤4,5可以跳过

​		2.AMF立即请求UE的SUPI

**IF**

​		1.注册方式为紧急注册

​		2.UE发送的是PEI

**THEN**	

​		步骤4,5可以跳过，且不用请求SUPI

---

### 5.[Conditional] Old AMF--->New AMF

服务：Namf_Communication_UEContextTransfer

前提：收到step4中的request

目的：返回step4中的request

> If the UDSF was queried in step 4, the UDSF responds to the new AMF for the Nudsf_Unstructured Data  Management_Query invocation with the related contexts including established PDU Sessions, the old AMF  includes SMF information DNN, S-NSSAI(s) and PDU Session ID, active NGAP UE-TNLA bindings to  N3IWF/TNGF/W-AGF, the old AMF includes information about the NGAP UE-TNLA bindings. If the Old  AMF was queried in step 4, Old AMF responds to the new AMF for the  Namf_Communication_UEContextTransfer invocation by including the UE's SUPI and UE Context. 

**IF**

​		step4中请求的是UDSF

**THEN**

​		。。这里略过

**ELIF**

​		step4中请求的是Old AMF

**THEN**

​		Old AMF应该通过Namf_Communication_UEContextTransfer服务返回**UE's SUPI** and **UE Context**

---

>  If old AMF holds information about established PDU Session(s) and it is not an Initial Registration, the old  AMF includes SMF information, DNN(s), S-NSSAI(s) and PDU Session ID(s).

**IF** 

​		1.Old AMF含有已经建立的PDU会话信息

​		2.这不是Initial Registration

**THEN**

​		Old AMF中含有

​				1.SMF information

​				2.DNN(s)

​				3.S-NSSAI(s)

​				4.PDU Session ID(s)

---

> If old AMF holds UE context established via N3IWF, W-AGF or TNGF, the old AMF includes the CM state via  N3IWF, W-AGF or TNGF. If the UE is in CM-CONNECTED state via N3IWF, W-AGF or TNGF, the old  AMF includes information about the NGAP UE-TNLA bindings.

**IF**

​		Old AMF拥有通过N3IWF, W-AGF or TNGF建立的UE Context

**THEN**

​		Old AMF包含N3IWF, W-AGF or TNGF的CM state

**IF**

​		UE通过N3IWF, W-AGF or TNGF处于CM-CONNECTED state

**THEN**

​		Old AMF包含关于NGAP UE-TNLA bindings的信息

---

> If old AMF fails the integrity check of the Registration Request NAS message, the old AMF shall indicate the  integrity check failure. If the new AMF is configured to allow emergency services for unauthenticated UE, the  new AMF behaves as follows:
>
> \- If the UE has only an emergency PDU Session, the AMF either skips the authentication and security  procedure or accepts that the authentication may fail and continues the Mobility Registration Update  procedure; or 
>
>  - If the UE has both emergency and non emergency PDU Sessions and authentication fails, the AMF continues  the Mobility Registration Update procedure and deactivates all the non-emergency PDU Sessions as  specified in clause 4.3.4.2. 

**IF**

​		Old AMF未通过Registration Request NAS message的integrity check

**THEN**

​		Old AMF应该表示integrity check failure

**IF**

​		New AMF被配置去允许未授权UE的紧急服务

**THEN**

​		**IF**

​				UE仅有一个紧急PDU Session

​		**THEN**

​				New AMF要么跳过鉴权和安全性步骤，要么接受可能失败的授权并继续Mobility Registration Update

​		**ELIF**

​				1.UE有紧急和非紧急PDU Sessions

​				2.鉴权失败

​		**THEN**

​				1.New AMF继续Mobility Registration Update

​				2.New AMF停用非紧急的PDU Sessions

> NOTE 6: The new AMF can determine if a PDU Session is used for emergency service by checking whether the  DNN matches the emergency DNN. 

New AMF可以通过检查DNN是否匹配紧急DNN来确定PDU Session是否可用于紧急服务

---

> If old AMF holds information about AM Policy Association and the information about UE Policy Association  (i.e. the Policy Control Request Trigger for updating UE Policy as defined in TS 23.503 [20]), the old AMF  includes the information about the AM Policy Association, the UE Policy Association and PCF ID. In the  roaming case, V-PCF ID and H-PCF ID are included.

**IF**	

​		Old AMF拥有关于AM Policy Association和UE Policy Association 的信息

**THEN**

​		1.Old AMF包含关于AM Policy Association、UE Policy Association和PCF ID的信息

​		2.在漫游情况下，也包含V-PCF ID和H-PCF ID

> **During inter PLMN mobility**, the handling of the **UE Radio Capability ID** in the new AMF is as defined in  TS 23.501 [2]. 

> During inter PLMN mobility, the handling of the UE Radio Capability ID in the new AMF is as defined in  TS 23.501 [2]. 



### 6.[Conditional] New AMF--->UE(Identity Request)

>  If the SUCI is not provided by the UE nor retrieved from the old AMF the Identity Request procedure is initiated  by AMF sending an Identity Request message to the UE requesting the SUCI. 

**IF**

​		UE未提供SUCI且未从step4,5中的Old AMF中获得

**THEN**

​		New AMF发送Identity Request message给UE请求SUCI

### 7.UE--->New AMF(Identity Response)

> The UE responds with an Identity Response message including the SUCI. The UE derives the SUCI by using the  provisioned public key of the HPLMN, as specified in TS 33.501 [15].

UE返回含有SUCI的 Identity Response message，UE通过使用HPLMN的公钥导出SUCI

### 8.AUSF Selection(optional)

> The AMF may decide to initiate UE authentication by invoking an AUSF. In that case, the AMF selects an  AUSF based on SUPI or SUCI, as described in TS 23.501 [2], clause 6.3.4. 

**IF**

​		AMF决定去使用AUSF初始化UE鉴权

**THEN**

​		AMF可根据SUPI或SUCI选择一个AUSF

---

> If the AMF is configured to support Emergency Registration for unauthenticated SUPIs and the UE indicated  Registration type Emergency Registration, the AMF skips the authentication or the AMF accepts that the  authentication may fail and continues the Registration procedure.

**IF**

​		1.AMF支持对未鉴权的SUPI的紧急注册

​		2.UE的注册类型为紧急注册

**THEN**

​		AMF跳过鉴权或者AMF接受可能失败的鉴权并继续注册步骤

### 9.鉴权具体步骤——skip

### 10.[Conditional] New AMF--->Old AMF

服务：Namf_Communication_RegistrationStatusUpdate

前提：AMF发生了变化

目的：告知Old AMF，UE在New AMF的注册状态（完成/失败）

> If the AMF has changed the new AMF informs the old AMF that the registration of the UE in the new AMF is  completed by invoking the Namf_Communication_RegistrationStatusUpdate service operation.

**IF**

​		AMF发生了变化

**THEN**

​		New AMF通过调用Namf_Communication_RegistrationStatusUpdate服务通知Old AMF，UE在New AMF的		注册已经完成

---

> If the authentication/security procedure fails, then the Registration shall be rejected, and the new AMF invokes  the Namf_Communication_RegistrationStatusUpdate service operation with a reject indication towards the old  AMF. The old AMF continues as if the UE context transfer service operation was never received. 

**IF**

​		authentication/security步骤失败

**THEN**

​		1.注册应该被拒绝

​		2.New AMF通过Namf_Communication_RegistrationStatusUpdate发送拒绝表示给Old AMF，Old AMF继		续好像从未执行过UE Context transfer操作

---

> If one or more of the S-NSSAIs used in the old Registration Area cannot be served in the target Registration  Area, the new AMF determines which PDU Session cannot be supported in the new Registration Area. The new  AMF invokes the Namf_Communication_RegistrationStatusUpdate service operation including the rejected  PDU Session ID towards the old AMF. Then the new AMF modifies the PDU Session Status correspondingly.  The old AMF informs the corresponding SMF(s) to locally release the UE's SM context by invoking the  Nsmf_PDUSession_ReleaseSMContext service operation.

**IF**

​		一个或多个用于old Registration Area的S-NSSAIs无法在target Registration  Area中服务

**THEN**

​		1.New AMF确定new Registration Area不支持的PDU Session

​		2.New AMF通过Namf_Communication_RegistrationStatusUpdate，发送给Old AMF被拒绝的PDU

​		Sessions

​		3.New AMF相应的修改PDU Session Status

​		4.Old AMF通过Nsmf_PDUSession_ReleaseSMContext通知相应的SMF在本地释放UE的SM Context

---

> If new AMF received in the UE context transfer in step 2 the information about the AM Policy Association and  the UE Policy Association and decides, based on local policies, not to use the PCF(s) identified by the PCF ID(s)  for the AM Policy Association and the UE Policy Association, then it will inform the old AMF that the AM  Policy Association and the UE Policy Association in the UE context is not used any longer and then the PCF  selection is performed in step 15.

**IF**

​		1.New AMF在step 2 的UE context transfer中收到了关于AM Policy Association和UE Policy Association

​		2.New AMF基于本地策略，决定不去使用PCF ID(s)标出的PCF(s)用于AM Policy Association和UE Policy 	

​		Association

**THEN**

​		1.New AMF通知Old AMF，UE Context中的AM Policy Association和UE Policy Association不再使用

​		2.需要执行step15——PCF选择

### 11.[Conditional] New AMF--->UE(Identity Request/Response (PEI))

> If the PEI was not provided by the UE nor retrieved from the old AMF the Identity Request procedure is initiated  by AMF sending an Identity Request message to the UE to retrieve the PEI. The PEI shall be transferred  encrypted unless the UE performs Emergency Registration and cannot be authenticated.

**IF**

​		UE没有提供PEI且未从Old AMF处获得

**THEN**

​		New AMF发送 Identity Request message给UE去获得PEI

除非执行紧急注册且没有鉴权，否则PEI应该加密发送

---

> For an Emergency Registration, the UE may have included the PEI in the Registration Request. If so, the PEI  retrieval is skipped. 

**IF**

​		1.UE使用紧急注册

​		2.UE的注册请求包含PEI

**THEN**

​		跳过此步骤

---

> If the UE supports RACS as indicated in UE MM Core Network Capability, the AMF shall use the PEI of the  UE to obtain the IMEI/TAC for the purpose of RACS operation. 

**IF**

​		UE在UE MM Core Network Capability中表示支持RACS

**THEN**

​		AMF应该使用UE的PEI去获得RACS操作的IMEI/TAC

---

### 12.N5g-eir_EquipmentIdentityCheck_Get——skip

### 13.UDM Selection——skip

> If step 14 is to be performed, the new AMF, based on the SUPI, selects a UDM, then UDM may select a UDR  instance. See TS 23.501 [2], clause 6.3.9.
>
> The AMF selects a UDM as described in TS 23.501 [2], clause 6.3.8.

**IF**

​		step14需要执行

**THEN**

​		New AMF基于SUPI选择UDM，然后UDM选择一个UDR实例

### 14.UDM操作——skip

### 15.PCF Selection——skip

> If the AMF decides to initiate PCF communication, the AMF acts as follows.  If the new AMF decides to use the (V-)PCF identified by the (V-)PCF ID included in UE context from the old  AMF in step 5, the AMF contacts the (V-)PCF identified by the (V-)PCF ID to obtain policy. If the AMF  decides to perform PCF discovery and selection and the AMF selects a (V)-PCF and may select an H-PCF (for  roaming scenario) as described in TS 23.501 [2], clause 6.3.7.1 and according to the V-NRF to H-NRF  interaction described in clause 4.3.2.2.3.3. 

**IF**

​		AMF决定初始化PCF通信

**THEN**

​		**IF**

​				New AMF决定使用step 5中来自Old AMF的UE Context中用(V-)PCF ID标识的(V-)PCF

​		**THEN**

​				AMF联系用(V-)PCF ID标识的(V-)PCF去获得策略

​		**IF**

​				AMF决定执行PCF发现和选择，且AMF选择了一个 (V)-PCF且可能选择一个H-PCF，请参考TS 23.501 [2], 

​				clause 6.3.7.1，根据 V-NRF到H-NRF的交互 clause 4.3.2.2.3.3.

​				**此处未看懂，略过**

​		**THEN**

### 16.New AMF performs an AM Policy Association Establishment/Modification——skip

### 17.[Conditional] New AMF--->SMF——待定

<font color="red">此步骤跳过因为需要用到TS28.502clause 4.2.3.2操作</font>

> For an Emergency Registered UE (see TS 23.501 [2]), this step is applied when the Registration Type is  Mobility Registration Update.

对于紧急注册的UE，这步需要执行当且仅当注册类型为Mobility Registration Update

服务： Nsmf_PDUSession_UpdateSMContext

> The AMF invokes the **Nsmf_PDUSession_UpdateSMContext** (see clause 5.2.8.2.6) in the following scenario(s): 
>
>  - If the **List Of PDU Sessions To Be Activated** is included in the Registration Request in step 1, the AMF  sends **Nsmf_PDUSession_UpdateSMContext** Request to SMF(s) associated with the **PDU Session(s)** in order  to activate User Plane connections of these PDU Session(s). Steps from step 5 onwards described in **clause 4.2.3.2 are executed** to complete the User Plane connection activation without sending the RRC  Inactive Assistance Information and without sending MM NAS Service Accept from the AMF to (R)AN  described in step 12 of clause 4.2.3.2. When a User Plane connection for a PDU Session is activated, the AS  layer in the UE indicates it to the NAS layer.

前提：已经激活的PDU Sessions的列表包含在step 1的Registration Request中

目的：为了去激活PDU Sessions的User Plane连接

操作：执行TS28.502clause 4.2.3.2操作中从5开始的步骤

> \- If the AMF has determined in step 3 that the UE is performing **Inter-RAT mobility** to or from **NB-IoT**, the  AMF sends **Nsmf_PDUSession_UpdateSMContext Request** to SMF(s) associated with the **UEs PDU  Session(s)**, so the SMF(s) can update them according to the "PDU Session continuity at inter RAT mobility"  subscription data. Steps from step 5 onwards described in clause 4.2.3.2 are executed without sending MM  NAS Service Accept from the AMF to (R)AN described in step 12 of clause 4.2.3.2.

前提：AMF在step 3中确定了UE执行Inter-RAT mobility to or from NB-IoT

目的：让SMF根据PDU Session continuity at inter RAT mobility订阅数据更新它们

操作：执行TS28.502clause 4.2.3.2操作中从5开始的步骤

---

> When the serving AMF has changed, the new serving AMF notifies the SMF for each PDU Session that it has  taken over the responsibility of the signalling path towards the UE: the new serving AMF invokes the  **Nsmf_PDUSession_UpdateSMContext** service operation using SMF information received from the old AMF at  step 5. It also indicates whether the PDU Session is to be re-activated.

**IF**

​		服务的AMF发生了改变

**THEN**

​		New AMF通知每个PDU Session的SMF它已经接管了对UE的responsibility of the signalling path，通过

​		使用从Old AMF中收到了SMF信息和Nsmf_PDUSession_UpdateSMContext服务

---

> Steps from step 5 onwards described in clause 4.2.3.2 are executed. In the case that the intermediate UPF  insertion, removal, or change is performed for the PDU Session(s) not included in "PDU Session(s) to be re-activated", the procedure is performed without N11 and N2 interactions to update the N3 user plane between  (R)AN and 5GC.



> The AMF invokes the **Nsmf_PDUSession_ReleaseSMContext** service operation towards the SMF in the  following scenario:  
>
> - If any PDU Session status indicates that it is released at the UE, the AMF invokes the  Nsmf_PDUSession_ReleaseSMContext service operation towards the SMF in order to release any network  resources related to the PDU Session.

服务：Nsmf_PDUSession_ReleaseSMContext

前提：PDU Session状态表示UE已经释放了它

目的：释放有关PDU Session的网络资源

---

>  If the serving AMF is changed, the new AMF shall wait until step 18 is finished with all the SMFs associated  with the UE. Otherwise, steps 19 to 22 can continue in parallel to this step.

**没用**

### 18,19——skip

<img src="images/image-20210530214658819.png" alt="image-20210530214658819" style="zoom:50%;" />

### 20.Void

### 21.New AMF--->UE(Send Registration Accept)

本步骤只看了与5G-GUTI和Registration Area相关的信息，具体的参数信息未看

> New AMF to UE: Registration Accept (5G-GUTI, Registration Area, [Mobility restrictions], [PDU Session  status], [Allowed NSSAI], [Mapping Of Allowed NSSAI], [Configured NSSAI for the Serving PLMN],  [Mapping Of Configured NSSAI], [rejected S-NSSAIs], [Pending NSSAI], [Mapping Of Pending NSSAI],[Periodic Registration Update timer], [Active Time], [Strictly Periodic Registration Timer Indication], [LADN  Information], [accepted MICO mode], [IMS Voice over PS session supported Indication], [Emergency Service  Support indicator], [Accepted DRX parameters for E-UTRA and NR], [Accepted DRX parameters for NB-IoT],  [extended idle mode DRX parameters], [Paging Time Window], [Network support of Interworking without  N26], [Access Stratum Connection Establishment NSSAI Inclusion Mode], [Network Slicing Subscription  Change Indication], [Operator-defined access category definitions], [List of equivalent PLMNs], [Enhanced  Coverage Restricted information], [Supported Network Behaviour], [Service Gap Time], [PLMN-assigned UE  Radio Capability ID], [PLMN-assigned UE Radio Capability ID deletion], [WUS Assistance Information],  [Truncated 5G-S-TMSI Configuration]).

---

> The AMF sends a Registration Accept message to the UE indicating that the Registration Request has been  accepted. **5G-GUTI** is included if the AMF allocates a new 5G-GUTI.    

**IF**

​		AMF为UE分配了新的5G-GUTI

**THEN**

​		Registration Accept message中要包含新的5G-GUTI

<font color ="orange">已实现</font>

---

> Upon receiving a Registration Request  message of type "**Initial Registration**" or "**mobility registration update**" from the UE, the AMF shall include a  new 5G-GUTI in the Registration Accept message.
>
> Upon receiving a Registration Request message of type  "**periodic registration update**" from the UE, the AMF should include a new 5G-GUTI in the Registration Accept  message.

**IF**

​		Registration Request中的注册类型为**Initial Registration**或**mobility registration update**或

​		**periodic registration update**

**THEN**

​		Registration Accept message中要包含一个新的5G-GUTI

<font color ="orange">已实现</font>

---

> If the UE is already in RM-REGISTERED state via another access in the same PLMN, the UE shall  use the **5G-GUTI** received in the Registration Accept for both registrations.

**IF**

​		UE已经通过另一个接入在同样的PLMN处于RM-REGISTERED状态

**THEN**

​		UE应该对两个注册都使用Registration Accept中收到的5G-GUTI

<font color="red">未实现</font>

---

> If no **5G-GUTI** is included in the Registration Accept, then the UE uses the 5G-GUTI assigned for the existing registration also for the new  registration.

**IF**

​		Registration Accept中没有5G-GUTI

**THEN**

​		UE对新的注册也使用已有注册分配的5G-GUTI

<font color ="orange">已实现</font>

---

>  If the AMF allocates a new **Registration area**, it shall send the Registration area to the UE via  Registration Accept message. 

**IF**

​		AMF分配了新的Registration area

**THEN**

​		Registration Accept message中要包含Registration area

<font color ="orange">已实现</font>

---

> If there is no **Registration area** included in the Registration Accept message, the  UE shall consider the old Registration Area as valid.

**IF**

​		Registration Accept message中没有Registration area

**THEN**

​		UE应该认为旧的Registration Area有效

<font color ="orange">已实现</font>

---

> **Mobility Restrictions** is included if mobility restrictions  applies for the UE and Registration Type is not Emergency Registration. 

**IF**

​		1.**mobility restrictions**应用在UE

​		2.注册类型不是**Emergency Registration**

**THEN**

​		Registration Accept message中包含Mobility Restrictions

<font color="red">未实现</font>

---

>  The AMF indicates the established  PDU Sessions to the UE in the PDU Session status. The UE removes locally any internal resources related to  PDU Sessions that are not marked as established in the received PDU Session status.

1.AMF在PDU Session status中指出了UE建立的PDU Session

2.UE在本地移除所有没有在收到的PDU Session status中标出的PDU Sessions的任何内部资源

<font color="red">未实现</font>

---

> If the AMF invokes the  Nsmf_PDUSession_UpdateSMContext procedure for UP activation of PDU Session(s) in step 18 and receives  rejection from the SMF, then the AMF indicates to the UE the PDU Session ID and the cause why the User  Plane resources were not activated.

**IF**

​		1.AMF在step18中使用了**Nsmf_PDUSession_UpdateSMContext**

​		2.收到了SMF的拒绝

**THEN**

​		AMF给UE指出对应的PDU Session ID和User Plane资源没有激活的原因

<font color="red">未实现</font>

---

> When the UE is connected to the two AMFs belonging to different PLMN  via 3GPP access and non-3GPP access then the UE removes locally any internal resources related to the PDU  Session of the current PLMN that are not marked as established in received PDU Session status.

**IF**

​		UE通过3GPP和非3GPP连接到了两个属于不同PLMN的AMF(意思应该就是两个不同PLMN的AMF，UE

​		一个通过3GPP连接，一个通过非3GPP连接，不是说对两个AMF同时建立了3GPP和非3GPP连接)

**THEN**	

​		UE在本地移除所有没有在收到的PDU Session status中标出建立的且与当前PLMN的PDU Session相关的内部

​		资源

<font color="red">未实现</font>

---

>  If the PDU Session status information was in the Registration Request, the AMF shall indicate the PDU Session status to the  UE. 

**IF**

​		Registration Request中包含PDU  Session status信息

**THEN**

​		AMF应该在Registration Accept message中给UE指出

<font color="red">未实现</font>

# PDU会话建立

## PDU会话建立流程图

![image-20210526155648218](images/image-20210526155648218.png)

## PDU会话建立详细流程

FROM：TS 23.502 4.3.2.2.1

<font color="blue">以下引用不再包含完整的TS文档内容，只节选所需参数需要的片段</font>

### 1.UE--->AMF(send NAS message)

> From UE to AMF: NAS Message (S-NSSAI(s), UE Requested DNN, PDU Session ID, Request type, Old PDU  Session ID, N1 SM container (PDU Session Establishment Request, [Port Management Information  Container])). 

---

#### S-NSSAI(s)

<img src="images/image-20210607113801986.png" alt="image-20210607113801986" style="zoom:50%;" />

#### DNN

<img src="images/image-20210607113828944.png" alt="image-20210607113828944" style="zoom:50%;" />

<img src="images/image-20210607113847950.png" alt="image-20210607113847950" style="zoom:50%;" />



#### PDU Session ID

> In order to establish a new PDU Session, the UE generates a new PDU Session ID.

**IF**

​		要建立PDU Session

**THEN**

​		UE生成新的**PDU Session ID**

#### Old PDU Session ID——未实现

> If the procedure is triggered for SSC mode 3 operation, the UE shall also include the Old PDU Session ID which  indicates the PDU Session ID of the on-going PDU Session to be released, in NAS message. The Old PDU  Session ID is included only in this case. 

<font color="red">未实现</font>

----

> The UE initiates the UE Requested PDU Session Establishment procedure by the transmission of a NAS  message containing a **PDU Session Establishment Request** within the N1 SM container. The PDU Session  Establishment Request includes a **PDU session ID**, **Requested PDU Session Type**, a **Requested SSC mode**,  **5GSM Capability**, **PCO**, **SM PDU DN Request Container**, [Number Of Packet Filters], [Header Compression  Configuration], **UE Integrity Protection Maximum Data Rate**, and [Always-on PDU Session Requested]. 

UE Requested PDU Session Establishment步骤发送在N1 SM container中包含PDU Session Establishment Request的NAS message

**PDU Session Establishment Request**包含

1. PDU session ID——**实现**
2. Requested PDU Session Type——**实现**
3. Requested SSC mode——未实现
4. 5GSM Capability——未实现
5. PCO——未实现
6. SM PDU DN Request Container——未实现
7. UE Integrity Protection Maximum Data Rate——**实现**

---

> The Request Type indicates "Initial request" if the PDU Session Establishment is a request to establish a new  PDU Session and indicates "Existing PDU Session" if the request refers to an existing PDU Session switching  between 3GPP access and non-3GPP access or to a PDU Session handover from an existing PDN connection in  EPC. If the request refers to an existing PDN connection in EPC, the S-NSSAI is set as described in  TS 23.501 [2] clause 5.15.7.2 

#### Requested PDU Session Type

> The **Request Type** indicates "**Initial request**" if the PDU Session Establishment is a request to **establish a new  PDU Session** and indicates "**Existing PDU Session**" if the request refers to an existing PDU Session switching  between 3GPP access and non-3GPP access or to a PDU Session handover from an existing PDN connection in  EPC. If the request refers to an existing PDN connection in EPC, the S-NSSAI is set as described in  TS 23.501 [2] clause 5.15.7.2 
>
> When Emergency service is required and an Emergency PDU Session is not already established, a UE shall  initiate the UE Requested PDU Session Establishment procedure with a Request Type indicating "**Emergency  Request**".
>
> The Request Type indicates "**Existing Emergency PDU Session**" if the  request refers to an existing PDU Session for Emergency services switching between 3GPP access and non-3GPP access or to a PDU Session handover from an existing PDN connection for Emergency services in EPC.

**IF**

​		建立新的PDU Session

**THEN**

​		Request Type是**Initial request**

**ELIF**

​		请求涉及到 3GPP 接入和非 3GPP 接入之间的现有 PDU 会话切换，或涉及 EPC 中现有 PDN 连接的 PDU 会

​		话切换

**THEN**

​		Request Type是**Existing PDU Session**

**ELIF**

​		1.需要紧急服务

​		2.紧急PDU Session还未建立

**THEN**

​		Request Type是**Emergency  Request**

**ELIF**

​		请求涉及到已有的针对紧急服务在3GPP和非3GPP接入转换的PDU Session，或对一个来自一个已有的针对

​		EPC中的紧急服务的PDN连接的PDU Session移交

**THEN**

​		Request Type是**Existing Emergency PDU Session**

---

#### 5GSM Core Network Capability

> The **5GSM Core Network Capability** is provided by the UE and handled by SMF as defined in TS 23.501 [2]  clause 5.4.4b.

UE提供**5GSM Core Network Capability**，由SMF处理

---

#### Integrity Protection Maximum Data Rate

> The **UE Integrity Protection Maximum Data Rate** indicates the maximum data rate up to which the UE can  support UP integrity protection. The UE shall provide the UE Integrity Protection Data Rate capability  independently of the Access Type over which the UE sends the PDU Session Establishment Request. 

UE Integrity Protection Maximum Data Rate表示UE能达到的支持保护UP完整性保护的最大的数据率

---

### 2.AMF do

> The AMF determines that the message corresponds to a request for a new PDU Session based on that Request  Type indicates "initial request" and that the PDU Session ID is not used for any existing PDU Session of the UE. 

AMF确定

1. 建立新的Pdu Session的Request Type是**initial request**
2. PDU Session ID未用于任何已存在的UE的Pdu Sessions中

<font color="orange">已实现</font>

---

> If the NAS message does not contain an **S-NSSAI**, the AMF determines an S-NSSAI of the Serving PLMN for  the requested PDU Session from the current Allowed NSSAI for the UE. 

**IF**

​		NAS message不包含S-NSSAI

**THEN**

​		AMF从现有的Allowed NSSAI 中确定一个Serving PLMN 的S-NSSAI给该UE

<font color="orange">已实现</font>

---

> If there is only one **S-NSSAI** in the  Allowed NSSAI, this S-NSSAI shall be used. 

**IF**

​		Allowed NSSAI中只有一个**S-NSSAI**

**THEN**

​		这个**S-NSSAI**应该被使用

<font color="orange">已实现</font>

---

> If there is more than one S-NSSAI in the Allowed NSSAI, the S-NSSAI selected is either according to the UE subscription, if the subscription contains only one default S-NSSAI  and the corresponding mapped HPLMN S-NSSAI of the Serving PLMN is included in the Allowed NSSAI, or  based on operator policy (e.g. also ensures any UE Requested DNN is allowed for the selected S-NSSAI)). 

**IF**

​		Allowed NSSAI中不止一个**S-NSSAI**

**THEN**

S-NSSAI的选择根据：

1.UE subscription仅包含一个默认的S-NSSAI，且服务PLMN的相应映射HPLMN S-NSSAI包含Allowed NSSAI

或者：

2.基于operator policy

<font color="red">未实现</font>

---

> When the NAS Message contains an S-NSSAI of the Serving PLMN but it does not contain a DNN, the AMF  determines the DNN for the requested PDU Session by selecting the default DNN for this S-NSSAI if the default  DNN is present in the UE's Subscription Information (or for the corresponding S-NSSAI of the HPLMN, in the  case of LBO); otherwise the serving AMF selects a locally configured DNN for this S-NSSAI of the Serving  PLMN. 

**IF**

​		1.Nas Message包含一个Serving PLMN的S-NSSAI

​		2.Nas Message**不**包含一个DNN

**THEN**

​		**IF**

​				default  DNN存在于UE's Subscription Information

​		**THEN**

​				AMF选择default  DNN给请求的Pdu Session

​		**ELSE**

​				AMF选择本地配置的DNN给这个Serving  PLMN的S-NSSAI

<font color="red">未实现</font>

---

> If the AMF cannot select an SMF (e.g. the UE requested DNN is not supported by the network, or the  UE requested DNN is not in the Subscribed DNN List for the S-NSSAI (or its mapped value for the HPLMN in  the case of LBO) and wildcard DNN is not included in the Subscribed DNN list), the AMF shall, based on  operator policies received from PCF, either reject the NAS Message containing PDU Session Establishment  Request from the UE with an appropriate cause or request PCF to replace the UE requested DNN by a selected  DNN. 

**IF**

​		AMF不能选择一个SMF（比如，网络不支持请求的DNN，或者UE请求的DNN不在Subscribed DNN List

​		for the S-NSSAI中且通配符DNN不包含在 Subscribed DNN list中）

**THEN**

​		AMF基于从PCF收到的operator policies

​		要么1.拒绝 NAS Message

​		那么2.请求PCF替换UE请求的DNN

<font color="red">未实现</font>

---

>  If the DNN requested by the UE is present in the UE subscription information but indicated for  replacement in the operator policies received from PCF, the AMF shall request the PCF to perform a DNN  replacement to a selected DNN.AMF requests DNN replacement as as specified in clause 4.16.2.1.1.

**IF**

​		1.UE请求的DNN存在于UE subscription information中

​		2.从PCF收到的operator policies表示要替换这个DNN

**THEN**

​		AMF应该请求PCF为选择的DNN执行替换

<font color="red">未实现</font>

---

> If the DNN  requested by the UE is present in the UE subscription information but not supported by the network and not  indicated for replacement in the operator policies received from PCF, the AMF shall reject the NAS Message  containing PDU Session Establishment Request from the UE with an appropriate cause value. 

**IF**

​		1.UE请求的DNN存在于UE subscription information中

​		2.网络**不**支持UE请求的DNN

​		3.从PCF收到的operator policies**没有**表示要替换这个DNN

**THEN**

​		AMF应该以合适的理由拒绝Nas Message

<font color="red">未实现</font>

---

> The AMF selects an SMF as described in clause 6.3.2 of TS 23.501 [2] and clause 4.3.2.2.3. If the Request Type  indicates "Initial request" or the request is due to handover from EPS or from non-3GPP access serving by a  different AMF, the AMF stores an association of the S-NSSAI(s), the DNN, the PDU Session ID, the SMF ID as  well as the Access Type of the PDU Session. 

直接选择SMF即可，略过四种Request Type的判断条件

### 3.AMF--->SMF （send Nsmf_PDUSession_CreateSMContext Request or Nsmf_PDUSession_UpdateSMContext Request）

> From AMF to SMF: **Either** Nsmf_PDUSession_CreateSMContext Request (SUPI, selected DNN, UE requested  DNN, S-NSSAI(s), PDU Session ID, AMF ID, Request Type, PCF ID, Priority Access, [Small Data Rate  Control Status], N1 SM container (PDU Session Establishment Request), User location information, Access  Type, RAT Type, PEI, GPSI, UE presence in LADN service area, Subscription For PDU Session Status  Notification, DNN Selection Mode, Trace Requirements, Control Plane CIoT 5GS Optimisation indication, or  Control Plane Only indicator) **or** Nsmf_PDUSession_UpdateSMContext Request (SUPI, DNN, S-NSSAI(s), SM  Context ID, AMF ID, Request Type, N1 SM container (PDU Session Establishment Request), User location  information, Access Type, RAT type, PEI, Serving Network (PLMN ID, or PLMN ID and NID, see clause 5.18  of TS 23.501 [2])).



> If the AMF does not have an association with an SMF for the PDU Session ID provided by the UE (e.g. when  Request Type indicates "initial request"), the AMF invokes the Nsmf_PDUSession_CreateSMContext Request,  but if the AMF already has an association with an SMF for the PDU Session ID provided by the UE (e.g. when  Request Type indicates "existing PDU Session"), the AMF invokes the Nsmf_PDUSession_UpdateSMContext  Request.

**IF**

​		AMF没有对所选的SMF有关联（比如，请求类型是initial request）

**THEN**

​		AMF使用Nsmf_PDUSession_CreateSMContext Request

**ELIF**

​		AMF已经与所选的SMF有关联（比如，请求类型是existing PDU Session）

**THEN**

​		AMF使用Nsmf_PDUSession_UpdateSMContext Request

<font color="orange">已实现</font>

---

> The AMF sends the S-NSSAI of the Serving PLMN from the Allowed NSSAI to the SMF. For roaming scenario  in local breakout (LBO), the AMF also sends the corresponding S-NSSAI of the HPLMN from the Mapping Of  Allowed NSSAI to the SMF. 

AMF要从 Allowed NSSAI中发送对应于Serving PLMN的S-NSSAI，漫游情景略

> The AMF ID is the UE's GUAMI which uniquely identifies the AMF serving the UE. The AMF forwards the  PDU Session ID together with the N1 SM container containing the PDU Session Establishment Request received  from the UE. The GPSI shall be included if available at AMF. 

### 4.subscription retrieval——skip

### 5.SMF--->AMF

> From SMF to AMF: Either Nsmf_PDUSession_CreateSMContext Response (Cause, SM Context ID or N1 SM  container (PDU Session Reject (Cause))) or an Nsmf_PDUSession_UpdateSMContext Response depending on  the request received in step 3. 



> If the SMF received Nsmf_PDUSession_CreateSMContext Request in step 3 and the SMF is able to process the  PDU Session establishment request, the SMF creates an **SM context** and responds to the AMF by providing an  **SM Context ID**. 

**IF**

​		1.SMF在step3中收到了Nsmf_PDUSession_CreateSMContext Request

​		2.SMF能够处理Nsmf_PDUSession_CreateSMContext Request

**THEN**

​		SMF通过提供SM Context ID返回给AMF一个SM context

<font color="orange">已实现</font>

---

> If the UP Security Policy for the PDU Session is determined to have Integrity Protection set to "Required", the  SMF may, based on local configuration, decide whether to accept or reject the PDU Session request based on the  UE Integrity Protection Maximum Data Rate.

**IF**

​		PDU Session的UP Security Policy确认需要Integrity Protection

**THEN**

​		SMF可能基于local configuration决定是否接受或拒绝基于UE Integrity Protection Maximum Data Rate的

​		PDU Session request

<font color="green">smf do </font>

---

>When the SMF decides to not accept to establish a PDU Session, the SMF rejects the UE request via NAS SM  signalling including a relevant SM rejection cause by responding to the AMF with  Nsmf_PDUSession_CreateSMContext Response. The SMF also indicates to the AMF that the PDU Session ID  is to be considered as released, the SMF proceeds to step 20 and the PDU Session Establishment procedure is  stopped.

**IF**

​		SMF决定不接受建立PDU Session

**THEN**

​		1.SMF通过Nsmf_PDUSession_CreateSMContext Response回复AMF，用包含原因的NAS SM  signalling拒绝UE request

​		2.SMF告诉AMF， PDU Session ID应该被释放

​		3.SMF跳到step 20，然后终止PDU Session Establishment procedure

<font color="red">未实现</font>

### 6.Optional Secondary authentication/authorization——skip

### 7.PCF Selection——skip

### 8.UPF Selection

直接选

### 9.SMF initiated SM Policy Association Modification——skip

### 10.N4 Session Establishment procedure——skip

### 11.SMF--->AMF

> SMF to AMF: Namf_Communication_N1N2MessageTransfer (PDU Session ID, N2 SM information (PDU  Session ID, QFI(s), QoS Profile(s), CN Tunnel Info, S-NSSAI from the Allowed NSSAI, Session-AMBR, PDU  Session Type, User Plane Security Enforcement information, UE Integrity Protection Maximum Data Rate,  RSN), N1 SM container (PDU Session Establishment Accept ([QoS Rule(s) and QoS Flow level QoS parameters  if needed for the QoS Flow(s) associated with the QoS rule(s)], selected SSC mode, S-NSSAI(s), UE Requested DNN, allocated IPv4 address, interface identifier, Session-AMBR, selected PDU Session Type, [Reflective QoS  Timer] (if available), [P-CSCF address(es)], [Control Plane Only indicator], [Header Compression  Configuration], [Always-on PDU Session Granted], [Small Data Rate Control parameters], [Small Data Rate  Control Status], [Serving PLMN Rate Control]))). If multiple UPFs are used for the PDU Session, the CN  Tunnel Info contains tunnel information related with the UPFs that terminate N3. 



> The SMF may provide the SMF derived CN assisted RAN parameters tuning to the AMF by invoking  Nsmf_PDUSession_SMContextStatusNotify (SMF derived CN assisted RAN parameters tuning) service. 

<font color="green">SMF do</font>

> The  AMF stores the SMF derived CN assisted RAN parameters tuning in the associated PDU Session context for this  UE.

<font color="red">未实现</font>

---

> The **N2 SM information** carries information that the AMF shall **forward to** the (R)AN which includes:

> - The **CN Tunnel Info** corresponds to the Core Network address(es) of the N3 tunnel corresponding to the  PDU Session. If two CN Tunnel Info are included for the PDU session for redundant transmission, the SMF  also indicates the NG-RAN that one of the CN Tunnel Info used as the redundancy tunnel of the PDU session  as described in clause 5.33.2.2 of TS 23.501 [2].
>
> - One or multiple **QoS profiles** and the corresponding **QFIs** can be provided to the (R)AN. This is further  described in TS 23.501 [2] clause 5.7. The SMF may indicate for each QoS Flow whether redundant  transmission shall be performed by a corresponding redundant transmission indicator. 
>
> - The **PDU Session ID** may be used by AN signalling with the UE to indicate to the UE the association  between (R)AN resources and a PDU Session for the UE.  
>
> - A PDU Session is associated to an S-NSSAI of the HPLMN and, if applicable, to a S-NSSAI of the VPLMN,  and a DNN. The S-NSSAI provided to the (R)AN, is the S-NSSAI with the value for the Serving PLMN (i.e.  the HPLMN S-NSSAI or, in LBO roaming case, the VPLMN S-NSSAI). 
>
> - User Plane Security Enforcement information is determined by the SMF as described in clause 5.10.3 of  TS 23.501 [2].  
>
> - If the User Plane Security Enforcement information indicates that Integrity Protection is "Preferred" or  "Required", the SMF also includes the UE Integrity Protection Maximum Data Rate as received in the PDU  Session Establishment Request.  - The use of the RSN parameter by NG-RAN is described in TS 23.501 [2] clause 5.33.2.1.

<font color="green">SMF do </font>

SMF发给AMF的N2 SM information，AMF应该直接打包发给RAN

---

> The **N1 SM container** contains the PDU Session Establishment Accept that the AMF shall provide to the UE. If  the UE requested P-CSCF discovery then the message shall also include the P-CSCF IP address(es) as  determined by the SMF and as described in TS 23.501 [2] clause 5.16.3.4. The PDU Session Establishment  Accept includes S-NSSAI from the Allowed NSSAI. For LBO roaming scenario, the PDU Session  Establishment Accept includes the S-NSSAI from the Allowed NSSAI for the VPLMN and also it includes the  corresponding S-NSSAI of the HPLMN from the Mapping Of Allowed NSSAI that SMF received in step 3. 

<font color="green">SMF do </font>

SMF发给AMF的N1 SM container，AMF应该直接打包发给RAN



<font color="green">余下均为SMF do </font>

### 12. AMF--->GNB

> AMF to (R)AN: N2 PDU Session Request (N2 SM information, NAS message (PDU Session ID, N1 SM  container (PDU Session Establishment Accept)), [CN assisted RAN parameters tuning]). If the N2 SM  information is not included in the step 11, an N2 Downlink NAS Transport message is used instead. 

> The AMF sends the NAS message containing **PDU Session ID** and **PDU Session Establishment Accept** targeted  to the UE and the **N2 SM information** received from the SMF within the N2 PDU Session Request to the (R)AN.  If the SMF derived CN assisted RAN parameters tuning are stored for the activated PDU Session(s), the AMF  may derive updated CN assisted RAN parameters tuning and provide them the (R)AN.

AMF打包发给GNB

1. N2 SM information
2. PDU Session ID
3. N1 SM  container(PDU Session Establishment Accept)

### 13 GNB--->UE

>  (R)AN to UE: The (R)AN may issue **AN specific signalling** exchange with the UE that is related with the  information **received from SMF**. For example, in the case of a NG-RAN, an **RRC Connection** Reconfiguration  may take place with the UE establishing the necessary NG-RAN resources related to the QoS Rules for the PDU  Session request received in step 12. 

<font color="red">未实现</font>

>  (R)AN also allocates **(R)AN Tunnel Info** for the PDU Session. In the case of Dual Connectivity, the Master  RAN node may assign some (zero or more) QFIs to be setup to a Master RAN node and others to the Secondary  RAN node. The AN Tunnel Info includes a tunnel endpoint for each involved (R)AN node, and the QFIs  assigned to each tunnel endpoint. A QFI can be assigned to either the Master RAN node or the Secondary RAN  node and not to both. 

<font color="red">未实现</font>

>  If the (R)AN receives two **CN Tunnel** **Info** for a PDU session in step 12 for redundant transmission, (R)AN also  allocates two AN Tunnel Info correspondingly, and indicate to SMF one of the AN Tunnel Info is used as the  redundancy tunnel of the PDU session as described in clause 5.33.2.2 of TS 23.501 [2].

<font color="red">未实现</font>

>  (R)AN **forwards** the NAS message (PDU Session ID, N1 SM container (PDU Session Establishment Accept))  provided in step 12 to the UE. (R)AN shall only provide the NAS message to the UE if the AN specific  signalling exchange with the UE includes the (R)AN resource additions associated to the received N2 command.

<font color="orange">已实现</font>

>  If MICO mode is active and the NAS message Request Type in step 1 indicated "Emergency Request", then the  UE and the AMF shall locally deactivate MICO mode.

>  If the N2 SM information is not included in the step 11, then the following steps 14 to 16b and step 17 are  omitted.



### 14.GNB--->AMF 

> N2 PDU Session Response (PDU Session ID, Cause, N2 SM information (PDU Session ID, AN  Tunnel Info, List of accepted/rejected QFI(s), User Plane Enforcement Policy Notification)).



>The AN Tunnel Info corresponds to the Access Network address of the N3 tunnel corresponding to the PDU  Session.  
>
>If the (R)AN rejects QFI(s) the SMF is responsible of updating the QoS rules and QoS Flow level QoS  parameters if needed for the QoS Flow associated with the QoS rule(s) in the UE accordingly. 
>
> The NG-RAN rejects the establishment of UP resources for the PDU Session when it cannot fulfil User Plane  Security Enforcement information with a value of Required. The NG-RAN notifies the SMF when it cannot  fulfil a User Plane Security Enforcement with a value of Preferred.  
>
>If the NG-RAN cannot establish redundant user plane for the PDU Session as indicated by the RSN parameter,  the NG-RAN takes the decision on whether to reject the establishment of RAN resources for the PDU Session  based on local policies as described in TS 23.501 [2].

<font color ="red">未实现</font>



### 15.AMF--->SMF

> AMF to SMF: Nsmf_PDUSession_UpdateSMContext Request (SM Context ID, N2 SM information, Request  Type). 

> The AMF forwards the N2 SM information received from (R)AN to the SMF. 

<font color="orange">已实现</font>

>  If the list of rejected QFI(s) is included in N2 SM information, the **SMF shall** release the rejected QFI(s)  associated QoS profiles.  If the N2 SM information indicates failure of user plane resource setup, the **SMF shall** reject the PDU session  establishment by including a N1 SM container with a PDU Session Establishment Reject message (see  clause 8.3.3 of TS 24.501 [25]) in the Nsmf_PDUSession_UpdateSMContext Response in step 17. Step 16 is  skipped in this case and instead the SMF releases the N4 Session with UPF.  If the User Plane Enforcement Policy Notification in the N2 SM information indicates that no user plane  resources could be established, and the User Plane Enforcement Policy indicated "required" as described in  clause 5.10.3 of TS 23.501 [2], the **SMF shall** reject the PDU session establishment by including a N1 SM  container with a PDU Session Establishment Reject message (see clause 8.3.3 of TS 24.501 [25]) in the  Nsmf_PDUSession_UpdateSMContext Response in step 17. Step 16 is skipped in this case. 

<font color="green">SMF do </font>



### 16——skip

### 17.SMF--->AMF

> SMF to AMF: Nsmf_PDUSession_UpdateSMContext Response (Cause).  
>
> The SMF may subscribe to the UE mobility event notification from the AMF (e.g. location reporting, UE  moving into or out of Area Of Interest), after this step by invoking **Namf_EventExposure_Subscribe** service  operation as specified in clause 5.2.2.3.2. For LADN, the SMF subscribes to the UE moving into or out of  LADN service area event notification by providing the LADN DNN as an indicator for the Area Of Interest (see  clause 5.6.5 and 5.6.11 of TS 23.501 [2]).  
>
> After this step, the AMF forwards relevant events subscribed by the SMF. 



# TS23.502 4.2.3.2-1UE Triggered Service Request procedure

<img src="images/image-20210530215721554.png" alt="image-20210530215721554" style="zoom: 67%;" />

![image-20210530215734563](images/image-20210530215734563.png)



