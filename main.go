package main

import (
	commonetcd "ecommerce/etcd"

	"card-service/config"
	"card-service/router"
)

func main() {
	cfg := config.InitConfig()

	if err := commonetcd.InitEtcd(config.Cfg.Etcd.Host); err != nil {
		panic(err)
	}
	defer commonetcd.CloseEtcd()

	if err := commonetcd.RegisterService(
		config.Cfg.Etcd.ServerName,
		config.Cfg.Etcd.ServeAddress,
	); err != nil {
		panic(err)
	}

	r := router.Router()

	r.Run(cfg.Server.Port)
}
