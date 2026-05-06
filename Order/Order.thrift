namespace go Order
struct Order{
    1:required string A//订单号
    2:required i64 B//商品id
    3:required i64 C//购买者id
}
struct OrderGetReq{
    1:required string A//token
    2:required string B//订单号
}
struct OrderGetResp{
    1:required Order A//订单信息
    2:required string B//状态码
}
service OrderService{
    OrderGetResp OrderGet(1:OrderGetReq req)//获取订单
}