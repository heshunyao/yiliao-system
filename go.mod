module yiliao_system

go 1.25.7

require (
	github.com/go-sql-driver/mysql v1.9.3
	google.golang.org/grpc v1.64.0
	yiliao_system/proto/go/proto v0.0.0-00010101000000-000000000000
)

require (
	filippo.io/edwards25519 v1.1.0 // indirect
	golang.org/x/net v0.22.0 // indirect
	golang.org/x/sys v0.18.0 // indirect
	golang.org/x/text v0.14.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20240318140521-94a12d6c2237 // indirect
	google.golang.org/protobuf v1.33.0 // indirect
)

replace yiliao_system/proto/go/proto => ./proto/go/proto
