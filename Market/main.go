package main

import (
	"log"
	"net"
	"seckill/Market/dao"
	market "seckill/Market/kitex_gen/Market/marketservice"
	"seckill/Market/mq"
	"seckill/Market/redis"

	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
	etcdregistry "github.com/kitex-contrib/registry-etcd"
)

func main() {
	// 初始化数据库
	err := dao.Init_GoodsDB()
	if err != nil {
		log.Fatal("数据库初始化失败:", err)
	}
	defer dao.Close_GoodsDB()
	err = redis.InitRedis()
	if err != nil {
		log.Fatal("Redis初始化失败:", err)
	}
	defer redis.CloseRedis()
	// 初始化MQ连接
	mq.InitMQ()
	defer mq.CloseMQ()

	// 启动MQ消费者（异步）
	go dao.StartConsumer()

	// 使用Kitex etcd服务注册
	r, err := etcdregistry.NewEtcdRegistry([]string{"127.0.0.1:2379"})
	if err != nil {
		log.Fatal("etcd注册中心连接失败:", err)
	}

	// 解析服务地址
	addr, err := net.ResolveTCPAddr("tcp", "127.0.0.1:8889")
	if err != nil {
		log.Fatal("地址解析失败:", err)
	}

	svr := market.NewServer(
		NewMarketServiceImpl(),
		server.WithRegistry(r),
		server.WithServiceAddr(addr),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{ServiceName: "market"}),
	)

	err = svr.Run()

	if err != nil {
		log.Println(err.Error())
	}
}
