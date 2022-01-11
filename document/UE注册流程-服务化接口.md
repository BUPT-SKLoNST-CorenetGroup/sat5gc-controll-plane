# 

## TS29.518 Namf_Communication支持的服务

> The Namf_Communication service supports following service operations:
>
> \- UEContextTransfer
>
> \- RegistrationStatusUpdate
>
> \- N1N2MessageTransfer (UE Specific)
>
> \- N1N2TransferFailureNotification (UE Specific)
>
> \- N1N2MessageSubscribe (UE Specific)
>
> \- N1N2MessageUnsubscribe (UE Specific)
>
> \- N1MessageNotify (UE Specific)
>
> \- N2InfoNotify (UE Specific)
>
> \- NonUeN2MessageTransfer
>
> \- NonUeN2InfoSubscribe
>
> \- NonUeN2INfoUnsubscribe
>
> \- N2InfoNotify
>
> \- EBIAssignment
>
> \- CreateUEContext
>
> \- ReleaseUEContext
>
> \- RelocateUEContext
>
> \- CancelRelocateUEContext
>
> \- AMFStatusChangeSubscribe
>
> \- AMFStatusChangeUnsubscribe
>
> \- AMFStatusChangeNotify

## Nsmf_PDUSession支持的服务

![image-20210526154735065](images/image-20210526154735065.png)

## Command Data

### UeContextId

<img src="images/image-20210526095841702.png" alt="image-20210526095841702" style="zoom:67%;" />

### ProblemDetails

<img src="images/image-20210526142047997.png" alt="image-20210526142047997" style="zoom: 67%;" />

### AccessType

![image-20210527104130251](images/image-20210527104130251.png)

### UEContext

已在代码中注释

## Routers

已完成

## Services

api_individual_ue_context_document_service

### UEContextTransfer

> The UEContextTransfer service operation is used during the following procedure:
>
> \-  **General Registration procedure** (see 3GPP TS 23.502 [3], clause 4.2.2.2.2)

#### goal

new amf调用old amf

从old amf中恢复原UE的context到new amf

对应UE注册中的流程：

<img src="images/image-20210525161424848.png" alt="image-20210525161424848" style="zoom: 67%;" />

#### Data Structure

##### UeContextTransferReqData

UE发过来的——UeContextTransferReqData：

<img src="images/image-20210525150921249.png" alt="image-20210525150921249" style="zoom:50%;" />

##### UeContextTransferRspData

AMF返回的——UeContextTransferRspData：

<img src="images/image-20210525151925419.png" alt="image-20210525151925419" style="zoom:50%;" />

#### Procedures

##### 2a On success

> \-  if the **reason attribute is "INIT_REG"** and integrity check is successful, the (source) AMF shall respond with the status code "200 OK". The payload of the response shall be an object of "UeContextTransferRspData" data type, containing:
>
> case a) the representation of the requested **UE Context** **without PDU Session Contexts**; or
>
> case b) the representation of the requested **UE Context** **only containing the "supi" attribute**, **if** the UE is registered in a different access type in the (source) AMF and the source AMF determines based on the PLMN ID of the (target) AMF that there is no possibility for relocating the N2 interface to the (target) AMF.

**IF**

​		reason == INIT_REG **&&** integrity check

**THEN**

​		**IF**

​				1.UE曾在Old AMF以不同的接入方式注册

​				2.Old AMF基于New AMF的PLMN ID确定N2接口无法重定位到New AMF

​		**THEN**

​				UE Context中只有supi属性

​		**ELSE**

​				UE Context中只不含PDU Session Contexts

​		AMF respond **200 OK** && return **UeContextTransferRspData** 

<font color="orange">已实现</font>

---

> If the reason attribute is "**MOBI_REG**" and integrity check is successful, the (source) AMF shall respond with the status code "200 OK". The payload of the response shall be an object of "UeContextTransferRspData" data type, containing:
>
> a)  the representation of the complete UE Context including **available** **MM** and **PDU Session Contexts**; or
>
> b) the representation of the requested UE Context including the **available MM** and **PDU Session Contexts** for the 3GPP access type, if the UE is registered for both 3GPP and non-3GPP accesses in the (source) AMF and the source AMF determines based on the PLMN ID of the (target) AMF that there is no possibility for relocating the N2 interface for non-3GPP access to the (target) AMF.

