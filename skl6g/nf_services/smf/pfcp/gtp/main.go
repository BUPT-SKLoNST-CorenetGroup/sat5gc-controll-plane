package gtp

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"

	"source/skl6g/nf_services/smf/pfcp/context"
	//"os/exec"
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

<<<<<<< HEAD
var config *context.Config

func add_in_GTP(prefix, m_name, r_name, l_name, r_id string, paras map[string]string) string {
	var result string = prefix + config.ToolsPath + m_name + " add " + r_name + " " + l_name + " " + r_id + " "
	for k, v := range paras {
		result += k + " " + v + " "
	}
	return result + "\n"
}

=======

var config *context.Config

func add_in_GTP(prefix, m_name, r_name, l_name, r_id string,paras map[string]string) string {
	var result string=prefix+config.ToolsPath+ m_name +" add "+ r_name +" "+ l_name +" "+ r_id +" "
	for k, v := range paras {
		result+=k+" "+v+" "
	}
	return result+"\n"
}


>>>>>>> smf
/*******************************************
*
* Function name	:	context_to_rule
* Description	: 	Convert PFCPSessionContext into bash command
* Parameter		:
*        @is_upf	is it on the upf side
*        @sc		PFCPSessionContext
* Return		:	the bash command string
 *******************************************/

<<<<<<< HEAD
func upf_context_to_rule(upfsc, ransc *context.PFCPSessionContext) string {
	var prefix, result string
	link_paras := map[string]string{}

	//prefix="echo "+ config.OsPassword +" |${EXEC_NS2}"
	prefix = ""
	link_paras["&"] = ""

	//result+= add_in_GTP(prefix,"gtp5g-link","","gtp5gtest","",link_paras)+"sleep 0.1\n"

	//far
	pdr1 := ransc.CPDRs
	pdr2 := upfsc.UPDRs

	far1_paras := map[string]string{}
	far1_paras["--action"] = strconv.Itoa(int(pdr2.FAR.ApplyAction))

	far2_paras := map[string]string{}
	far2_paras["--action"] = strconv.Itoa(int(pdr1.FAR.ApplyAction))
	far2_paras["--hdr-creation"] = strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.OuterHeaderCreationDescription)) + " " +
		strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.Teid)) + " " + "${RAN_IP}" + " " +
		strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.PortNumber))

	s_far := add_in_GTP(prefix, "gtp5g-tunnel", "far", "gtp5gtest", strconv.Itoa(int(pdr2.FAR.FARID)), far1_paras) +
		add_in_GTP(prefix, "gtp5g-tunnel", "far", "gtp5gtest", strconv.Itoa(int(pdr1.FAR.FARID)), far2_paras)
=======
func upf_context_to_rule(upfsc,ransc *context.PFCPSessionContext)  string{
	var prefix,result string
	link_paras:=map[string]string{}

	//prefix="echo "+ config.OsPassword +" |${EXEC_NS2}"
	prefix = ""
	link_paras["&"]=""

	//result+= add_in_GTP(prefix,"gtp5g-link","","gtp5gtest","",link_paras)+"sleep 0.1\n"


	//far
	pdr1:=ransc.CPDRs
	pdr2:=upfsc.UPDRs

	far1_paras:= map[string]string{}
	far1_paras["--action"]= strconv.Itoa(int(pdr2.FAR.ApplyAction))


	far2_paras:= map[string]string{}
	far2_paras["--action"]= strconv.Itoa(int(pdr1.FAR.ApplyAction))
	far2_paras["--hdr-creation"]= strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.OuterHeaderCreationDescription))+" "+
			strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.Teid))+" "+"${RAN_IP}"+" "+
			strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.PortNumber))

	s_far:= add_in_GTP(prefix,"gtp5g-tunnel","far","gtp5gtest",strconv.Itoa(int(pdr2.FAR.FARID)),far1_paras)+
			add_in_GTP(prefix,"gtp5g-tunnel","far","gtp5gtest",strconv.Itoa(int(pdr1.FAR.FARID)),far2_paras)
