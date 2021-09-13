//#include <stdio.h>
//#include <stdlib.h>
//#include <unistd.h>
//#include <string.h>
//
//
//int main(){
//     char str[] = "7e02bf790734027e00670100152e0101c1ffff91a12801007b000780000a00000d00120181220401010203250908696e7465726e6574";
//     int len;
//     len = strlen(str);
//     for(int i = 0; i < len ; ){
//           printf("     *(encodebuffer.loc) = 0x%c%c;\n",str[i],str[i+1]);
//           printf("     (encodebuffer.loc)++;\n");
//           i += 2;
//     }
//     printf("encodebuffer.len = %d;\n",len/2);
//     /**
//    *
//    *
//    * securitymode complete Registration Request
//    * 7e04a6f685ef007e005e7700094573806121856151f17100267e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100
//    *
//    *Authentication response
//           7e00572d1024d63ca4b368300f8f731601042cb439
//
//     *(plainNasMsg.loc) = 0x7e;
//     (plainNasMsg.loc)++;
//    */
//   //nasMessageDecode(&plainNasMsg, &decodeResult);
//     return 0;
//}