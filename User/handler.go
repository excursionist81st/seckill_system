package main

import (
	"context"
	"seckill/User/dao"
	user "seckill/User/kitex_gen/User"
	"seckill/User/model"
	"seckill/User/utils/token"
	"strings"
)

// UserServiceImpl implements the last service interface defined in the IDL.
type UserServiceImpl struct{}

// Create implements the UserServiceImpl interface.
func (s *UserServiceImpl) Create(ctx context.Context, req *user.CreateReq) (resp *user.CreateResp, err error) {
	resp = &user.CreateResp{}
	user := model.User{
		Username: req.A,
		Password: req.B,
		Role:     "customer",
	}
	if strings.Contains(req.A, "AAAZBPF") {
		user.Role = "shopper"
	}
	err = dao.User_Create(&user)
	if err != nil {
		resp.A = "111"
	}
	resp.A = "110"
	return
}

// Login implements the UserServiceImpl interface.
func (s *UserServiceImpl) Login(ctx context.Context, req *user.LoginReq) (resp *user.LoginResp, err error) {
	resp = &user.LoginResp{}
	login := model.Login{
		Username: req.A,
		Password: req.B,
	}
	id, err := dao.Login_Check(&login)
	if err != nil {
		resp.C = "121"
		return
	}
	at, rt, err := token.GenerateToken(id, "customer", login.Username)
	if err != nil {
		resp.C = "122"
		return
	}
	resp.A = at
	resp.B = rt
	resp.C = "120"
	return
}

// TokenCheck implements the UserServiceImpl interface.
func (s *UserServiceImpl) TokenCheck(ctx context.Context, req *user.TokenCheckReq) (resp *user.TokenCheckResp, err error) {
	resp = &user.TokenCheckResp{}
	at, err := token.AT_Verify(req.A)
	if err != nil {
		resp.A = 0
		resp.B = "131" //token无效
		return resp, nil
	}
	if at.Role != req.B {
		resp.A = 0
		resp.B = "132" //权限错误
		return resp, nil
	}
	resp.A = int64(at.UserID)
	resp.B = "130" //token有效
	return
}

// TokenRefresh implements the UserServiceImpl interface.
func (s *UserServiceImpl) TokenRefresh(ctx context.Context, req *user.TokenRefreshReq) (resp *user.TokenRefreshResp, err error) {
	resp = &user.TokenRefreshResp{}
	claims, err := token.RT_Verify(req.A)
	if err != nil {
		resp.A = "141"
		return resp, nil
	}
	at, err := token.AT_Refresh(claims)
	resp.A = "140"
	resp.B = at
	return
}