**IF**

​		reason == MOBI_REG **&&** integrity check

**THEN**

​		**IF**

​				1.UE在Old AMF中有3GPP接入

​				2.UE在Old AMF中有Non_3GPP接入

​				3.Old AMF基于New AMF的PLMN ID确定N2接口无法重定位到Non_3GPP接入的New AMF

​		**THEN**

​				以3GPP接入时的UE Context中包含可用的MM和PDU Session Contexts

​		**ELSE**

​				请求的接入类型对应的UE Context中包含可用的MM和PDU Session Contexts

​		AMF respond **200 OK** && return **UeContextTransferRspData**

<font color="orange">已实现</font>

此处认为UE以3GPP接入Old AMF时保存一个UEContext，以Non_3GPP接入时也保存一个不同的UEContext

<font color="red">后面还有条件未看</font>

---

##### 2b. On failure or redirection

> One of the HTTP status code listed in Table 6.1.3.2.4.4.2-2 shall be returned. For a **4xx/5xx response**, the message body shall contain a **ProblemDetails** structure with the "cause" attribute set to one of the application errors listed in Table 6.1.3.2.4.4.2-2.

figure 6.1.3.2.4.4.2-2：

<img src="images/image-20210526140800757.png" alt="image-20210526140800757" style="zoom:50%;" />

403 404已处理，307 308未处理

<font color="orange">已实现</font>

##### Retrieve UE Context after successful UE authentication

> When a successful UE authentication has been performed after a previous integrity check failure, the NF service consumer (e.g. the target AMF) shall retrieve the UE context by invoking "transfer" service operation on the URI of the "Individual ueContext" resource identified by UE's SUPI. The same requirements in clause 5.2.2.2.1.1 shall be applied with following modifications:
>
> 1. Same as step 1 of figure 5.2.2.2.1.1-1, with following differences:
>
> \-  The {ueContextId} in the URI shall be composed using UE's SUPI, and
>
> \-  The "reason" attribute in request body shall be set to "**MOBI_REG_UE_VALIDATED**", and
>
> \-  The request body shall not include registration request message from UE.
>
> 2. Same as step 2a of figure 5.2.2.2.1.1-1, with following differences:
>
> \-  The (source) AMF shall skip integrity check and shall respond with the status code "200 OK "with the UE Context excluding SeafData and including available PDU Session Contexts

与上面的step1有几点不同：

1. ueContextId是UE的SUPI
2. reason属性是**MOBI_REG_UE_VALIDATED**
3. 请求体不包含UE的registration request message

与上面的step2有几点不同：

1. Old AMF跳过完整性检测
2. 返回值为200，UE Context包含PDU Session Contexts，不包含SeafData

<font color="orange">已实现</font>

#### AddedFunction

为了满足要求添加的函数

```go
func IntegrityCheck
func NonN2Relocation
func GetUEContext
```

#### Questions

##### 1.什么是integrity check？如何进行？

integrity check为NAS-MM层的

见TS 24.501

##### 2.如何根据UEContextId（5G-GUTI）找到对应的UEContext？有无相应的数据结构存储？

自己写一个AMF数据结构并维护，自己写相关的函数

##### 3.如何根据UEContextId（SUPI）找到对应的UEContext？有无相应的数据结构存储？

同Q2

### RegistrationStatusUpdate

> The RegistrationStatusUpdate service operation is used during the following procedure:
>
> **\-  General Registration procedure (see 3GPP TS 23.502 [3], clause 4.2.2.2.2)**
>
> \-  Registration with AMF re-allocation procedure (see 3GPP TS 23.502 [3], clause 4.2.2.2.3)

#### goal

new amf 调用old amf

更新old amf中 UE在new amf注册的状态，以表明UE Context transfer的结果

#### Data Structure

##### UeRegStatusUpdateReqData

<img src="images/image-20210526152005209.png" alt="image-20210526152005209" style="zoom:50%;" />

#### Procedures

##### 1.The NF service consumer——New AMF sends

> The NF service consumer (e.g. target AMF), shall send a POST request to invoke the "transfer-update" custom  operation on the URI of an "Individual ueContext" resource, to update the source AMF of the status of the UE  registration at the target AMF. The UE's 5G-GUTI is included as the UE identity.

New AMF发送POST请求到Old AMF的RegistrationStatusUpdate服务

