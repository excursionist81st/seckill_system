package dao

import (
	"errors"
	"fmt"
	"log"
	"seckill/User/model"
	"seckill/User/utils"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var refresh_token_db *gorm.DB

func Init_RefreshTokenDB() error {
	var err error
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/refresh_tokens?charset=utf8mb4&parseTime=True&loc=Local", DBUser, DBPassword, DBHost, DBPort)
	refresh_token_db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	err = refresh_token_db.AutoMigrate(&model.RefreshToken{})
	return err
}
func RefreshToken_Create(RT *model.RefreshToken) error {
	if refresh_token_db == nil {
		return errors.New("数据库未连接")
	}
	result := refresh_token_db.Create(RT)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func RefreshToken_Check(RT string) error {
	RT = utils.StripBearer(RT)
	if refresh_token_db == nil {
		return errors.New("数据库未连接")
	}
	result := refresh_token_db.Where("token=?", RT).First(&model.RefreshToken{})
	if result.Error != nil {
		return errors.New("刷新令牌无效")
	}
	return nil
}
func RefreshToken_Delete(RT string) error {
	RT = utils.StripBearer(RT)
	if refresh_token_db == nil {
		return errors.New("数据库未连接")
	}
	result := refresh_token_db.Where("token=?", RT).Delete(&model.RefreshToken{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func Close_RefreshTokenDB() {
	if refresh_token_db == nil {
		return
	}
	sqlDB, _ := refresh_token_db.DB()
	err := sqlDB.Close()
	if err != nil {
		log.Println("关闭homework数据库失败:", err)
	} else {
		log.Println("homework数据库关闭成功")
	}
}