>>>>>>> smf

	/*
		sudo ./gtp5g-tunnel add far gtp5gtest 1 --action 2
		sudo ./gtp5g-tunnel add far gtp5gtest 2 --action 2 --hdr-creation 0 78 ${UPF_IP} 2152
		sudo ./gtp5g-tunnel add pdr gtp5gtest 1 --pcd 1 --hdr-rm 0 --ue-ipv4 ${UE_IP} --f-teid 87 ${RAN_IP} --far-id 1
		sudo ./gtp5g-tunnel add pdr gtp5gtest 2 --pcd 2 --ue-ipv4 ${UE_IP} --far-id 2
	*/

	//pdr
<<<<<<< HEAD
	pdr1_paras := map[string]string{}
	pdr1_paras["--pcd"] = strconv.Itoa(int(pdr1.Precedence))
	pdr1_paras["--ue-ipv4"] = "${UE_IP}"
	pdr1_paras["--far-id"] = strconv.Itoa(int(pdr1.FAR.FARID))

	pdr2_paras := map[string]string{}
	pdr2_paras["--pcd"] = strconv.Itoa(int(pdr2.Precedence))
	pdr2_paras["--hdr-rm"] = strconv.Itoa(int(pdr2.OuterHeaderRemoval.Desc))
	pdr2_paras["--ue-ipv4"] = "${UE_IP}"
	pdr2_paras["--f-teid"] = strconv.Itoa(int(pdr2.PDI.LocalFTeid.Teid)) + " " + "${UPF_IP}"
	pdr2_paras["--far-id"] = strconv.Itoa(int(pdr2.FAR.FARID))

	s_pdr := add_in_GTP(prefix, "gtp5g-tunnel", "pdr", "gtp5gtest", strconv.Itoa(int(pdr1.PDRID)), pdr1_paras) +
		add_in_GTP(prefix, "gtp5g-tunnel", "pdr", "gtp5gtest", strconv.Itoa(int(pdr2.PDRID)), pdr2_paras)
	result += s_far + s_pdr
	return result
}

func ran_context_to_rule(upfsc, ransc *context.PFCPSessionContext) string {
	var prefix, result string
	link_paras := map[string]string{}

	prefix = "echo " + config.OsPassword + " |sudo -S"
	link_paras["--ran"] = "&"

	//result+= add_in_GTP(prefix,"gtp5g-link","","gtp5gtest","",link_paras)+"sleep 0.1\n"

	//far
	pdr1 := upfsc.UPDRs
	pdr2 := ransc.CPDRs

	far1_paras := map[string]string{}
	far1_paras["--action"] = strconv.Itoa(int(pdr2.FAR.ApplyAction))

	far2_paras := map[string]string{}
	far2_paras["--action"] = strconv.Itoa(int(pdr1.FAR.ApplyAction))
	far2_paras["--hdr-creation"] = strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.OuterHeaderCreationDescription)) + " " +
		strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.Teid)) + " " + "${UPF_IP}" + " " +
		strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.PortNumber))

	s_far := add_in_GTP(prefix, "gtp5g-tunnel", "far", "gtp5gtest", strconv.Itoa(int(pdr2.FAR.FARID)), far1_paras) +
		add_in_GTP(prefix, "gtp5g-tunnel", "far", "gtp5gtest", strconv.Itoa(int(pdr1.FAR.FARID)), far2_paras)
=======
	pdr1_paras:= map[string]string{}
	pdr1_paras["--pcd"]= strconv.Itoa(int(pdr1.Precedence))
	pdr1_paras["--ue-ipv4"]= "${UE_IP}"
	pdr1_paras["--far-id"]= strconv.Itoa(int(pdr1.FAR.FARID))

	pdr2_paras:= map[string]string{}
	pdr2_paras["--pcd"]= strconv.Itoa(int(pdr2.Precedence))
	pdr2_paras["--hdr-rm"]=strconv.Itoa(int(pdr2.OuterHeaderRemoval.Desc))
	pdr2_paras["--ue-ipv4"]= "${UE_IP}"
	pdr2_paras["--f-teid"]=strconv.Itoa(int(pdr2.PDI.LocalFTeid.Teid))+" "+"${UPF_IP}"
	pdr2_paras["--far-id"]= strconv.Itoa(int(pdr2.FAR.FARID))

	s_pdr:= add_in_GTP(prefix,"gtp5g-tunnel","pdr","gtp5gtest",strconv.Itoa(int(pdr1.PDRID)),pdr1_paras)+
		add_in_GTP(prefix,"gtp5g-tunnel","pdr","gtp5gtest",strconv.Itoa(int(pdr2.PDRID)),pdr2_paras)
	result+=s_far + s_pdr
	return result
}