**其中的UEContextID为5G-GUTI** 

---

> The request payload shall include the transferStatus attribute set to "TRANSFERRED" if the UE context transfer  was completed successfully (including the case where only the supi was transferred to the target AMF during the UE  context transfer procedure) or to "NOT_TRANSFERRED" otherwise.

**IF**

​		UE context transfer成功（包含只发送supi的情况）

**THEN**

​		transferStatus属性置为**TRANSFERRED**

**ELSE**

​		transferStatus属性置为**NOT_TRANSFERRED**

<font color="orange">已实现</font>

---

> If any network slice(s) become no longer available and there are PDU Session(s) associated with them, the target  AMF shall include these PDU session(s) in the **toReleaseSessionList** attribute in the payload.

**IF**

​		1.无网络切片可用

​		2.有与网络切片相关的PDU会话

**THEN**

​		New AMF应该在**toReleaseSessionList**属性中包含这些PDU会话

<font color="red">未实现</font>

---

> If the target AMF selects a new PCF for AM Policy and/or UE policy other than the one which was included in the  UeContext by the old AMF, the target AMF shall set pcfReselectedInd to true. 

**IF**

​		New AMF为AM Policy和/或UE Policy选择了一个新的PCF，这个PCF不是Old AMF发来的那个

**THEN**

​		New AMF设置**pcfReselectedInd**属性为true

<font color="red">未实现</font>

---

> The NF service consumer shall include the smfChangeInfoList attribute including the UE's PDU Session ID(s) for  which the I-SMF or V-SMF has been changed or removed, if any, with for each such PDU session, the related  smfChangeIndication attribute set to "CHANGED" or "REMOVED", if the I-SMF is changed or removed  respectively, or set to "CHANGED" if the V-SMF is changed.

**IF**

​		I-SMF or V-SMF已经被改变或移除

**THEN**

​		1.New AMF设置包含UE's PDU Session ID的**smfChangeInfoList** 属性

​		2.对每一个这样的PDU session，**smfChangeIndication** 属性设置为"CHANGED" or "REMOVED"

**IF**

​		I-SMF被分别改变或移除或者V-SMF被改变

**THEN**

​		**smfChangeIndication** 属性设置为"CHANGED"

<font color="red">未实现</font>

---

##### 2.The NF service producer——Old AMF does

> Once the update is received, the source AMF shall:
>
> \-  **remove** the individual ueContext resource and **release** any PDU session(s) in the toReleaseSessionList attribute, **if** the transferStatus attribute included in the POST request body is set to "**TRANSFERRED**" and if the source AMF **transferred** the complete UE Context including all MM contexts and PDU Session Contexts. The source AMF **may choose** to start a timer to supervise the release of the UE context resource and may keep the individual ueContext resource until the timer expires. If the **pcfReselectedInd** is set to true, the source AMF shall **terminate** the AM Policy Association and/or the UE Policy Association that the source AMF has to the old PCF.
>

**IF**

​		1.transferStatus == **TRANSFERRED**

 		2.old amf发送了完整的**包含MM和PDU会话的UE Context**（对应于reason == MOBI_REG **&&** integrity

​		 check）

**THEN**

​		old amf**移除**individual ueContext resource，**释放**PDU in toReleaseSessionList 

**IF** 

​		**pcfReselectedInd** == true

**THEN**

​		old amf 应该对old pcf结束其有的AM Policy Association 并且/或者UE Policy Association

<font color="orange">已实现</font>

---

> \-  keep the UE context only including the MM context and PDU session(s) associated to the non-3GPP access, **if** the transferStatus attribute included in the POST request body is set to " **TRANSFERRED**" and **if** the source AMF did not transfer the MM context and PDU Session Contexts for the non-3GPP access type; the AMF shall release any PDU session(s) in the **toReleaseSessionList** attribute. The source AMF may choose to start a timer and keep the MM context and PDU session(s) associated to the 3GPP access until the timer expires.

**IF**

​		1.transferStatus == **TRANSFERRED**

​		2.old amf 没有对non-3GPP接入的new amf发送MM和PDU——对应UEContextTransfer 2a条件中的逆

**THEN**

​		old amf **保持**仅含有non-3GPP接入相关的MM和PDU的UEContext，**释放**PDU in toReleaseSessionList 

<font color="orange">已实现</font>

