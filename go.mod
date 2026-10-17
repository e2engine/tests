module github.com/e2engine/tests

go 1.27

require (
	github.com/e2engine/core v0.2.1
	github.com/e2engine/instrumentation-go/grpc v0.1.1
	github.com/e2engine/instrumentation-go/http v0.1.1
	google.golang.org/grpc v1.84.0
	google.golang.org/protobuf v1.36.12
	gopkg.in/yaml.v3 v3.0.1
)

require (
	github.com/e2engine/instrumentation-go v0.1.1 // indirect
	github.com/ygrebnov/errorc v0.6.1 // indirect
	github.com/ygrebnov/keys v0.2.0 // indirect
	github.com/ygrebnov/model v0.7.5 // indirect
	golang.org/x/net v0.61.0 // indirect
	golang.org/x/sys v0.49.0 // indirect
	golang.org/x/text v0.43.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261012220534-4341edf3f941 // indirect
)

replace github.com/e2engine/core => ../core