func ran_context_to_rule(upfsc,ransc *context.PFCPSessionContext)  string{
	var prefix,result string
	link_paras:=map[string]string{}

	prefix="echo "+ config.OsPassword +" |sudo -S"
	link_paras["--ran"]="&"

	//result+= add_in_GTP(prefix,"gtp5g-link","","gtp5gtest","",link_paras)+"sleep 0.1\n"


	//far
	pdr1:=upfsc.UPDRs
	pdr2:=ransc.CPDRs

	far1_paras:= map[string]string{}
	far1_paras["--action"]= strconv.Itoa(int(pdr2.FAR.ApplyAction))


	far2_paras:= map[string]string{}
	far2_paras["--action"]= strconv.Itoa(int(pdr1.FAR.ApplyAction))
	far2_paras["--hdr-creation"]= strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.OuterHeaderCreationDescription))+" "+
		strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.Teid))+" "+"${UPF_IP}"+" "+
		strconv.Itoa(int(pdr1.FAR.ForwardingParameters.OuterHeaderCreation.PortNumber))

	s_far:= add_in_GTP(prefix,"gtp5g-tunnel","far","gtp5gtest",strconv.Itoa(int(pdr2.FAR.FARID)),far1_paras)+
		add_in_GTP(prefix,"gtp5g-tunnel","far","gtp5gtest",strconv.Itoa(int(pdr1.FAR.FARID)),far2_paras)
>>>>>>> smf

	/*
		sudo ./gtp5g-tunnel add far gtp5gtest 1 --action 2
		sudo ./gtp5g-tunnel add far gtp5gtest 2 --action 2 --hdr-creation 0 78 ${UPF_IP} 2152
		sudo ./gtp5g-tunnel add pdr gtp5gtest 1 --pcd 1 --hdr-rm 0 --ue-ipv4 ${UE_IP} --f-teid 87 ${RAN_IP} --far-id 1
		sudo ./gtp5g-tunnel add pdr gtp5gtest 2 --pcd 2 --ue-ipv4 ${UE_IP} --far-id 2
	*/

	//pdr
<<<<<<< HEAD
	pdr1_paras := map[string]string{}
	pdr1_paras["--pcd"] = strconv.Itoa(int(pdr1.Precedence))
	pdr1_paras["--ue-ipv4"] = "${UE_IP}"
	pdr1_paras["--far-id"] = strconv.Itoa(int(pdr1.FAR.FARID))

	pdr2_paras := map[string]string{}
	pdr2_paras["--pcd"] = strconv.Itoa(int(pdr2.Precedence))
	pdr2_paras["--hdr-rm"] = strconv.Itoa(int(pdr2.OuterHeaderRemoval.Desc))
	pdr2_paras["--ue-ipv4"] = "${UE_IP}"
	pdr2_paras["--f-teid"] = strconv.Itoa(int(pdr2.PDI.LocalFTeid.Teid)) + " " + "${RAN_IP}"
	pdr2_paras["--far-id"] = strconv.Itoa(int(pdr2.FAR.FARID))

	s_pdr := add_in_GTP(prefix, "gtp5g-tunnel", "pdr", "gtp5gtest", strconv.Itoa(int(pdr1.PDRID)), pdr1_paras) +
		add_in_GTP(prefix, "gtp5g-tunnel", "pdr", "gtp5gtest", strconv.Itoa(int(pdr2.PDRID)), pdr2_paras)
	result += s_far + s_pdr
	return result
}

