namespace go User
struct CreateReq{
    1:required string A//名字
    2:required string B//密码
}
struct CreateResp{
    1:required string A//状态码
}
struct LoginReq{
    1:required string A//名字
    2:required string B//密码
}
struct LoginResp{
    1:required string A//at
    2:required string B//rt
    3:required string C//状态码
}
struct TokenCheckReq{
    1:required string A//token
    2:required string B//需求权限
}
struct TokenCheckResp{
    1:required i64 A//id
    2:required string B//状态码
}
struct TokenRefreshReq{
    1:required string A//rt
}
struct TokenRefreshResp{
    1:required string A//at
    2:required string B//状态码
}
service UserService{
    CreateResp Create(1:CreateReq req)//注册
    LoginResp Login(1:LoginReq req)//登录
    TokenCheckResp TokenCheck(1:TokenCheckReq req)//token校验
    TokenRefreshResp TokenRefresh(1:TokenRefreshReq req)//token刷新
}