---

> \-  keep the UE Context as if the context transfer procedure had not happened if the transferStatus attribute included in the POST request body is set to "NOT_TRANSFERRED".

**IF**

​		transferStatus == NOT_TRANSFERRED

**THEN**

​		保持UE Context，好似context transfer procedure未发生

<font color="orange">已实现</font>

---

##### 2a.  On Success——Old AMF returns

> The source AMF shall respond with the status code "200 OK" if the request is accepted. If the **smfChangeInfoList** attribute was received in the request, the source AMF shall release the SM context at the I-SMF or V-SMF only, for all the PDU sessions listed in the smfChangeInfoList attribute with the smfChangeIndication attribute set to "CHANGED" or "REMOVED".

**IF**

​		smfChangeInfoList 不为空

**THEN**

​		对于将smfChangeIndication属性设置为“ CHANGED”或“ REMOVED”的smfChangeInfoList属性中列出的所		有PDU会话，源AMF仅应在I-SMF或V-SMF上释放SM上下文

<font color="red">未实现</font>

---

> If some PDU sessions are not supported by the target AMF and thus not transferred to the target AMF, the source AMF shall release these PDU sessions after this step.

**IF** 

​		old amf因为new amf 不支持一些PDU sessions而未发送

**THEN**

​		old amf 应该在上一步之后释放这些PDU sessions

<font color="red">未实现</font>

---

##### 2b.  On failure or redirection

<img src="images/image-20210526170029747.png" alt="image-20210526170029747" style="zoom:50%;" />

其中，307,308<font color="red">未实现</font>

#### AddedFunction

```go
func ReleaseToReleaseSessionList
func ReleasePDUSession
func SendCompleteUEContext
func TerminateAMPolicyAssociationOrAndUEPolicyAssociation
func ReleaseUEContextResource
```



#### Questions

### N1N2MessageTransfer

> The N1N2MessageTransfer service operation is used by a NF Service Consumer to transfer N1 and/or N2 information to the UE and/or 5G-AN through the AMF in the following procedures:
>
> \-  Network triggered Service Request (see clause 4.2.3.3 of 3GPP TS 23.502 [3])
>
> **\-  PDU Session establishment (see clause 4.3.2 of 3GPP TS 23.502 [3])**
>
> \-  PDU Session modification (see clause 4.3.3 of 3GPP TS 23.502 [3])
>
> \-  PDU Session release (see clause 4.3.4 of TS 3GPP 23.502 [3])

<img src="images/image-20210527090516971.png" alt="image-20210527090516971" style="zoom:50%;" />

#### goal

> transfer N1 and/or N2 information to the UE and/or 5G-AN through the AMF

#### Data Structure

##### N1N2MessageTransferReqData

<img src="images/image-20210527092134447.png" alt="image-20210527092134447" style="zoom:67%;" />

<img src="images/image-20210527092247329.png" alt="image-20210527092247329" style="zoom:67%;" />

<img src="images/image-20210527092314859.png" alt="image-20210527092314859" style="zoom:67%;" />![image-20210527092332407](images/image-20210527092332407.png)

<img src="images/image-20210527092314859.png" alt="image-20210527092314859" style="zoom:67%;" />![image-20210527092332407](images/image-20210527092332407.png)

##### N1N2MessageTransferRspData

<img src="images/image-20210527092417420.png" alt="image-20210527092417420" style="zoom: 80%;" />

##### N1N2MessageTransferError

<img src="images/image-20210527092054446.png" alt="image-20210527092054446" style="zoom: 67%;" />

#### Procedures

##### **2xx Response Cases**

> **Case A: When UE is CM-IDLE in 3GPP access and the associated access type is 3GPP access:**
>
> a)  Same as step 2a of Figure 5.2.2.3.1.1-1, the AMF should respond with the status code "200 OK", if "**skipInd**" attribute is set to "true" in the request body, with a response body that carries the cause "**N1_MSG_NOT_TRANSFERRED**".
>
> b) Same as step 2a of Figure 5.2.2.3.1.1-1, the AMF shall respond with the status code "202 Accepted", if the asynchronous type communication is invoked and hence the UE is not paged, update the UE context and **store N1 and/or N2 information** and **initiate communication** with the UE and/or 5G-AN when the UE becomes reachable. In this case the AMF shall provide the URI of the resource in the AMF in the "Location" header of the response, which contains information regarding the stored N1/N2 message. The AMF shall also provide a response body containing the cause, "**WAITING_FOR_ASYNCHRONOUS_TRANSFER**" that represents the current status of the N1/N2 message transfer;
>
> c)  Same as step 2a of Figure 5.2.2.3.1.1-1, the AMF shall respond with the status code "202 Accepted", if paging is issued when the UE is in CM-IDLE and reachable for 3GPP access, with a response body that carries a cause "**ATTEMPTING_TO_REACH_UE**" as specified in clause 4.2.3.3 and 5.2.2.2.7 of 3GPP TS 23.502 [3].

