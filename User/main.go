package main

import (
	"log"
	"net"

	"seckill/User/dao"
	user "seckill/User/kitex_gen/User/userservice"

	"github.com/cloudwego/kitex/pkg/rpcinfo"
	"github.com/cloudwego/kitex/server"
	etcdregistry "github.com/kitex-contrib/registry-etcd"
)

func main() {
	err := dao.Init_userDB()
	defer dao.Close_UserDB()
	if err != nil {
		log.Fatal(err)
	}
	err = dao.Init_RefreshTokenDB()
	defer dao.Close_RefreshTokenDB()
	if err != nil {
		log.Fatal(err)
	}
	r, err := etcdregistry.NewEtcdRegistry([]string{"127.0.0.1:2379"})
	if err != nil {
		log.Fatal("etcd注册中心连接失败:", err)
	}
	addr, err := net.ResolveTCPAddr("tcp", "127.0.0.1:8888")
	if err != nil {
		log.Fatal("地址解析失败:", err)
	}
	svr := user.NewServer(
		new(UserServiceImpl),
		server.WithRegistry(r),
		server.WithServiceAddr(addr),
		server.WithServerBasicInfo(&rpcinfo.EndpointBasicInfo{ServiceName: "user"}),
	)
	err = svr.Run()
	if err != nil {
		log.Println(err.Error())
	}
}
