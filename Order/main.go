package main

import (
	"log"
	"net"
	"seckill/Order/dao"
	order "seckill/Order/kitex_gen/Order/orderservice"
	"seckill/Order/mq"

	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
	etcdregistry "github.com/kitex-contrib/registry-etcd"
)

func main() {
	// 初始化数据库
	err := dao.InitOrdersDB()
	if err != nil {
		log.Fatal("数据库初始化失败:", err)
	}
	defer dao.CloseOrdersDB()
	mq.InitMQ()
	defer mq.CloseMQ()
	go dao.StartOrderConsumer()

	r, err := etcdregistry.NewEtcdRegistry([]string{"127.0.0.1:2379"})
	if err != nil {
		log.Fatal("etcd注册中心连接失败:", err)
	}

	addr, err := net.ResolveTCPAddr("tcp", "127.0.0.1:8890")
	if err != nil {
		log.Fatal("地址解析失败:", err)
	}

	svr := order.NewServer(
		NewOrderServiceImpl(),
		server.WithRegistry(r),
		server.WithServiceAddr(addr),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{ServiceName: "order"}),
	)

	err = svr.Run()

	if err != nil {
		log.Println(err.Error())
	}
}
