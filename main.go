package main

import (
	"net"

	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/config"
	"gitlab.testiny.ir/mirror-map/backend/aaa_ms/grpc/rpc"
	"gitlab.testiny.ir/mirror-map/backend/grpc/protobuf/aaa_pb"
	grpcServer "gitlab.testiny.ir/mirror-map/backend/grpc/server"
	mongoClient "gitlab.testiny.ir/mirror-map/backend/mongodb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func init() {
	config.InitializeEnviroment()
}

func main() {

	client := mongoClient.Connect()

	lisCh := make(chan net.Listener)
	srvCh := make(chan *grpc.Server)

	serverAddr := config.APP_CONFIG.GRPC_AAA_SERVER_ADDR

	go grpcServer.Serve(serverAddr, lisCh, srvCh)

	lis := <-lisCh
	srv := <-srvCh

	aaa_pb.RegisterAAAMicroServer(srv, rpc.NewAAMicroServer(client))

	reflection.Register(srv)

	// Start gRPC server with Fiber app listener
	srv.Serve(lis)
}
