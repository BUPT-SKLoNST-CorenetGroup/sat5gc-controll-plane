test : nasDecode.o test.o
	gcc -o test test.o nasDecode.o
test.o: test.c
	gcc -c test.c
nasDecode.o: nasDecode.c
	gcc -c nasDecode.c
clean:
	rm -f *.o 
