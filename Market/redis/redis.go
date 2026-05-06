package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"seckill/Market/dao"
	"seckill/Market/model"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/rabbitmq/amqp091-go"
)

var ctx = context.Background()
var RDB *redis.Client
var MQConn *amqp091.Connection
var Ch *amqp091.Channel

func InitRedis() error {
	RDB = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})
	pong, err := RDB.Ping(ctx).Result()
	if err != nil {
		return errors.New("连接Redis失败: " + err.Error())
	}
	fmt.Println(pong)
	return nil
}
func CloseRedis() {
	err := RDB.Close()
	if err != nil {
		log.Println("关闭Redis连接失败:", err)
	}
}
func SetWithRandom(ctx context.Context, key string, value interface{}, basetime time.Duration) error {
	offset := time.Duration(rand.Intn(10)-5) * time.Minute
	expire := basetime + offset
	if expire < 0 {
		expire = basetime
	}
	return RDB.Set(ctx, key, value, expire).Err()
}
func Stock(id uint64, stock string, endtime string) error {
	ending, err := time.Parse("2006-01-02 15:04:05", endtime)
	if err != nil {
		return err
	}
	expire := time.Until(ending)
	var goods model.Goods
	err = json.Unmarshal([]byte(stock), &goods)
	if err != nil {
		return err
	}
	idStr := strconv.FormatUint(id, 10)
	err = SetWithRandom(ctx, "stock:"+idStr, goods.Stock, expire)
	if err != nil {
		return err
	}
	err = SetWithRandom(ctx, "stock:"+idStr, stock, expire)
	if err != nil {
		return err
	}
	err = RDB.SAdd(ctx, "stocks", idStr).Err()
	if err != nil {
		return err
	}

	return nil
}
func GetData(ctx context.Context, id uint64) (string, error) {
	key := "stocks:" + strconv.FormatUint(id, 10)
	val, err := RDB.Get(ctx, key).Result()
	if err == redis.Nil {
		dbResult, dbErr := dao.GoodsGetByID(id)
		if dbErr != nil {
			RDB.SetEX(ctx, key, "", time.Minute*5)
			return "", dbErr
		}
		dbResult_marshal, err := json.Marshal(dbResult)
		if err != nil {
			return "", err
		}
		RDB.SetEX(ctx, key, dbResult_marshal, 30*time.Minute)
		return "", dbErr
	} else if err != nil {
		return "", err
	}
	if val == "" {
		return "", errors.New("数据不存在")
	}
	return val, nil
}

func Get() ([]model.Goods, error) {
	keys, err := RDB.Keys(ctx, "stocks:*").Result()
	if err != nil {
		return []model.Goods{}, err
	}
	var goods []model.Goods
	for _, key := range keys {
		val, err := RDB.Get(ctx, key).Result()
		if err != nil {
			continue
		}
		var good model.Goods
		err = json.Unmarshal([]byte(val), &good)
		if err != nil {
			continue
		}
		idStr := strconv.FormatUint(good.ID, 10)
		stock, err := RDB.Get(ctx, "stock:"+idStr).Result()
		if err == nil {
			stockVal, _ := strconv.ParseInt(stock, 10, 64)
			good.Stock = stockVal
		}
		if good.StartTime.Before(time.Now()) {
			goods = append(goods, good)
		}
	}
	return goods, nil
}
func Buy(id uint64, name string) error {
	idStr := strconv.FormatUint(id, 10)
	stockKey := "stock:" + idStr
	exists, err := RDB.SIsMember(ctx, "stocks", idStr).Result()
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("购买失败，商品不可购买")
	}
	result, err := RDB.Decr(ctx, stockKey).Result()
	if err != nil {
		return err
	}
	if result < 0 {
		RDB.Incr(ctx, stockKey)
		return errors.New("库存不足")
	}
	RDB.Incr(ctx, "sales:"+idStr)
	return nil
}

func SyncDataToDB() {
	ticker := time.NewTicker(5 * time.Second)
	for range ticker.C {
		stocks, err := RDB.Get(ctx, "sales:*").Result()
		if err != nil {
			log.Println("在"+time.Now().Format("2006-01-02 15:04:05")+"获取销量失败：", err)
			continue
		}
		buys := []model.Buy{}
		json.Unmarshal([]byte(stocks), &buys)
		err = dao.Buy(buys)
		if err != nil {
			log.Println("在"+time.Now().Format("2006-01-02 15:04:05")+"同步数据库失败：", err)
			continue
		}
		log.Println("在" + time.Now().Format("2006-01-02 15:04:05") + "同步无异常")
	}
}
