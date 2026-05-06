namespace go Market
struct Goods{
    1:required string A//商品名称
    2:required double B//商品价格
    3:required i64 C//商品库存
    4:required i64 D//商品id
}
struct GoodsGetReq{
    1:required string A//token
}
struct GoodsGetResp{
    1:required list<Goods> A//商品列表
    2:required string B//状态码
}
struct BuyReq{
    1:required string A//token
    2:required i64 B//商品id
    3:required string C//购买时间,格式：2024-06-01 12:00:00
}
struct BuyResp{
    1:required string A//订单号
    2:required string B//状态码
}
struct StockReq{
    1:required string A//token
    2:required string B//商品名称
    3:required i64 C//商品数量
    4:required double D//商品价格
    5:required string E//起售时间,格式：2024-06-01 12:00:00
    6:required string F//止售时间,格式：2024-06-01 12:00:00
}
struct StockResp{
    1:required i64 A//商品id
    2:required string B//状态码
}
service MarketService{
    GoodsGetResp GoodsGet(1:GoodsGetReq req)//获取商品列表
    BuyResp Buy(1:BuyReq req)//购买
    StockResp Stock(1:StockReq req)//上货
}