**前提条件：UE在3GPP接入是CM-IDLE且接入类型是3GPP**

a:

**IF**

​		skipInd == true

**THEN**

​		设置返回体中的cause为**N1_MSG_NOT_TRANSFERRED**，返回码为200

<font color="orange">已实现</font>

---

b:

**IF**

​		asynchronous type communication is invoked and hence the UE is not paged

**THEN**

​		1.更新 UEContext

​		2.存储N1N2信息并在UE可达时初始化和UE/RAN的通信

​		3.AMF在回复的Location头部中提供资源的URI，包含有存储的N1N2信息

​		4.返回体中的cause为**WAITING_FOR_ASYNCHRONOUS_TRANSFER**，返回码为202

---

c:

**IF**

​		paging is issued when the UE is in CM-IDLE and reachable for 3GPP access

**THEN**	

​		设置返回体中的cause为**ATTEMPTING_TO_REACH_UE**，返回码为202

---

> **Case B: When UE is CM-IDLE in Non-3GPP access but CM-CONNECTED in 3GPP access and the associated access type is Non-3GPP access:**
>
> a)   Same as step 2a of Figure 5.2.2.3.1.1-1, the AMF shall respond with the status code "200 OK" with cause "**N1_N2_TRANSFER_INITIATED**" and initiate N1 NAS SM message transfer via 3GPP access, if the NF service consumer (i.e. SMF) requests to send only N1 NAS SM message without any associated N2 SM information, and the current access type related to the PDU session is Non-3GPP access and the UE is CM-CONNECTED in 3GPP access.
>
> b) Same as step 2a of Figure 5.2.2.3.1.1-1, the AMF shall respond with the status code "202 Accepted", if NAS Notification procedure is issued when the UE is in CM-CONNECTED in 3GPP access, with a response body that carries a cause "**ATTEMPTING_TO_REACH_UE**" as specified in step 4c of clause 4.2.3.3 and 5.2.2.2.7 of 3GPP TS 23.502 [3].

**前提条件：当UE在非3GPP接入中为CM-IDLE但在3GPP接入中为CM-CONNECTED并且关联的接入类型为Non-3GPP接入时**

a:

**IF**

​		1.调用者（如SMF）请求只发送没有任何相关N2 SM信息的N1 NAS SM 信息

​		2.当前PDU会话的接入类型是非3GPP

​		3.UE在3GPP接入中是CM-CONNECTED         

**THEN**

​		1.设置返回体中的cause为**N1_N2_TRANSFER_INITIATED**，返回码为200

​		2.通过3GPP接入初始化N1 NAS SM message<font color="red">未实现</font>

<font color="orange">已实现</font>

---

b:

**IF**

​		UE处于3GPP接入的 CM-CONNECTED状态时执行了NAS Notification 程序

**THEN**

​		设置返回体中的cause为**ATTEMPTING_TO_REACH_UE**，返回码为202

<font color="orange">已实现</font>

---

