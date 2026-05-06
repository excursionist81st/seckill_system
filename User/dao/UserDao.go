package dao

import (
	"errors"
	"fmt"
	"seckill/User/model"
	"seckill/User/utils"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var user_db *gorm.DB

func Init_userDB() error {
	var err error
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/user?charset=utf8mb4&parseTime=True&loc=Local", DBUser, DBPassword, DBHost, DBPort)
	user_db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	err = user_db.AutoMigrate(&model.User{})
	return err
}
func User_Create(user *model.User) (err error) {
	if user_db == nil {
		return errors.New("数据库未连接")
	}
	user.Password, err = utils.EncryptPasswordByBcrypt(user.Password)
	if err != nil {
		return errors.New("密码加密失败")
	}
	result := user_db.Create(user)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func Login_Check(login *model.Login) (id uint64, err error) {
	if user_db == nil {
		return 0, errors.New("数据库未连接")
	}
	user := &model.User{}
	result := user_db.Where("username=?", login.Username).First(user)
	if result.Error != nil {
		return 0, errors.New("用户名或密码错误")
	}
	if !utils.VerifyPasswordByBcrypt(user.Password, login.Password) {
		return 0, errors.New("用户名或密码错误")
	}
	return user.ID, nil
}
func Close_UserDB() {
	if user_db == nil {
		return
	}
	sqlDB, _ := user_db.DB()
	sqlDB.Close()
}