=======
	pdr1_paras:= map[string]string{}
	pdr1_paras["--pcd"]= strconv.Itoa(int(pdr1.Precedence))
	pdr1_paras["--ue-ipv4"]= "${UE_IP}"
	pdr1_paras["--far-id"]= strconv.Itoa(int(pdr1.FAR.FARID))

	pdr2_paras:= map[string]string{}
	pdr2_paras["--pcd"]= strconv.Itoa(int(pdr2.Precedence))
	pdr2_paras["--hdr-rm"]=strconv.Itoa(int(pdr2.OuterHeaderRemoval.Desc))
	pdr2_paras["--ue-ipv4"]= "${UE_IP}"
	pdr2_paras["--f-teid"]=strconv.Itoa(int(pdr2.PDI.LocalFTeid.Teid))+" "+"${RAN_IP}"
	pdr2_paras["--far-id"]= strconv.Itoa(int(pdr2.FAR.FARID))

	s_pdr:= add_in_GTP(prefix,"gtp5g-tunnel","pdr","gtp5gtest",strconv.Itoa(int(pdr1.PDRID)),pdr1_paras)+
		add_in_GTP(prefix,"gtp5g-tunnel","pdr","gtp5gtest",strconv.Itoa(int(pdr2.PDRID)),pdr2_paras)
	result+=s_far + s_pdr
	return result
}


>>>>>>> smf
/*******************************************
*
* Function name	:	Add_GTP_U
* Description	: 	Convert PFCPSessionContext into bash command
* Parameter		:
*        @upf_side	PFCPSessionContext on the upf side
*        @ran_side	PFCPSessionContext on the ran side
* Return		:	no return
 *******************************************/

