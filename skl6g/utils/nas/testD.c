//#include"nasDecode.h"
//#include "nasEncode.h"
//#include<stdio.h>
//#include<stdlib.h>
//#include<unistd.h>
//
//
//
//int main(){
//   struct EncodeBuffer *encodeBuffer;
//   encodeBuffer = calloc(1, sizeof(struct EncodeBuffer));
//   struct EncodeBuffer encodebuffer;
//   encodebuffer.loc = &encodebuffer;
//   char *head = &encodebuffer;
//    *(encodebuffer.loc) = 0x7e;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x41;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x79;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x0d;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x01;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x02;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf8;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x39;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x50;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x10;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x01;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x2e;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x04;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf0;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf0;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf0;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0xf0;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x2f;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x05;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x04;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x01;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x01;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x02;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x03;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x53;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x01;
//    (encodebuffer.loc)++;
//    *(encodebuffer.loc) = 0x00;
//    (encodebuffer.loc)++;
//    encodebuffer.len = 38;
//   encodebuffer.loc = head;
//   struct DecodeStruct decodeResult;
//   // int i = 0;
//   // for( i = 0; i < encodebuffer.len; i ++)
//   //     printf("%.2lx", (uint8_t)encodebuffer.buffer[i]);
//   nasMessageDecode(&encodebuffer,&decodeResult);
//   return 0;
//}