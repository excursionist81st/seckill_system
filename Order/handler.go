package main

import (
	"context"
	"log"

	order "seckill/Order/kitex_gen/Order"
	user "seckill/User/kitex_gen/User"
	userService "seckill/User/kitex_gen/User/userservice"

	"github.com/cloudwego/kitex/client"
	etcdresolver "github.com/kitex-contrib/registry-etcd"
)

// OrderServiceImpl implements the last service interface defined in the IDL.
type OrderServiceImpl struct {
	userClient userService.Client
}

func NewOrderServiceImpl() *OrderServiceImpl {
	// 使用Kitex etcd服务发现
	r, err := etcdresolver.NewEtcdResolver([]string{"127.0.0.1:2379"})
	if err != nil {
		log.Fatal("etcd解析器创建失败:", err)
	}

	// 创建User服务客户端
	userClient, err := userService.NewClient(
		"user",
		client.WithResolver(r),
	)
	if err != nil {
		log.Fatal("User客户端创建失败:", err)
	}

	return &OrderServiceImpl{
		userClient: userClient,
	}
}

// OrderGet implements the OrderServiceImpl interface.
func (s *OrderServiceImpl) OrderGet(ctx context.Context, req *order.OrderGetReq) (resp *order.OrderGetResp, err error) {
	resp = &order.OrderGetResp{}

	tokenResp, err := s.userClient.TokenCheck(ctx, &user.TokenCheckReq{
		A: req.A,
		B: "customer",
	})
	if err != nil {
		resp.A = &order.Order{}
		resp.B = "311"
		return resp, nil
	}
	if tokenResp.B != "130" {
		resp.A = &order.Order{}
		resp.B = "311" + tokenResp.B
		return resp, nil
	}

	// TODO: 查询订单逻辑
	resp.A = &order.Order{}
	resp.B = "310"
	return resp, nil
}
