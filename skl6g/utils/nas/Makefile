testD.out : nasDecode.o testD.o
	gcc -o testD.out testD.o nasDecode.o
testD.o: testD.c
	gcc -c testD.c
nasDecode.o: nasDecode.c
	gcc -c nasDecode.c
clean:
	rm -f *.o 
