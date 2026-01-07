package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/config"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/grpc"
	postgres2 "github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/repo/postgres"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/customer/service"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/postgres"
)

func main() {
	c, err := config.New()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	err = optl.Init(ctx, c.AppCustomer.Name, "otel-collector:4317")
	if err != nil {
		fmt.Printf("optl.Init: %v\n", err)
		panic(err)
	}

	pool, err := postgres.New(ctx, c.Postgres)
	if err != nil {
		panic(err)
	}

	Repo := postgres2.New(pool)
	Service := service.New(Repo)

	grpcServer, err := grpc.New(c.GrpcServer, Service)
	if err != nil {
		panic(err)
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	<-sig

	fmt.Println("app: got signal to stop")

	grpcServer.Close()
	pool.Close()

	fmt.Println("app: stopped")
}
