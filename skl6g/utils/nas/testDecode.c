#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <string.h>


int main(){
      char str[] = "7e00572d1024d63ca4b368300f8f731601042cb439";
      int len;
      len = strlen(str);
      for(int i = 0; i < len ; ){
            printf("*(plainNasMsg.loc) = 0x%c%c;\n",str[i],str[i+1]);
            printf("(plainNasMsg.loc)++;\n");
            i += 2;
      }
      printf("plainNasMsg.len = %d;\n",len/2);
      /**
     * 
     * 
     * Registration Request
     * 7e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100
     * 
     *Authentication response
            7e00572d1024d63ca4b368300f8f731601042cb439

      *(plainNasMsg.loc) = 0x7e;
      (plainNasMsg.loc)++;
     */
    //nasMessageDecode(&plainNasMsg, &decodeResult);
      return 0;
}