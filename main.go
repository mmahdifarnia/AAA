package main

import (
	"net"

	"github.com/visakm/aaa/config"
	"github.com/visakm/aaa/grpc/rpc"
	"github.com/visakm/grpc/protobuf/aaa_pb"
	grpcServer "github.com/visakm/grpc/server"
	mongoClient "github.com/visakm/mongodb"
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
