module tests

go 1.27.0

toolchain go1.27.5

require (
	github.com/roadrunner-server/config/v6 v6.0.2
	github.com/roadrunner-server/endure/v2 v2.7.2
	github.com/roadrunner-server/goridge/v4 v4.0.2
	github.com/roadrunner-server/logger/v6 v6.0.1
	github.com/roadrunner-server/rpc/v6 v6.1.0
	github.com/stretchr/testify v1.12.1
)

replace github.com/roadrunner-server/rpc/v6 => ../

require (
	github.com/fatih/color v1.19.0 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/go-viper/mapstructure/v2 v2.6.0 // indirect
	github.com/joho/godotenv v1.5.1 // indirect
	github.com/mattn/go-colorable v0.1.16 // indirect
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/pelletier/go-toml/v2 v2.4.3 // indirect
	github.com/roadrunner-server/errors v1.6.0 // indirect
	github.com/roadrunner-server/tcplisten v1.7.0 // indirect
	github.com/sagikazarmark/locafero v0.12.0 // indirect
	github.com/spf13/afero v1.16.1 // indirect
	github.com/spf13/cast v1.11.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	github.com/spf13/viper v1.21.0 // indirect
	github.com/subosito/gotenv v1.6.0 // indirect
	go.uber.org/multierr v1.11.0 // indirect
	go.uber.org/zap v1.28.0 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)
