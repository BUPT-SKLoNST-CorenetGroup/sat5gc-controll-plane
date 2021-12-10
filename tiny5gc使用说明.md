 tiny5gc按以下顺序进行启动。

虚拟机平台：VMware® Workstation 16 Pro

```bash
# 每次重启后。安装gtp5g内核模块
cd ~/Desktop/gtp5g/、
make
sudo make install

cd ~
# 设定好网络配置，实验开始最先执行
./setup-link.sh

# 以下命令也可以在goland执行
# 启动AMF
cd ~/source/skl6g/nf_services/amf/namf_communication
sudo ip netns exec ns2 /usr/local/go/bin/go run namf_communication.go 8082

# 启动SMF
cd ~/source/skl6g/nf_services/smf/nsmf_pdusession
sudo ip netns exec ns2 /usr/local/go/bin/go run nsmf_pdusession.go

# 启动UPF
cd ~/source/skl6g/utils/pfcp/test/upf
sudo ip netns exec ns2 /usr/local/go/bin/go run main.go

# 启动UE和gNB
cd ~/UERANSIM
sudo build/nr-gnb -c config/free5gc-gnb.yaml
sudo build/nr-ue -c config/free5gc-ue.yaml

# 进行ping连通性测试
ping -I uesimtun0 60.60.1.10

cd ~
# 不要手动执行！UPF接收到PFCP报文后自动执行此脚本，调用此脚本的代码在~/source/skl6g/utils/pfcp/gtp/main.go
./setup-tunnel.sh
# 删除网络环境，实验做完后执行
./remove-env.sh
```

