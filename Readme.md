# 数据库配置说明
<br>## 需要填写的配置文件
<br>__每个微服务__(一共3个)的 `dao/db_config.go` 文件中，需要填写数据库用户名和密码：
<br><br><br>
``<br>package dao
<br><br><br>
<br>// 数据库配置常量
<br>const (
<br>	DBUser     = "username"  // 数据库用户名
<br>	DBPassword = "secret"         // 数据库密码
<br>	DBHost     = "127.0.0.1"
<br>	DBPort     = "3306"
<br>)<br><br><br>
<br>微服务
<br>1.user
<br>1)注册，登录，at检验,at刷新
<br>2)测试暂用at有效时间为1000min,rt有效时间为7days
<br>3)注意:普通创建用户只有costumer权限,只能购买商品;有shopper权限者才可以发布商品
<br>4)为便于测试,注册用户时用户名包含"AAAZBPF"的用户自动权限设计为shopper
<br>2.market
<br>1)上货,查货,购买
<br>3.order
<br>1)创建订单
<br>使用的
<br>kitex框架,RabbitMQ,etcd
<br><br><br>
<br>设计
<br>购买请求记作n,订单创建请求n不变,通过mq降低压力
<br>库存更改部分通过记录5s内的所有购买请求合成为1次以降低sql压力
