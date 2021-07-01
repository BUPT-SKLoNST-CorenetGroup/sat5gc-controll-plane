# 重构 PFCP

## 开发目录结构

```
   目录树如下：
```

```

    └── skl6g                 // 项目目录
        ├── config             // 配置目录
        ├── logs               
        ├── nf_services             
        └── util
              ├── nas
              ├── ngap
              ├── pfcp
              │     ├── context //封装handler处理字段信息
              │     ├── N4
              │     │    ├── dispatcher //捕获request/response信息
              │     │    ├── handler //处理收到的request/response信息
              │     │    ├── transport //封装包
              │     │    └── udp //udp发送/接收包
              │     └── test
              │           ├── smf //测试发送请求
              │           └── upf //接收请求，并发送回答
              └── sctp
```

## PFCP 参与流程（自动机）

### 启动流程 --PFCP相关

- PFCP Association Setup Request
- PFCP Association Setup Response
- PFCP Heartbeat Request
- PFCP Heartbeat Response
- 此后循环Heartbeat...

![](C:\Users\Administrator\Desktop\smf-1.jpg)
![](C:\Users\Administrator\Desktop\upf-1.jpg)

### 业务流程

#### 5GC PDU Session Establishment PDU会话建立流程


1. UE-AMF PDU Session Establishment Request 发起PDU会话建立请求

2. SMF Selection SMF的选择

3. AMF-SMF SmContextCreate会话管理上下文创建请求

   3.1 Nsmf_SmContextCreateRequest

   3.2 Nsmf_SmContextCreateResponse

4. SMF-UDM Registration/Subscription retrive/Subscription for updates

   4.1 Nudm_RegistrationSMFRequest

   4.2 Nudm_RegistrationSMFResponse

   4.3 Nudm_GetUESessionManagementSubscriptionDataRequest

   4.4 Nudm_GetUESessionManagementSubscriptionDataResponse

5. SMF-AMF Nsmf_SmContextCreateResponse

6. PDU Session authertication/authiorization

7. SMF-PCF SM Policy Association Establishment

8. SMF_UPF Selection

9. SMF 初始化 SM Policy Association Modification（内）

10. **SMF-UPF PFCPSessionEstablishment**

    选择好UPF后，SMF向UPF发起PFCP会话建立请求，下发QoS Flow控制的参数。

    10.1 **PFCPSessionEstablishmentRequest**

    请求UPF的转发规则

    10.2 **PFCPSessionEstablishmentResponse**

    UPF接受SMF发送的PFCP会话建立请求，回送Accept。

11. Namf\_Communication_N1N2MessageTransfer

12. N2PDUSessionRequest（PDUSession ResourceSetupRequest）

13. RAN-UE PDU Session Establishment Accept

14. PDUSessionResourceSetupResponse

15. AMF-SMF Nsmf_PDUSessionUpdateSMContextRequest

16. **SMF-UPF PFCPSessionModification**

    16.1 **PFCPSessionModificationRequest**

    接收到AMF转发的RAN侧发送来的会话管理消息，SMF向UPF发送PFCP会话更新请求，请求中更新了FAR-ID，TEID和IPv6信息，对应UPF的SEID和IPv6地址，此PDU会话的通路建立起来。

    16.2 **PFCPSessionModificationResponse**

    UPF对SMF发起的PFCP会话修改请求进行响应，发送request-acceptd进行确认

17.Nsmf_PDUSessionUpdateSMContextResponse

SMF向AMF回送PDU会话上下文更新成功的响应。