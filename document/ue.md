# 1.AnMessage

这里使用5G-GUTI进行**Initial Registration**

## 注册参数

### AN Parameters

#### 5G-S-TMSI

<5G-S-TMSI> = <amf_set_id> <amf_pointer_id> <5G-TMSI>

方便起见，这里直接取00000000

#### PLMN ID

From:TS29.571

<img src="images/image-20210531095800528.png" alt="image-20210531095800528" style="zoom:50%;" />

<img src="images/image-20210531095946599.png" alt="image-20210531095946599" style="zoom:50%;" />

这里取中国的MCC：460

这里取中国移动的MNC：00

综上，PLMNID = MCC + MNC = 46000(对应中国移动)

https://zh.wikipedia.org/wiki/%E7%A7%BB%E5%8A%A8%E8%AE%BE%E5%A4%87%E7%BD%91%E7%BB%9C%E4%BB%A3%E7%A0%81#%E5%9C%8B%E9%9A%9B

---

#### NSSAI

>  Whether and how the UE includes the NSSAI information as part of the AN parameters is dependent  on the value of the Access Stratum Connection Establishment NSSAI Inclusion Mode parameter, as specified in  clause 5.15.9 of TS 23.501 [2].

这里先不管UE是如何包含NSSAI的

直接设置参数即可

<img src="images/image-20210531105337740.png" alt="image-20210531105337740" style="zoom:67%;" />



这里设置

sst = 1，sd为空

#### Establishment cause

共有四个，对应四个不同的注册请求

这里选择**INIT_REG**

#### IAB-Inditication

不选择这个参数，置为空

### Registration Request

> a 5G-GUTI mapped from an EPS GUTI, if the UE has a valid EPS GUTI.

这里对应这句，假定UE有有效的EPS GUTI

因此，UE在Registration Request中**不**使用native 5G-GUTI，UE在AN parameters中**不**需要标出GUAMI

#### 5G-GUTI



<img src="images/image-20210520145122375.png" alt="image-20210520145122375" style="zoom: 50%;" />

##### PLMN ID

From:TS29.571

<img src="images/image-20210531095800528.png" alt="image-20210531095800528" style="zoom:50%;" />

<img src="images/image-20210531095946599.png" alt="image-20210531095946599" style="zoom:50%;" />

这里取中国的MCC：460

这里取中国移动的MNC：00

综上，PLMNID = MCC + MNC = 46000(对应中国移动)

https://zh.wikipedia.org/wiki/%E7%A7%BB%E5%8A%A8%E8%AE%BE%E5%A4%87%E7%BD%91%E7%BB%9C%E4%BB%A3%E7%A0%81#%E5%9C%8B%E9%9A%9B

##### AMF ID

<img src="images/image-20210531100452152.png" alt="image-20210531100452152" style="zoom:50%;" />

方便起见，这里直接取000000

##### 5G TMSI

方便起见，这里直接取00000000

---

**综上，选择的5G-GUTI为4600000000000000000**

# 2.AMF Selection

不实现，直接选择

# 3.N2Message

## N2 parameters

### 1.PLMN ID

同step1，**实现**

### 2.UE小区的位置信息和小区标识

未实现

### 3.UE Context Request

> UE Context Request指示的是那些需要在NG-RAN这边设置安全信息的UE Context, 我们先忽略这种情况

未实现

### 4.Establishment cause

同step1，如果有，则要包含，**实现**

### 5.IAB-Indication

同step1，如果有，则要包含，**实现**

### 6.Mapping Of Requested NSSAI

若可用，则要包含，**实现**

## Registration Request

同 step1，gnb处不作改动