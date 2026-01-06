package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/config"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/grpc"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/http"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/repo/postgres"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/internal/shipment/service"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/httpserver"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl"
	psPool "github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/postgres"
	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/router"
)

func main() {
	c, err := config.New()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()

	err = optl.Init(ctx, c.AppShipment.Name, "otel-collector:4317")
	if err != nil {
		fmt.Printf("optl.Init: %v\n", err)
		panic(err)
	}

	pool, err := psPool.New(ctx, c.Postgres)
	if err != nil {
		panic(err)
	}

	grpcClient, err := grpc.New(c.GrpcClient)
	if err != nil {
		panic(err)
	}

	Repo := postgres.New(pool)
	Service := service.New(Repo, grpcClient)

	r := router.New()
	http.ShipmentRouter(r, Service)
	httpServer := httpserver.New(r, c.AppShipment.HttpServer)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	<-sig

	fmt.Println("app: got signal to stop")

	httpServer.Close()
	grpcClient.Close()
	pool.Close()

	fmt.Println("app: stopped")
}
