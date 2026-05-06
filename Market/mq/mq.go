package mq

import (
	"log"

	"github.com/rabbitmq/amqp091-go"
)

var MQConn *amqp091.Connection
var Ch *amqp091.Channel

func InitMQ() {
	var err error
	MQConn, err = amqp091.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("连接MQ失败:%v", err)
	}
	
	// 创建Channel
	Ch, err = MQConn.Channel()
	if err != nil {
		log.Fatalf("创建Channel失败:%v", err)
	}
	
	queueName := "db_sync_queue"
	_, err = Ch.QueueDeclare(
		queueName,
		true, // 持久化
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("声明队列失败：%v", err)
	}
}
func CloseMQ() {
	if MQConn != nil {
		err := MQConn.Close()
		if err != nil {
			log.Println("关闭MQ连接失败:%v", err)
		}
	}
}
func OpenChannel() {
	var err error
	Ch, err = MQConn.Channel()
	if err != nil {
		log.Fatalf("创建通道失败：%v", err)
	}
}
func CloseChannel() {
	if Ch != nil {
		err := Ch.Close()
		if err != nil {
			log.Println("关闭MQ通道失败:%v", err)
		}
	}
}

// Publish 发送消息到队列
func Publish(body []byte) error {
	err := Ch.Publish(
		"",            // exchange
		"db_sync_queue", // queue name
		false,
		false,
		amqp091.Publishing{
			DeliveryMode: amqp091.Persistent, // 持久化消息
			ContentType:  "application/json",
			Body:         body,
		},
	)
	return err
}
