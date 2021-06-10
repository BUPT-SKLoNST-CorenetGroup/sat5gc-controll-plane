## 开发文档

# 此为NGAP分支，请自行更新readme



### 1. 目录结构

​	源代码位于/src/skl6g下，目录树结构为如下。为了尽可能的减少网络依赖，目前已尽可能的将依赖的文件get到了项目目录下，方便直接开发调试。

​	/config下为基础组件和各微服务的配置，暂时还没有写成yaml的格式，后续改进。

​	/log下为生成的log，echo的log会自行记录，各微服务的log需自行记录，格式见后文。

​	/nf_services为各网元微服务的源码，其中一级目录为网元名称（如/amf，/smf）。一级目录下包含/models，为该网元微服务的yaml集合生成的model文件集合，目前为了防止出现同名冲突，暂时不合并。其余文件夹为各微服务归属文件夹。以/nf_services/smf/nsmf_pdusession为例，其中/auth为支持TLS的pem文件，/service为其接口服务，也是**服务化接口开发的同学主要负则的部分**，同名的go文件包含微服务的main函数，即配置和部署。

​	/util目录下为其他工具组件，其中**包含协议栈开发的同学主要负责的各个目录**，后续依赖包整合之后也会放在这里。

​	目录树如下：

```
ROOT PATH OF THE PROJECT, BOTH ON WINDOWS AND LINUX (using Goland) !
.
├── bin
├── pkg
│   └── windows_amd64
└── src							
    ├── github.com					// github go项目的源码，减少网络依赖
    ├── golang.org					// mongodb-go源码
    ├── go.mongodb.org					// golang官方源码
    ├── google.golang.org				// google第三方库
    ├── gopkg.in						
    └── skl6g						// 项目目录
        ├── config					// 配置目录
        │   ├── cfgfile
        │   └── cfginstance
        ├── logs					// log目录,bad for ehco.log so far
        └── nf_services				// 服务化接口目录
            ├── amf
            │   └── namf_communication
            │       └── auth
            └── smf
                ├── models			// OpenAPI生成的所有SMF微服务的models
                └── nsmf_pdusession		// 微服务目录
                    ├── auth			// TLS所用pem
                    ├── logger		// 该服务初始化的logger
                    └── services		// OpenAPI生成的所有AMF微服务的api
```





### 2. Detail修改

### 2.1 OpenAPI生成的文件

#### 2.1.1 生成文件的分离

​	OpenAPI生成的文件一共两类，一类是model_XXX.go，即model文件，统一放在/models目录下；另一类为api_XXX.go，即接口文件，统一放在各网元微服务的/services目录下。服务化接口开发的主要工作是**完善api中的消息处理逻辑**。

### 2.1.2 api文件的修改

​	由于只使用OpenAPI生成的接口文件，并不使用OpenAPI的Server，所以接口函数文件要重写，服务器的路由也需要重写，即删除XXX_collection.go文件并重写XXX_service.go文件。具体如下，以api_pdu_sessions_collection_service为例：

```
// 原先的func
//PostPduSessions - Create
//func PostPduSessions(ctx context.Context, pduSessionCreateData models.PduSessionCreateData) (openapi.ImplResponse, error) {
//	
//}

// 修改后的func
// 接口为统一格式，函数名不变
func PostPDUSession(c echo.Context) error{
	var sessionData models.PduSessionCreateData
	//entity := "{\"mnc\":\"VP\", \"mcc\":\"Noone\"}"

	// 从request中取body
	result, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		fmt.Println("ioutil.ReadAll err:", err)
		return err
	}
	fmt.Println(result)
	//fmt.Println([]byte(entity))

	//以json格式解码
	er := json.Unmarshal(result, &sessionData)
	if er != nil {
		fmt.Println("json.Unmarshal err:", err)
		return er
	}

	print(sessionData.Supi + strconv.Itoa(int(sessionData.PduSessionId)))
	
	// 用定义的logger记录具体消息
	logs.GetCommonLogger().Infow("From AMF" + string(result))
	
	// 处理逻辑，此处略过
	
	// 返回值，根据不同情况返回值不相同，此处仅为测试
	return c.String(http.StatusOK, "Interface Test")
}
```

### 2.2 Logger的使用

​		目前写了一个CommonLogger.go，位于/logs目录下开发的同学可以参照这个来写各个微服务自己使用的Logger，但目前log文件的位置还有点问题，后续会调整。

```

// 调用形式基本就是类似的，用package中定义变量的Get方法，后续的接口为zap.SugaredLogger类的接口
// 可以参考文档
logs.GetCommonLogger().Infow("From AMF" + string(result))
```

### 2.3 MongoDB

​		暂时用不上。

### 2.4 Neo4j

​		暂时用不上。

### 3. 相关链接

​		目前文档还比较简单，后续会整理成完整的文档，放到doc代码库的目录下。

**Echo Go Server：**

[echo server简单示例教程](https://www.cnblogs.com/remixnameless/category/1921316.html)

[echo sample，一个比较完整的后端](https://github.com/pangpanglabs/echosample)

**Zap Logger:**

[zap 自定义日志及输出](http://docs.lvrui.io/2020/03/25/go%E8%AF%AD%E8%A8%80zap%E6%97%A5%E5%BF%97%E8%87%AA%E5%AE%9A%E4%B9%89%E8%BE%93%E5%87%BA/)

[zap-example, 官方API的一些使用](https://github.com/sandipb/zap-examples)

**Validator：**

[数据校验项目，后续可能用到](https://github.com/go-playground/validator)

