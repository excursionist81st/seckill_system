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
		log.Fatal("连接MQ失败:", err)
	}
	Ch, err = MQConn.Channel()
	if err != nil {
		log.Fatal("创建Channel失败:", err)
	}
}

func CloseMQ() {
	if MQConn != nil {
		err := MQConn.Close()
		if err != nil {
			log.Println("关闭MQ连接失败:", err)
		}
	}
}

func OpenChannel() {
	var err error
	Ch, err = MQConn.Channel()
	if err != nil {
		log.Fatal("创建通道失败:", err)
	}
}

func CloseChannel() {
	if Ch != nil {
		err := Ch.Close()
		if err != nil {
			log.Println("关闭MQ通道失败:", err)
		}
	}
}

func Publish(body []byte) error {
	err := Ch.Publish(
		"",
		"order_queue",
		false,
		false,
		amqp091.Publishing{
			DeliveryMode: amqp091.Persistent,
			ContentType:  "application/json",
			Body:         body,
		},
	)
	return err
}
