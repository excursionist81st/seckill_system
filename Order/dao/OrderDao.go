package dao

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"seckill/Market/model"
	"seckill/Order/mq"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var orders_db *gorm.DB

func InitOrdersDB() error {
	var err error
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/orders?charset=utf8mb4&parseTime=True&loc=Local", DBUser, DBPassword, DBHost, DBPort)
	orders_db, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		return err
	}
	// 自动建表
	err = orders_db.AutoMigrate(&model.Order{})
	return err
}
func CreateOrder(order *model.Order) error {
	if orders_db == nil {
		return errors.New("数据库未连接")
	}
	result := orders_db.Create(order)
	if result.Error != nil {
		return result.Error
	}
	return nil
}
func CloseOrdersDB() {
	if orders_db == nil {
		return
	}
	sqlDB, _ := orders_db.DB()
	err := sqlDB.Close()
	if err != nil {
		log.Println("关闭orders数据库失败:", err)
	} else {
		log.Println("orders数据库关闭成功")
	}
}
func StartOrderConsumer() {
	mq.OpenChannel()
	queueName := "order_queue"
	_, err := mq.Ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("声明订单队列失败:", err)
	}
	msgs, err := mq.Ch.Consume(
		queueName,
		"",
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatal("消费订单消息失败:", err)
	}
	for msg := range msgs {
		var order model.Order
		err := json.Unmarshal(msg.Body, &order)
		if err != nil {
			log.Println("解析订单消息失败:", err)
			msg.Nack(false, false) // 拒绝消息，不重新入队
			continue
		}
		err = CreateOrder(&order)
		if err != nil {
			log.Println("创建订单失败:", err)
			msg.Nack(false, true) // 拒绝消息，重新入队
			continue
		}
		msg.Ack(false) // 确认消息,删除消息
		log.Printf("订单创建成功: 订单号=%d, 商品ID=%d, 用户ID=%d\n", order.ID, order.GoodsID, order.CustomerID)
	}
}
