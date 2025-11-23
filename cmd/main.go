package main

import (
	"echo_app_golang/internal/config"
	"echo_app_golang/internal/handler"
	"echo_app_golang/internal/svc"
	"flag"
	"fmt"
	"os"
	"strconv"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/echoappservice.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	// 从环境变量覆盖数据库配置（适用于阿里云函数计算）
	overrideConfigFromEnv(&c)

	ctx, err := svc.NewServiceContext(c)
	if err != nil {
		panic(err)
	}
	handler.RegisterHandlers(server, ctx)

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}

// 从环境变量中覆盖数据库配置
func overrideConfigFromEnv(c *config.Config) {
	if host := os.Getenv("MYSQL_HOST"); host != "" {
		c.MySQLConf.Host = host
	}
	if port := os.Getenv("MYSQL_PORT"); port != "" {
		portInt, err := strconv.Atoi(port)
		if err != nil {
			panic(err)
		}
		c.MySQLConf.Port = portInt
	}
	if user := os.Getenv("MYSQL_USER"); user != "" {
		c.MySQLConf.User = user
	}
	if password := os.Getenv("MYSQL_PASSWORD"); password != "" {
		c.MySQLConf.Password = password
	}
	if dbName := os.Getenv("MYSQL_DATABASE"); dbName != "" {
		c.MySQLConf.Database = dbName
	}

	if host := os.Getenv("AppBase_MYSQL_HOST"); host != "" {
		c.AppBaseMySQLConf.Host = host
	}
	if port := os.Getenv("AppBase_MYSQL_PORT"); port != "" {
		portInt, err := strconv.Atoi(port)
		if err != nil {
			panic(err)
		}
		c.AppBaseMySQLConf.Port = portInt
	}
	if user := os.Getenv("AppBase_MYSQL_USER"); user != "" {
		c.AppBaseMySQLConf.User = user
	}
	if password := os.Getenv("AppBase_MYSQL_PASSWORD"); password != "" {
		c.AppBaseMySQLConf.Password = password
	}
	if dbName := os.Getenv("AppBase_MYSQL_DATABASE"); dbName != "" {
		c.AppBaseMySQLConf.Database = dbName
	}

	if nativeKey := os.Getenv("Native_Model_Key"); nativeKey != "" {
		// 检查 Native 配置是否存在
		if apiConfig, exists := c.LLMApi["Native"]; exists {
			apiConfig.Key = nativeKey // 仅更新 Key 字段
			c.LLMApi["Native"] = apiConfig
		}
	}
}
