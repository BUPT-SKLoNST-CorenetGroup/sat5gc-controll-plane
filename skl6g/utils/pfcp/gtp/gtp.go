package gtp

import (
	"fmt"
	"os"
	"source/skl6g/utils/pfcp/context"
	"strconv"

	//"os/exec"
)

/*******************************************
*
* Function name	:	add_in_GTP
* Description	: 	add rule or link
* Parameter		:
*        @prefix	network parameters
*        @m_name	module name
*        @r_name	rule name
*        @l_name	link name
*        @r_id		rule id
*        @paras		parameters in the rules
* Return		:	the bash command string
*******************************************/

func add_in_GTP(prefix, m_name, r_name, l_name, r_id string,paras map[string]string) string {
	var result string=prefix+" ./"+ m_name +" add "+ r_name +" "+ l_name +" "+ r_id +" "
	for k, v := range paras {
		result+=k+" "+v+" "
	}
	return result+"\n"
}


/*******************************************
*
* Function name	:	context_to_rule
* Description	: 	Convert PFCPSessionContext into bash command
* Parameter		:
*        @is_upf	is it on the upf side
*        @sc		PFCPSessionContext
* Return		:	the bash command string
*******************************************/

func ran_context_to_rule(sc *context.PFCPSessionContext)  string{
	var prefix,result string
	link_paras:=map[string]string{}

	prefix="sudo"
	link_paras["--ran"]="&"

	result+= add_in_GTP(prefix,"gtp5g-link","","gtp5gtest","",link_paras)+"sleep 0.1\n"

	pdr := sc.CPDRs
		//far
		far_paras:= map[string]string{}
		far_paras["--action"]= strconv.Itoa(int(pdr.FAR.ApplyAction))
		far_paras["--hdr-creation"]= strconv.Itoa(int(pdr.FAR.ForwardingParameters.OuterHeaderCreation))

		s_far:= add_in_GTP(prefix,"gtp5g-tunnel","far","gtp5gtest",strconv.Itoa(int(pdr.FAR.FARID)),far_paras)

		//pdr
		pdr_paras:= map[string]string{}
		pdr_paras["--pcd"]= strconv.Itoa(int(pdr.Precedence))
		pdr_paras["--ue-ipv4"]= pdr.PDI.UEIPAddress
		pdr_paras["--far-id"]= strconv.Itoa(int(pdr.FAR.FARID))

		if pdr.PDI.LocalFTeid!= nil {
			pdr_paras["--f-teid"]=strconv.Itoa(int(pdr.PDI.LocalFTeid.Teid))+" "+pdr.PDI.LocalFTeid.Ipv4Address//+少地址
		}
		//判断条件要修改
		if pdr.OuterHeaderRemoval.Desc!= 0xf {
			pdr_paras["--hdr-rm"]=strconv.Itoa(int(pdr.OuterHeaderRemoval.Desc))
		}

		s_pdr:= add_in_GTP(prefix,"gtp5g-tunnel","pdr","gtp5gtest",strconv.Itoa(int(pdr.PDRID)),pdr_paras)
		result+=s_far + s_pdr
	return result
}


func upf_context_to_rule(sc *context.PFCPSessionContext)  string{
	var prefix,result string
	link_paras:=map[string]string{}

	prefix="${EXEC_NS2}"
	link_paras["&"]=""


	result+= add_in_GTP(prefix,"gtp5g-link","","gtp5gtest","",link_paras)+"sleep 0.1\n"

	pdr := sc.UPDRs
	//far
	far_paras:= map[string]string{}
	far_paras["--action"]= strconv.Itoa(int(pdr.FAR.ApplyAction))
	far_paras["--hdr-creation"]= strconv.Itoa(int(pdr.FAR.ForwardingParameters.OuterHeaderCreation))

	s_far:= add_in_GTP(prefix,"gtp5g-tunnel","far","gtp5gtest",strconv.Itoa(int(pdr.FAR.FARID)),far_paras)

	//pdr
	pdr_paras:= map[string]string{}
	pdr_paras["--pcd"]= strconv.Itoa(int(pdr.Precedence))
	pdr_paras["--ue-ipv4"]= pdr.PDI.UEIPAddress
	pdr_paras["--far-id"]= strconv.Itoa(int(pdr.FAR.FARID))

	if pdr.PDI.LocalFTeid!= nil {
		pdr_paras["--f-teid"]=strconv.Itoa(int(pdr.PDI.LocalFTeid.Teid))+" "+pdr.PDI.LocalFTeid.Ipv4Address//+少地址
	}
	//判断条件要修改
	if pdr.OuterHeaderRemoval.Desc!= 0xf {
		pdr_paras["--hdr-rm"]=strconv.Itoa(int(pdr.OuterHeaderRemoval.Desc))
	}

	s_pdr:= add_in_GTP(prefix,"gtp5g-tunnel","pdr","gtp5gtest",strconv.Itoa(int(pdr.PDRID)),pdr_paras)
	result+=s_far + s_pdr
	return result
}



/*******************************************
*
* Function name	:	GTP_U
* Description	: 	Convert PFCPSessionContext into bash command
* Parameter		:
*        @upf_side	PFCPSessionContext on the upf side
*        @ran_side	PFCPSessionContext on the ran side
* Return		:	no return
*******************************************/

