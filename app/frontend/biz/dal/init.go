package dal

import (
	"github.com/cloudwego/biz-demo/gomall/app2/frontend/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app2/frontend/biz/dal/redis"
)

func Init() {
	redis.Init()
	mysql.Init()
}
