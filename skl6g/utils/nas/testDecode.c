#include"nasDecode.h"
#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <string.h>

int main(){
      struct EncodeBuffer plainNasMsg;

      plainNasMsg.loc = &plainNasMsg;
      *(plainNasMsg.loc) = 0x7e;
      plainNasMsg.len = 0;
      struct DecodeStruct decodeResult;
      int i = 0;
      for( i = 0; i < 1; i ++)
            printf("%lx", (uint8_t)plainNasMsg.buffer[i]);
      /**
     * Registration Accept
     * 7e0243b81cd7017e0042010177000b0202f839cafe000000000154070002f839000001150504010102035e010616012c
     * 
     * 
     * Registration Request
     * 7e004179000d0102f8390000000000000000501001002e04f0f0f0f02f050401010203530100
     * 0000   7e 00 41 79 00 0d 01 02 f8 39 00 00 00 00 00 00   ~.Ay.....9......
       0010   00 00 50 10 01 00 2e 04 f0 f0 f0 f0 2f 05 04 01   ..P........./...
       0020   01 02 03 53 01 00                                 ...S..

     */
    //nasMessageDecode(&plainNasMsg, &decodeResult);

}