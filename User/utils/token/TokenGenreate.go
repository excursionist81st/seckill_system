package token

import (
	"errors"
	"fmt"
	"seckill/User/dao"
	"seckill/User/model"
	"seckill/User/utils"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var (
	accessSecret  = []byte("yuancixing")
	refreshSecret = []byte("zhongdiqunxing")
	issuer        = "demo.jwt.singlefile"
	accessTTL     = 1000 * time.Minute
	refreshTTL    = 7 * 24 * time.Hour
)

func GenerateToken(userID uint64, role string, username string) (accessToken string, refreshToken string, err error) {
	now := time.Now()
	accessClaims := model.CustomClaims{
		UserID:   userID,
		Role:     role,
		Username: username,
		Type:     "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   fmt.Sprintf("%d", userID),
			Audience:  []string{"user"},
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTTL)),
			NotBefore: jwt.NewNumericDate(now.Add(-5 * time.Second)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	accessTok := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	accessToken, err = accessTok.SignedString(accessSecret)
	if err != nil {
		return "", "", fmt.Errorf("sign access token: %w", err)
	}
	refreshClaims := model.CustomClaims{
		Username: username,
		UserID:   userID,
		Role:     role,
		Type:     "refresh",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   fmt.Sprintf("%d", userID),
			Audience:  []string{"user"},
			ExpiresAt: jwt.NewNumericDate(now.Add(refreshTTL)),
			NotBefore: jwt.NewNumericDate(now.Add(-5 * time.Second)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	refreshTok := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims)
	refreshToken, err = refreshTok.SignedString(refreshSecret)
	if err != nil {
		return "", "", fmt.Errorf("sign refresh token: %w", err)
	}
	refreshTokenRecord := &model.RefreshToken{
		UserID:    userID,
		Token:     utils.StripBearer(refreshToken),
		ExpiresAt: refreshClaims.ExpiresAt.Time,
		NotBefore: refreshClaims.NotBefore.Time,
		IssuedAt:  refreshClaims.IssuedAt.Time,
	}
	err = dao.RefreshToken_Create(refreshTokenRecord)
	if err != nil {
		return "", "", fmt.Errorf("store refresh token: %w", err)
	}
	return accessToken, refreshToken, nil
}

// 刷新访问令牌
func AT_Refresh(RT *model.CustomClaims) (AT string, err error) {
	now := time.Now()
	accessClaims := model.CustomClaims{
		Username: RT.Username,
		UserID:   RT.UserID,
		Role:     RT.Role,
		Type:     "access",
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    issuer,
			Subject:   fmt.Sprintf("%d", RT.UserID),
			Audience:  []string{"user"},
			ExpiresAt: jwt.NewNumericDate(now.Add(accessTTL)),
			NotBefore: jwt.NewNumericDate(now.Add(-5 * time.Second)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	accessTok := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims)
	AT, err = accessTok.SignedString(accessSecret)
	if err != nil {
		return "", fmt.Errorf("sign access token: %w", err)
	}
	return AT, nil
}

// 检验访问令牌
func AT_Verify(AT string) (*model.CustomClaims, error) {
	raw := utils.StripBearer(AT)

	token, err := jwt.ParseWithClaims(raw, &model.CustomClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok || t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method:%v", t.Header["alg"])
		}
		return accessSecret, nil
	}, jwt.WithLeeway(5*time.Second))

	if err != nil {
		fmt.Printf("[AT_VERIFY] Token解析失败: %v\n", err)
		return nil, err
	}

	claims, ok := token.Claims.(*model.CustomClaims)
	if !ok || !token.Valid {
		fmt.Printf("[AT_VERIFY] Token无效或类型转换失败\n")
		return nil, errors.New("wrong access token")
	}

	// 调试:打印解析后的claims
	fmt.Printf("[AT_VERIFY] Token解析成功 - UserID: %d, Username: %s, Role: %s, Type: %s\n",
		claims.UserID, claims.Username, claims.Role, claims.Type)

	if claims.Type != "access" {
		fmt.Printf("[AT_VERIFY] Token类型错误: %s\n", claims.Type)
		return nil, errors.New("wrong access token")
	}

	if claims.ExpiresAt.Time.Before(time.Now()) {
		fmt.Printf("[AT_VERIFY] Token已过期\n")
		return nil, errors.New("access token expired")
	}

	return claims, nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// 检验刷新令牌
func RT_Verify(tokenStr string) (*model.CustomClaims, error) {
	raw := utils.StripBearer(tokenStr)
	if err := dao.RefreshToken_Check(raw); err != nil {
		return nil, err
	}
	token, err := jwt.ParseWithClaims(raw, &model.CustomClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok || t.Method.Alg() != jwt.SigningMethodHS256.Alg() {
			return nil, fmt.Errorf("unexpected signing method:%v", t.Header["alg"])
		}
		return refreshSecret, nil
	}, jwt.WithLeeway(5*time.Second))
	if err != nil {
		return nil, err
	}
	claims, ok := token.Claims.(*model.CustomClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid refresh token")
	}
	if claims.Type != "refresh" {
		return nil, errors.New("token is not a refresh type")
	}
	//claims验证通过,判断是否过期,过期则删除
	err = dao.RefreshToken_Check(raw)
	if err != nil {
		return nil, err
	}
	if claims.ExpiresAt.Time.Before(time.Now()) {
		err = dao.RefreshToken_Delete(raw)
		if err != nil {
			return nil, err
		}
		return nil, errors.New("refresh token expired,please login again")
	}
	return claims, nil
}
