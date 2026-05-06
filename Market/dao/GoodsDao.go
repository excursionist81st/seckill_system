package dao

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"seckill/Market/model"
	"seckill/Market/mq"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var goods_db *gorm.DB

func Init_GoodsDB() error {
	var err error
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/goods?charset=utf8mb4&parseTime=True&loc=Local", DBUser, DBPassword, DBHost, DBPort)
	goods_db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	// 自动建表
	err = goods_db.AutoMigrate(&model.Goods{})
	return err
}
func Stock(goods *model.Goods) error {
	if goods_db == nil {
		return errors.New("数据库未连接")
	}
	result := goods_db.Create(goods)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func GoodsGet() ([]model.Goods, error) {
	if goods_db == nil {
		return nil, errors.New("数据库未连接")
	}
	var goods []model.Goods
	result := goods_db.Find(&goods)
	if result.Error != nil {
		return nil, result.Error
	}
	return goods, nil
}
func GoodsGetByID(id uint64) (*model.Goods, error) {
	if goods_db == nil {
		return nil, errors.New("数据库未连接")
	}
	var goods model.Goods
	result := goods_db.First(&goods, id)
	if result.Error != nil {
		return nil, result.Error
	}
	return &goods, nil
}
func Buy(goods []model.Buy) error {
	if goods_db == nil {
		return errors.New("数据库未连接")
	}
	for _, g := range goods {
		result := goods_db.Model(&model.Goods{}).Where("id = ?", g.GoodsID).Update("stock", gorm.Expr("stock - ?", g.Sum))
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return errors.New("购买失败，库存不足或商品不可购买")
		}
	}
	return nil
}
func Close_GoodsDB() {
	if goods_db == nil {
		return
	}
	sqlDB, _ := goods_db.DB()
	err := sqlDB.Close()
	if err != nil {
		log.Println("关闭homework数据库失败:", err)
	} else {
		log.Println("homework数据库关闭成功")
	}
}

// StartConsumer 启动MQ消费者，处理数据库写入
func StartConsumer() {
	// 打开channel
	mq.OpenChannel()

	// 消费消息
	msgs, err := mq.Ch.Consume(
		"db_sync_queue", // queue
		"",              // consumer
		false,           // auto-ack
		false,           // exclusive
		false,           // no-local
		false,           // no-wait
		nil,             // args
	)
	if err != nil {
		log.Fatal("消费消息失败:", err)
	}

	log.Println("MQ消费者已启动,等待消息...")

	// 处理消息
	for msg := range msgs {
		// 解析消息
		var goods model.Goods
		err := json.Unmarshal(msg.Body, &goods)
		if err != nil {
			log.Println("解析消息失败:", err)
			msg.Nack(false, false) // 拒绝消息
			continue
		}

		// 写入数据库
		err = Stock(&goods)
		if err != nil {
			log.Println("写入数据库失败:", err)
			msg.Nack(false, true) // 重新入队
			continue
		}

		// 确认消息
		msg.Ack(false)
		log.Printf("商品写入数据库成功: ID=%d, Name=%s\n", goods.ID, goods.Name)
	}
}
