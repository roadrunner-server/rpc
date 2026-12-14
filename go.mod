module github.com/roadrunner-server/rpc/v6

go 1.27.0

toolchain go1.27.5

require (
	github.com/roadrunner-server/endure/v2 v2.7.2
	github.com/roadrunner-server/errors v1.6.0
	github.com/roadrunner-server/goridge/v4 v4.0.2
	github.com/roadrunner-server/tcplisten v1.7.0
	github.com/stretchr/testify v1.12.1
)

exclude (
	github.com/spf13/viper v1.18.0
	github.com/spf13/viper v1.18.1
)

require (
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)
