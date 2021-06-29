module github.com/skl6g/amf/namf_communication

go 1.15

require (
	github.com/labstack/echo v3.3.10+incompatible
	github.com/labstack/gommon v0.3.0 // indirect
	github.com/skl6g/amf/models v0.0.0-incompatible
	github.com/skl6g/amf/namf_communication/handler v0.0.0-incompatible
	golang.org/x/crypto v0.0.0-20210513164829-c07d793c2f9a // indirect
)

replace github.com/skl6g/amf/models => ../models

replace github.com/skl6g/amf/namf_communication/handler => ./handler