<<<<<<< HEAD
func Add_GTP_U(ran_side, upf_side *context.PFCPSessionContext) {
=======

func Add_GTP_U(ran_side, upf_side *context.PFCPSessionContext)  {
>>>>>>> smf
	config_path := "/home/aqzyy1998/source/skl6g/utils/pfcp/N4/handler/config.json"

	// open config
	config_file, err := os.Open(config_path)
	if err != nil {
		fmt.Println("Failed to open the config_file ", config_path)
		return
	}
	defer config_file.Close()

	byteValue, _ := ioutil.ReadAll(config_file)

	json.Unmarshal([]byte(byteValue), &config)

	//fmt.Println(config)

	// file path
	bash_path := config.AddBashPath

	// open bash_file
	bash_file, err := os.Create(bash_path)
	if err != nil {
		fmt.Println("Failed to open the output bash_file ", bash_path)
		return
	}
	defer bash_file.Close()

	// write to config

	//todo:
	fmt.Println("************ 0 ************")

<<<<<<< HEAD
	bash_head := "#!/bin/bash\n\n" //+"NS2=\"ns2\"\n\n"
=======
	bash_head:="#!/bin/bash\n\n" //+"NS2=\"ns2\"\n\n"

>>>>>>> smf

	//NF_CIDR:="NF_CIDR=10.200.0.0/16\n"//+upf_side.PDRs[1].PDI.UEIPAddress.String()
	//DN_CIDR:=config.DN_CIDR+"\n"

<<<<<<< HEAD
	UE_CIDR := "UE_CIDR=" + ran_side.CPDRs.PDI.UEIPAddress[:8] + "0/24\n\n" //"UE_CIDR=60.60.0.0/24\n\n"

	RAN_IP := "RAN_IP=" + ran_side.CPDRs.PDI.LocalFTeid.Ipv4Address + "\n"   //"RAN_IP=10.200.200.10\n"
	UPF_IP := "UPF_IP=" + upf_side.UPDRs.PDI.LocalFTeid.Ipv4Address + "\n\n" //"UPF_IP=10.200.200.101\n"

	UE_IP := "UE_IP=" + upf_side.UPDRs.PDI.UEIPAddress + "\n" //60.60.0.10\n\n"
=======
	UE_CIDR:="UE_CIDR="+ran_side.CPDRs.PDI.UEIPAddress[:8]+"0/24\n\n"//"UE_CIDR=60.60.0.0/24\n\n"

	RAN_IP:="RAN_IP="+ran_side.CPDRs.PDI.LocalFTeid.Ipv4Address+"\n"//"RAN_IP=10.200.200.10\n"
	UPF_IP:="UPF_IP="+upf_side.UPDRs.PDI.LocalFTeid.Ipv4Address+"\n\n"//"UPF_IP=10.200.200.101\n"

	UE_IP:="UE_IP="+upf_side.UPDRs.PDI.UEIPAddress+"\n"//60.60.0.10\n\n"
>>>>>>> smf
	//DN_IP:=config.DN_IP+"\n\n"

	//IUPF_IP:="IUPF_IP=10.200.200.51\n"
	//AUPF_IP:="AUPF_IP=${UPF_IP}\n\n"

	netns := "EXEC_NS2=\"sudo -S\"\n\n"

	// RAN
	//RANPart := "echo \"############### RAN Part ###############\"\n"
	//RANPart+= ran_context_to_rule(upf_side,ran_side)
	//RANPart+= "echo "+ config.OsPassword +" |sudo -S ip r add ${DN_CIDR} dev gtp5gtest \n\n"

	// UPF
<<<<<<< HEAD
	UPFPart := "echo \"############### UPF Part (SMF) ###############\"\n"
	UPFPart += upf_context_to_rule(upf_side, ran_side)
	UPFPart += "${EXEC_NS2} ip r add ${UE_CIDR} dev gtp5gtest\n\n"
=======
	UPFPart :="echo \"############### UPF Part (SMF) ###############\"\n"
	UPFPart+= upf_context_to_rule(upf_side,ran_side)
	UPFPart+= "${EXEC_NS2} ip r add ${UE_CIDR} dev gtp5gtest\n\n"
>>>>>>> smf

	//todo: test!!!
	//UPFPart+="ping -c5 -I 60.60.0.10 60.60.1.10\n"

	// write to bash
<<<<<<< HEAD
	_, err = bash_file.WriteString(bash_head + UE_CIDR + RAN_IP + UPF_IP + UE_IP + netns + UPFPart) //IUPF_IP + AUPF_IP
=======
	_, err = bash_file.WriteString(bash_head+UE_CIDR+RAN_IP+UPF_IP+UE_IP+netns+UPFPart)//IUPF_IP + AUPF_IP
>>>>>>> smf
	if err != nil {
		return
	}

	//change permission
	err = bash_file.Chmod(0777)
	if err != nil {
		panic(err)
	}

	// run
	bash_file.Close()
<<<<<<< HEAD
	output, err := exec.Command("/bin/sh", "-c", "/home/aqzyy1998/Desktop/libgtp5gnl/tools/add.sh").CombinedOutput()
=======
	output,err := exec.Command("/bin/sh", "-c", "/home/aqzyy1998/Desktop/libgtp5gnl/tools/add.sh").CombinedOutput()
>>>>>>> smf

	if err != nil {
		fmt.Println("Error when running command.  Output:")
		fmt.Println(string(output))
		fmt.Printf("Got command status: %s\n", err.Error())
	}
	fmt.Println(string(output))
}

<<<<<<< HEAD
func Modify_GTP_U(upf_side, ran_side *context.PFCPSessionContext) {
	//todo:
}

func Del_GTP_U(upf_side, ran_side *context.PFCPSessionContext) {
=======
func Modify_GTP_U(upf_side,ran_side *context.PFCPSessionContext)  {
	//todo:
}

func Del_GTP_U(upf_side,ran_side *context.PFCPSessionContext){
>>>>>>> smf
	// file path
	bash_path := config.DelBashPath
	// open bash_file
	bash_file, err := os.Create(bash_path)
	if err != nil {
		fmt.Println("Failed to open the output bash_file ", bash_path)
		return
	}
	defer bash_file.Close()

<<<<<<< HEAD
	bash_content := "#!/bin/bash\n" + "echo \"############## Stopping ##############\"\n" +
		"sleep 1\necho " + config.OsPassword + " |sudo -S killall -15 gtp5g-link\nsleep 1\n" +
		"echo " + config.OsPassword + " |sudo -S ip link del gtp5gtest\n" +
		//"echo "+ config.OsPassword +" |sudo -S ip link del veth0\n" +
		//"echo "+ config.OsPassword +" |sudo -S ip netns del ns2\n" +
		"echo " + config.OsPassword + " |sudo -S ip addr del " + upf_side.UPDRs.PDI.UEIPAddress + "/32 dev lo\n"
=======
	bash_content:="#!/bin/bash\n"+"echo \"############## Stopping ##############\"\n" +
		"sleep 1\necho "+config.OsPassword+" |sudo -S killall -15 gtp5g-link\nsleep 1\n"+
		"echo "+ config.OsPassword +" |sudo -S ip link del gtp5gtest\n" +
		//"echo "+ config.OsPassword +" |sudo -S ip link del veth0\n" +
		//"echo "+ config.OsPassword +" |sudo -S ip netns del ns2\n" +
		"echo "+ config.OsPassword +" |sudo -S ip addr del "+upf_side.UPDRs.PDI.UEIPAddress+"/32 dev lo\n"
>>>>>>> smf

	// write to bash
	_, err = bash_file.WriteString(bash_content)
	if err != nil {
		return
	}

	//change permission
	err = bash_file.Chmod(0777)
	if err != nil {
		panic(err)
	}

	// run
	bash_file.Close()
<<<<<<< HEAD
	output, err := exec.Command(bash_path).CombinedOutput()
=======
	output,err := exec.Command(bash_path).CombinedOutput()
>>>>>>> smf

	if err != nil {
		fmt.Println("Error when running command.  Output:")
		fmt.Println(string(output))
		fmt.Printf("Got command status: %s\n", err.Error())
	}
	fmt.Println(string(output))
}

/*func main() {


	//测试样例*********************************************************
	var upfsc,ransc PFCPSessionContext
	var upfFar,ranFar FAR
	var upfPdr,ranPdr PDR

	//upfsc part**********
	upfsc.PDRs=&upfPdr
	upfsc.PDRs.FAR= &upfFar

	// far gtp5gtest 1 --action 2 --hdr-creation 0 87 ${RAN_IP} 2152
	upfsc.PDRs.FAR.FARID=1
	upfsc.PDRs.FAR.ApplyAction=2
	//--hdr-creation <description> <o-teid> <peer-ipv4> <peer-port>

	upfsc.PDRs.FAR.ForwardingParameters= &ForwardingParameters{}
	upfsc.PDRs.FAR.ForwardingParameters.OuterHeaderCreation =
		&OuterHeaderCreation{0,78,net.ParseIP("10.200.200.10").To4(),net.ParseIP("0.0.0.0").To4(),2152}

	// pdr gtp5gtest 1 --pcd 1 --hdr-rm 0 --ue-ipv4 ${UE_IP} --f-teid 78 ${UPF_IP} --far-id 1
	upfsc.PDRs.PDRID=1
	upfsc.PDRs.Precedence=1
	upfsc.PDRs.OuterHeaderRemoval=0
	upfsc.PDRs.PDI.UEIPAddress=net.ParseIP("60.60.0.10").To4()
	upfsc.PDRs.PDI.LocalFTeid=&FTEID{true,true,true,true,78,net.ParseIP("10.200.200.101").To4(),net.ParseIP("0.0.0.0").To4(),0}



	//ransc part**********
	ransc.PDRs=&ranPdr
	ransc.PDRs.FAR= &ranFar

	// far gtp5gtest 2 --action 2 --hdr-creation 0 87 ${UPF_IP} 2152
	ransc.PDRs.FAR.FARID=2
	ransc.PDRs.FAR.ApplyAction=2
	//--hdr-creation <description> <o-teid> <peer-ipv4> <peer-port>
	ransc.PDRs.FAR.ForwardingParameters= &ForwardingParameters{}
	ransc.PDRs.FAR.ForwardingParameters.OuterHeaderCreation =
		&OuterHeaderCreation{0,87,net.ParseIP("10.200.200.101").To4(),net.ParseIP("0.0.0.0").To4(),2152}

	// pdr gtp5gtest 2 --pcd 1 --hdr-rm 0 --ue-ipv4 ${UE_IP} --f-teid 87 ${RAN_IP} --far-id 1
	ransc.PDRs.PDRID=2
	ransc.PDRs.Precedence=1
	ransc.PDRs.OuterHeaderRemoval=0
	ransc.PDRs.PDI.UEIPAddress=net.ParseIP("60.60.0.10").To4()
	ransc.PDRs.PDI.LocalFTeid=&FTEID{true,true,true,true,87,net.ParseIP("10.200.200.10").To4(),net.ParseIP("0.0.0.0").To4(),0}


	Add_GTP_U(upfsc, ransc)
	//Del_GTP_U(upfsc, ransc)
	//Modify_GTP_U(upfsc,upfsc)


}*/
<<<<<<< HEAD
=======

>>>>>>> smf