> **Case C: When UE is CM-IDLE in both Non-3GPP access and 3GPP access and the associated access type is Non-3GPP access:**
>
> **All the bullets specified in Case A are applicable.**
>
> The NF Service Consumer shall not send any further signalling for the UE if it receives a POST response body with a cause "**ATTEMPTING_TO_REACH_UE**" unless it has higher priority signalling. In such a case the response shall include the "Location" header containing the URI of the resource created in the AMF, which holds the **status of the N1/N2 message transfer**, e.g. ".../n1-n2-messages/{n1N2MessageId}". The AMF shall:
>
> \-  **store** the N1 and/or N2 information related to 3GPP access and, when the UE responds with a Service Request, shall **initiate** communication with the UE and/or 5G-AN using the stored N1 and/or N2 information;
>
> \-  **store** the N1 NAS SM information related to Non-3GPP access if no N2 information was received and the AMF initiated paging towards the UE. Later when the UE responds with a Service Request,the AMF shall **initiate** communication with the UE using the stored N1 information via 3GPP access;
>
> \-  inform the SMF which invoked the service operation, that the access type of the PDU Session can be changed from Non-3GPP access to 3GPP access as specified in clause 5.2.2.3.2.1 of 3GPP TS 29.502 [16], when the UE responds with a "**List Of Allowed PDU Sessions**" and the indicated non-3GPP PDU session of the N2 (and N1 if received) information is included in the list; or
>
> \-  notify the NF which invoked the service operation, as specified in clause 5.2.2.3.2, if the Notification URI is provided, when the AMF determines that the paging or NAS Notification has failed or when the UE responds with a "**List Of Allowed PDU Sessions**" and the indicated Non-3GPP PDU session of the N2 (and N1 if received) information is not included in the list.

**前提条件：当UE在3GPP接入和非3GPP接入中均为CM-IDLE且关联的接入类型为Non-3GPP接入时**

1. **All the bullets specified in Case A are applicable.**
2. **存储**3GPP接入相关的N1/N2信息，且当UE回复服务请求时，应该使用存储的N1/N2消息初始化与UE/5G-AN的通信
3. **如果**没有收到N2信息且AMF初始化UE传呼，**存储**与非3GPP接入N1 NAS SM信息，之后当UE回复服务请求，AMF应该使用存储的N1信息通过3GPP接入初始化与UE的通信
4. 当UE用**List Of Allowed PDU Sessions**作为回复且N2信息的非3GPP的PDU会话包含在列表中，**通知**唤起服务操作的SMF，PDU会话的接入类型可以由非3GPP接入变为3GPP接入**或者**
5. 当AMF确定了传呼或者NAS Notification已经失败，或者当UE回复**List Of Allowed PDU Sessions**且N2信息的非3GPP的PDU会话不在列表中，如果提供了Notification URI，则通知唤起服务的NF

##### 4xx Response Cases

> \-  Same as step 2b of Figure 5.2.2.3.1.1-1, the AMF shall respond with status code "409 Conflict" in the following cases:



> \-  if the UE is in 3GPP access and there is already an ongoing paging procedure with higher or same priority, the AMF shall set the application error as "**HIGHER_PRIORITY_REQUEST_ONGOING**" in the "cause" attribute of the ProblemDetails structure of the POST response body. The AMF **may provide** a retry timer value to the NF Service Consumer in order for the NF Service Consumer to retry the request after the expiry of the timer. When the retry timer is provided, the NF Service Consumer shall not initiate the downlink messaging until the timer expires. The AMF **may also provide** the ARP value of the QoS flow that has triggered the currently ongoing highest priority paging, so that the NF Service Consumer (e.g. SMF) knows that if any subsequent trigger initiating downlink messaging for a QoS flow with the same or lower priority happens.

**IF**

​		1.UE 是3GPP接入 

​		2.已经存在进行中的更高或同等优先级的传呼程序

**THEN**

​		1.AMF设置ProblemDetails.cause为**HIGHER_PRIORITY_REQUEST_ONGOING**，返回码为409并返回

​		2.**可能**提供如上的其他属性

<font color="orange">已实现</font>

---

> \-  if there is an ongoing registration procedure (see clause 4.2.3.3 of 3GPP TS 23.502 [3]) the AMF shall set the application error as "**TEMPORARY_REJECT_REGISTRATION_ONGOING**" in the "cause" attribute of the ProblemDetails structure in the POST response body;

**IF**

​		已经有正在进行的注册程序

**THEN**

​		AMF设置ProblemDetails.cause为**TEMPORARY_REJECT_REGISTRATION_ONGOING**，返回码为409并返回

<font color="orange">已实现</font>

---

> \-  if this is a request to transfer a N2 PDU Session Resource Modify Request or a N2 PDU Session Resource Release Command to a 5G-AN and if the UE is in CM-IDLE state at the AMF for the Access Network Type associated to the PDU session (see clauses 4.3.3 and 4.3.4 of 3GPP TS 23.502 [3] and clause 5.3.2.1 of 3GPP TS 23.527 [33]), the AMF shall set the application error "**UE_IN_CM_IDLE_STATE**" in the "cause" attribute of the ProblemDetails structure in the POST response body.

