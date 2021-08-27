#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <string.h>


int main(){
      char str[] = "7e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100";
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
     * 0000   7e 00 41 79 00 0d 01 02 f8 39 00 00 00 00 00 00   ~.Ay.....9......
       0010   00 00 50 10 01 00 2e 04 f0 f0 f0 f0 2f 05 04 01   ..P........./...
       0020   01 02 03 53 01 00                                 ...S..
      *(plainNasMsg.loc) = 0x7e;
      (plainNasMsg.loc)++;
     */
    //nasMessageDecode(&plainNasMsg, &decodeResult);

}