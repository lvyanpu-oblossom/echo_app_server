package svc

import (
	"echo_app_golang/internal/config"
	"echo_app_golang/util"
	"fmt"
	"os"
	"strconv"
	"time"

	"echo_app_golang/internal/middleware"

	AppBase "echo_app_golang/lib/app_base"

	_ "github.com/go-sql-driver/mysql"
	"github.com/uptrace/bun"
	"github.com/zeromicro/go-zero/rest"
)

type ServiceContext struct {
	Config           config.Config
	DB               *bun.DB
	AppBaseDB        *bun.DB
	AuthMiddleware   rest.Middleware
	ManageMiddleware rest.Middleware
	WeChatBot        *WeChatBotService
	EmailSender      *util.EmailSender
	AppBaseService   *AppBase.AppBase
}

func NewServiceContext(c config.Config) (*ServiceContext, error) {
	err := updateConfigByEnv(&c)
	if err != nil {
		return nil, err
	}

	config.GlobalConfig = &c

	db, err := InitDB(c.MySQLConf)
	if err != nil {
		return nil, err
	}

	appbaseDB, err := InitDB(c.AppBaseMySQLConf)
	if err != nil {
		return nil, err
	}

	location, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return nil, err
	}
	config.TimeZoneLocation = location

	// 初始化企业微信群机器人服务
	wechatBotService := NewWeChatBotService(&c.WeChatBot)

	emailSender := util.NewEmailSender(util.EmailConfig{
		SMTPAddr: c.Invite.GetEmailConfig().EmailSMTPAddr,
		Sender:   c.Invite.GetEmailConfig().EmailSender,
		Password: c.Invite.GetEmailConfig().EmailPassword,
	})

	return &ServiceContext{
		AppBaseService:   AppBase.NewAppBase(c.AppBaseService.URL),
		Config:           c,
		DB:               db,
		AppBaseDB:        appbaseDB,
		AuthMiddleware:   middleware.NewAuthMiddleware(nil).Handle,
		ManageMiddleware: middleware.NewManageMiddleware().Handle,
		WeChatBot:        wechatBotService,
		EmailSender:      emailSender,
	}, nil
}

func updateConfigByEnv(c *config.Config) error {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	database := os.Getenv("DB_DATABASE")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")

	if host != "" {
		c.MySQLConf.Host = host
	}
	if port != "" {
		portInt, err := strconv.Atoi(port)
		if err != nil {
			return fmt.Errorf("invalid DB_PORT: %s", port)
		}
		c.MySQLConf.Port = portInt
	}
	if database != "" {
		c.MySQLConf.Database = database
	}
	if user != "" {
		c.MySQLConf.User = user
	}
	if password != "" {
		c.MySQLConf.Password = password
	}
	return nil
}