**IF**

​		1.请求要转移N2 PDU Session Resource Modify Request或者N2 PDU Session Resource Release

​		Command to a 5G-AN

​		2.UE在AMF的与PDU会话关联的接入网络类型中处于**CM-IDLE**状态

**THEN**

​		AMF设置ProblemDetails.cause为**UE_IN_CM_IDLE_STATE**，返回码为409并返回

<font color="orange">已实现</font>

---

> \-  if there is an ongoing Xn or N2 handover procedure (see clause 4.9.1.2.1 and 4.9.1.3.1 of 3GPP TS 23.502 [3]) the AMF shall set the application error as "TEMPORARY_REJECT_HANDOVER_ONGOING" in the "cause" attribute of the ProblemDetails structure in the POST response body, if the AMF rejects the request due to the on-going handover.

**IF**

​		1.有一个进行中的Xn或者N2 handover

​		2.AMF拒绝这个request

**THEN**

​		AMF设置ProblemDetails.cause为**TEMPORARY_REJECT_HANDOVER_ONGOING**，返回码为409并返回

<font color="orange">已实现</font>

---

> \-  if the RAT Type is NB-IoT, and the UE already has 2 PDU Sessions with active user plane resources, the AMF shall set the application error as "MAX_ACTIVE_SESSIONS_EXCEEDED" in POST response body.

**IF**

​		1.RAT类型是NB-IoT

​		2.UE已经有2个带有活动的用户面资源的PDU会话

**THEN**

​		AMF设置ProblemDetails.cause为**MAX_ACTIVE_SESSIONS_EXCEEDED**，返回码为409并返回

<font color="orange">已实现</font>

---



> \-  Same as step 2b of Figure 5.2.2.3.1.1-1, the AMF shall respond with the status code "403 Forbidden", if the UE is in a **Non-Allowed Area** and the service request is not for regulatory prioritized service. The AMF shall set the application error as "UE_IN_NON_ALLOWED_AREA" in POST response body.

**IF**

​		1.UE处于Non-Allowed Area

​		2.服务请求不适用于监管优先服务

**THEN**

​		AMF设置ProblemDetails.cause为**UE_IN_NON_ALLOWED_AREA**，返回码为403并返回

<font color="orange">已实现</font>

---

> \-  Same as step 2b of Figure 5.2.2.3.1.1-1, the AMF shall respond with the status code "403 Forbidden ", if the NF service consumer (e.g. an LMF) is requesting to send N1 LPP message to the UE and the UE has indicated that it does not support LPP in N1 mode during registration procedure (see clause 5.5.1.2.2 and 5.5.1.3.2 of 3GPP TS 24.501 [11]). The AMF shall set the application error to "UE_WITHOUT_N1_LPP_SUPPORT" in POST response body.

**IF**

​		1.调用者NF请求发送N1 LPP消息给UE

​		2.UE声明在注册阶段不支持N1模式的LPP

**THEN**

​		AMF设置ProblemDetails.cause为**UE_WITHOUT_N1_LPP_SUPPORT**，返回码为403并返回

<font color="orange">已实现</font>

---

##### 5xx Response Cases

> \-  Same as step 2b of Figure 5.2.2.3.1.1-1, the AMF shall respond with the status code "504 Gateway Timeout", if the UE is currently unreachable (e.g., due to the UE in MICO mode, the UE using extended idle mode DRX or the UE is only registered over Non-3GPP access and its state is CM-IDLE). The AMF shall set the application error as "**UE_NOT_REACHABLE**" in POST response body. If **Extended Buffering Support** Indication is received in the request, the AMF shall include the **Estimated Maximum Waiting time** in the response body when the message is rejected due to the UE in MICO mode or the UE using extended idle mode DRX.

**IF**

​		UE当前不可达

**THEN**

​		AMF设置ProblemDetails.cause为**UE_NOT_REACHABLE**，返回码为504并返回

**IF**

​		请求中收到**Extended Buffering Support**

**THEN**

​		在消息被拒接时，返回体中应该包含**Estimated Maximum Waiting time**

<font color="orange">已实现</font>

#### Questions

##### 1.如何判断UE是否是CM-IDLE状态以及UE的接入类型

