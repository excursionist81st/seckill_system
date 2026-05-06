package main

import (
	"context"
	"encoding/json"
	"log"
	"seckill/Market/dao"
	market "seckill/Market/kitex_gen/Market"
	"seckill/Market/model"
	"seckill/Market/mq"
	"seckill/Market/redis"
	"seckill/Market/utils"
	user "seckill/User/kitex_gen/User"
	userService "seckill/User/kitex_gen/User/userservice"
	"strconv"
	"time"

	"github.com/cloudwego/kitex/client"
	etcdresolver "github.com/kitex-contrib/registry-etcd"
)

type MarketServiceImpl struct {
	userClient userService.Client
}

func NewMarketServiceImpl() *MarketServiceImpl {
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

	return &MarketServiceImpl{
		userClient: userClient,
	}
}

// GoodsGet implements the MarketServiceImpl interface.
func (s *MarketServiceImpl) GoodsGet(ctx context.Context, req *market.GoodsGetReq) (resp *market.GoodsGetResp, err error) {
	resp = &market.GoodsGetResp{}
	tokenResp, err := s.userClient.TokenCheck(ctx, &user.TokenCheckReq{
		A: req.A,
		B: "customer",
	})
	// 根据token验证结果返回
	if tokenResp.B != "130" {
		resp.A = nil
		resp.B = "211" + tokenResp.B
		return resp, err
	}
	goods, err := dao.GoodsGet()
	if err != nil {
		resp.A = nil
		resp.B = "211"
		return resp, err
	}
	resp.A = make([]*market.Goods, len(goods))
	for i, g := range goods {
		resp.A[i] = &market.Goods{
			A: g.Name,
			B: g.Price,
			C: g.Stock,
			D: int64(g.ID),
		}
	}
	resp.B = "210"
	return
}

// Buy implements the MarketServiceImpl interface.
func (s *MarketServiceImpl) Buy(ctx context.Context, req *market.BuyReq) (resp *market.BuyResp, err error) {
	resp = &market.BuyResp{}

	tokenResp, err := s.userClient.TokenCheck(ctx, &user.TokenCheckReq{
		A: req.A,
		B: "customer",
	})
	if tokenResp.B != "130" {
		resp.A = ""
		resp.B = "221" + tokenResp.B
		return resp, err
	}

	goodsID := uint64(req.B)
	err = redis.Buy(goodsID, req.C)
	if err != nil {
		resp.A = ""
		resp.B = "221"
		return resp, err
	}
	orderID := utils.GenID()
	order := &model.Order{
		ID:         orderID,
		GoodsID:    uint64(req.B),
		CustomerID: uint64(tokenResp.A),
	}
	orderMarshal, err := json.Marshal(order)
	if err != nil {
		resp.A = ""
		resp.B = "221"
		return resp, err
	}

	err = mq.Publish(orderMarshal)
	if err != nil {
		resp.A = ""
		resp.B = "222"
		return resp, err
	}
	resp.A = strconv.FormatUint(orderID, 10)
	resp.B = "220"
	return
}

// Stock implements the MarketServiceImpl interface.
func (s *MarketServiceImpl) Stock(ctx context.Context, req *market.StockReq) (resp *market.StockResp, err error) {
	resp = &market.StockResp{}
	tokenResp, err := s.userClient.TokenCheck(ctx, &user.TokenCheckReq{
		A: req.A,
		B: "shopper",
	})

	if tokenResp.B != "130" {
		resp.A = 0
		resp.B = "231" + tokenResp.B
		return resp, err
	}
	time1, _ := time.ParseInLocation("2006-01-02 15:04:05", req.E, time.Local)
	time2, _ := time.ParseInLocation("2006-01-02 15:04:05", req.F, time.Local)
	goods := &model.Goods{
		ID:        utils.GenID(),
		Name:      req.B,
		Price:     req.D,
		Stock:     req.C,
		StartTime: time1,
		EndTime:   time2,
	}
	goods_marshal, err := json.Marshal(goods)
	if err != nil {
		resp.A = 0
		resp.B = "231"
		return resp, err
	}

	err = mq.Publish(goods_marshal)
	if err != nil {
		resp.A = 0
		resp.B = "231"
		return resp, err
	}

	resp.A = int64(goods.ID)
	resp.B = "230"
	return
}
