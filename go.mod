module github.com/visakm/aaa

go 1.24.5

replace github.com/visakm/mongodb => ../mongodb

replace github.com/visakm/minio => ../minio

replace github.com/visakm/grpc => ../grpc

replace github.com/visakm/rabbitmq => ../rabbitmq

replace github.com/visakm/redis => ../redis

require (
	github.com/golang-jwt/jwt/v5 v5.2.3
	github.com/joho/godotenv v1.5.1
	github.com/kelseyhightower/envconfig v1.4.0
	github.com/rabbitmq/amqp091-go v1.10.0
	github.com/redis/go-redis/v9 v9.12.0
	github.com/visakm/grpc v0.0.0-00010101000000-000000000000
	github.com/visakm/minio v0.0.0-00010101000000-000000000000
	github.com/visakm/mongodb v0.0.0-00010101000000-000000000000
	github.com/visakm/rabbitmq v0.0.0-00010101000000-000000000000
	github.com/visakm/redis v0.0.0-00010101000000-000000000000
	go.mongodb.org/mongo-driver v1.17.4
	golang.org/x/crypto v0.40.0
	golang.org/x/oauth2 v0.28.0
	google.golang.org/grpc v1.73.0
)

require (
	cloud.google.com/go/compute/metadata v0.6.0 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/go-ini/ini v1.67.0 // indirect
	github.com/goccy/go-json v0.10.5 // indirect
	github.com/golang/snappy v1.0.0 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/klauspost/compress v1.18.0 // indirect
	github.com/klauspost/cpuid/v2 v2.2.10 // indirect
	github.com/minio/crc64nvme v1.0.1 // indirect
	github.com/minio/md5-simd v1.1.2 // indirect
	github.com/minio/minio-go/v7 v7.0.91 // indirect
	github.com/montanaflynn/stats v0.7.1 // indirect
	github.com/rs/xid v1.6.0 // indirect
	github.com/xdg-go/pbkdf2 v1.0.0 // indirect
	github.com/xdg-go/scram v1.1.2 // indirect
	github.com/xdg-go/stringprep v1.0.4 // indirect
	github.com/youmark/pkcs8 v0.0.0-20240726163527-a2c0da244d78 // indirect
	golang.org/x/net v0.41.0 // indirect
	golang.org/x/sync v0.16.0 // indirect
	golang.org/x/sys v0.34.0 // indirect
	golang.org/x/text v0.27.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20250603155806-513f23925822 // indirect
	google.golang.org/protobuf v1.36.6 // indirect
)
