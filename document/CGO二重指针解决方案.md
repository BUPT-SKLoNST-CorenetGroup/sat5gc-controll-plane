# 当CGO遇见C的函数里面有二重指针

此时会出现

panic: runtime error: cgo argument has Go pointer to Go pointer 错误

解决方案如下：

https://stackoverflow.com/questions/35924545/golang-cgo-panic-runtime-error-cgo-argument-has-go-pointer-to-go-pointer