func GTP_U(upf_side,ran_side *context.PFCPSessionContext)  {

	// file path
	bash_path := "C:\\Users\\Administrator\\Desktop\\UPF重构项目\\a.sh"
	config_path := "C:\\Users\\Administrator\\Desktop\\UPF重构项目\\config"

	// open bash_file
	bash_file, err := os.Create(bash_path)
	if err != nil {
		fmt.Println("Failed to open the output bash_file ", bash_path)
		return
	}
	defer bash_file.Close()

	// open config
	config_file, err := os.Create(config_path)
	if err != nil {
		fmt.Println("Failed to open the output config_file ", config_path)
		return
	}
	defer config_file.Close()


	// write to config
	config_head:="ROOT_PATH=`cd .. && pwd`\nLIBGTP5GNL_TOOLS_PATH=${ROOT_PATH}/tools\n\nNS2=\"ns2\"\nNS3=\"ns3\"\n\n"

	NF_CIDR:="NF_CIDR=10.200.0.0/16\n"
	UE_CIDR:="UE_CIDR=60.60.0.0/24\n"
	DN_CIDR:="DN_CIDR=60.60.1.0/24\n"

	RAN_IP:="RAN_IP=10.200.200.10\n"
	UE_IP:="UE_IP=60.60.0.10\n"

	UPF_IP:="UPF_IP=10.200.200.101\n"
	DN_IP:="DN_IP=60.60.1.10\n"

	IUPF_IP:="IUPF_IP=10.200.200.51\n"
	AUPF_IP:="AUPF_IP=${UPF_IP}\n"


	_, err = config_file.WriteString(config_head + NF_CIDR + UE_CIDR + DN_CIDR + RAN_IP + UE_IP + UPF_IP + DN_IP + IUPF_IP + AUPF_IP)
	if err != nil {
		return
	}




	bash_head := "#!/bin/bash\nsource ./config\nEXEC_NS2=\"sudo ip netns exec ${NS2}\"\n\n"
	network_namespace:="# Setup network namespace\nsudo ip netns add ${NS2}\n\n"
	ip_ran := "# Setup RAN part\nsudo ip link add veth0 type veth peer name veth1\nsudo ip link set veth0 up\nsudo ip addr add ${UE_IP} dev lo\nsudo ip addr add ${RAN_IP}/24 dev veth0\n\nsudo ip link set veth1 netns ${NS2}\n\n"
	ip_upf := "# Setup UPF part\n${EXEC_NS2} ip link set lo up\n${EXEC_NS2} ip link set veth1 up\n${EXEC_NS2} ip addr add ${DN_IP} dev lo\n${EXEC_NS2} ip addr add ${UPF_IP}/24 dev veth1\n\ncd ${LIBGTP5GNL_TOOLS_PATH}\n\n"

	// RAN
	RANPart := "echo \"############### RAN Part ###############\"\n"
	RANPart+= ran_context_to_rule(ran_side)
	RANPart+= "sudo ip r add ${DN_CIDR} dev gtp5gtest\n\n"

	// UPF
	UPFPart :="echo \"############### UPF Part ###############\"\n"
	UPFPart+= upf_context_to_rule(ran_side)
	UPFPart+= "${EXEC_NS2} ip r add ${UE_CIDR} dev gtp5gtest\n\n"

	bash_tail:="echo \"############## Stopping ##############\"\nsudo ip link del gtp5gtest\nsudo ip link del veth0\nsudo ip netns del ${NS2}\nsudo ip addr del ${UE_IP}/32 dev lo\n"


	// write to bash
	_, err = bash_file.WriteString(bash_head + network_namespace + ip_ran + ip_upf + RANPart + UPFPart+bash_tail)
	if err != nil {
		return
	}

	// run

	//datapath := "/home/leiye/Desktop"
	//cmd := exec.Command("/home/leiye/Desktop/ce.sh", "")
	//err := cmd.Run()
	//
	//if err != nil {
	//	fmt.Println("xiebile")
	//}
}




//func main() {


	//测试样例*********************************************************
	//var sc PFCPSessionContext
	//var far FAR
	//var pdr PDR
	//sc.PDRs= make(map[uint16]*PDR)
	//sc.PDRs[1]=&pdr
	//sc.PDRs[1].FAR= &far
	//
	//// far gtp5gtest 1 --action 2 --hdr-creation 0 87 ${RAN_IP} 2152
	//sc.PDRs[1].FAR.FARID=1
	//sc.PDRs[1].FAR.ApplyAction=2
	////--hdr-creation <description> <o-teid> <peer-ipv4> <peer-port>
	//oo1 := ForwardingParameters{}
	//oo2 := OuterHeaderCreation{0,2152,net.ParseIP("12.34.56.78").To4(),net.ParseIP("12.34.56.78").To4(),78}
	//sc.PDRs[1].FAR.ForwardingParameters= &oo1
	//sc.PDRs[1].FAR.ForwardingParameters.OuterHeaderCreation = &oo2
	//
	//// pdr gtp5gtest 1 --pcd 1 --hdr-rm 0 --ue-ipv4 ${UE_IP} --f-teid 78 ${UPF_IP} --far-id 1
	//sc.PDRs[1].Precedence=1
	//sc.PDRs[1].OuterHeaderRemoval=0
	//sc.PDRs[1].PDI.UEIPAddress=net.ParseIP("12.34.56.78").To4()
	//sc.PDRs[1].FAR.FARID=1
	//var oo3 FTEID
	//sc.PDRs[1].PDI.LocalFTeid=&oo3
	//sc.PDRs[1].PDI.LocalFTeid.Teid=78
	//sc.PDRs[1].PDI.LocalFTeid.Ipv4Address=net.ParseIP("12.34.56.78").To4()


	//GTP_U(sc,sc)
//}

