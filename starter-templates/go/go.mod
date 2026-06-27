module krato

go 1.25

// Stage B1 needs only the standard library, so this module starts dependency-free and compiles
// out of the box. Add dependencies as the stages call for them:
//   B3  go get go.etcd.io/bbolt
//   B6  go get github.com/spf13/viper github.com/spf13/pflag github.com/spf13/cobra
//   R1  go get github.com/cespare/xxhash/v2
//   G1  go get google.golang.org/grpc google.golang.org/protobuf
//   O2  go get github.com/prometheus/client_golang
//   O4  go get github.com/gorilla/websocket
//   D2  go get github.com/google/generative-ai-go
// Run `go mod tidy` after adding the import.
