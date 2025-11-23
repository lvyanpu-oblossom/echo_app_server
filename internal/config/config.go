package config

import (
	"echo_app_golang/util"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	MySQLConf                 MySQLConfig
	AuthConf                  AuthConfig
	Timezone                  string
	ModelConf                 ModelConfig
	AppBaseMySQLConf          MySQLConfig
	AppID                     string
	APIKey                    string // API key for admin operations
	LLMApi                    map[string]LLMApiConfig
	AssistantModel            []AssistantModelConfig
	LongMemoryFieldGroups     map[string]LongMemoryFields
	RecommendWorks            map[string]map[string]int
	WeChatBot                 WeChatBotConfig
	FollowupConf              FollowupConfig
	Invite                    InviteConfig
	EventCard                 EventCardInfo
	NewUserReward             NewUserRewardInfo
	StandardConfig            map[string]interface{}
	AppBaseService            AppBaseService
	EchoAppService            EchoAppService
	ModelSystemMessageService ModelSystemMessageService
}

type AppBaseService struct {
	URL string
}

type EchoAppService struct {
	URL string
}

type ModelSystemMessageService struct {
	URL string
}

type NewUserRewardInfo struct {
	Enabled      bool
	RewardConfig []RewardConfig
}

type WeChatBotConfig struct {
	Enabled           bool              `json:"enabled"`             // 是否启用企业微信群机器人
	Webhooks          map[string]string `json:"webhooks"`            // 群组名称到webhook URL的映射
	DefaultHook       string            `json:"default_hook"`        // 默认webhook URL
	MentionMap        map[string]string `json:"mention_map"`         // 错误类型到@用户的映射
	Timeout           int               `json:"timeout"`             // 请求超时时间(秒)
	LLMTimeoutSeconds int               `json:"llm_timeout_seconds"` // LLM请求超时时间(秒)
}

type EmailTemplate struct {
	Type  string `json:"type"`
	Title string `json:"title"`
	Body  string `json:"body"`
}
type EmailConfig struct {
	EmailSMTPAddr   string          `json:"email_smtp_addr"`
	EmailPort       int             `json:"email_port"`
	EmailSSL        bool            `json:"email_ssl"`
	EmailSender     string          `json:"email_sender"`
	EmailPassword   string          `json:"email_password"`
	EmailSenderName string          `json:"email_sender_name"`
	Templates       []EmailTemplate `json:"email_templates"`
}

type RewardConfig struct {
	Type  string `json:"type"`
	Name  string `json:"name"`
	ID    int    `json:"id"`
	Value int    `json:"value"`
}
type InviteConfig struct {
	InviteCodeLength int            `json:"invite_code_length"`
	EmailConfigFile  string         `json:"email_config_file"`
	RewardConfig     []RewardConfig `json:"reward_config"`
}

var emailConfig *EmailConfig

func (c *InviteConfig) GetEmailConfig() *EmailConfig {
	if emailConfig != nil {
		return emailConfig
	}

	data, err := os.ReadFile(c.EmailConfigFile)
	if err != nil {
		panic(fmt.Sprintf("Failed to read email config file: %v", err))
	}

	emailConfig = &EmailConfig{}
	err = json.Unmarshal(data, emailConfig)
	if err != nil {
		panic(fmt.Sprintf("Failed to unmarshal email config file: %v", err))
	}
	return emailConfig
}

type LongMemoryFields map[string]string

type MySQLConfig struct {
	Host            string
	Port            int
	Database        string
	User            string
	Password        string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime int
}

type AuthConfig struct {
	AccessSecret string
	ExpireHours  int
	TokenType    string
}

type AssistantModelConfig struct {
	Name    string
	Model   string
	Region  string
	Default bool
}

type LLMApiConfig struct {
	Key                    string
	Url                    string
	LastMessageCount       int
	SystemRoleTemplateFile string
	SystemRoleStandard     string
	SystemRoleStandardCall string
	LongMemoryServiceUrl   string
}

type EventCardInfo struct {
	ModelUrl                  string
	Timeout                   int
	APIKey                    string
	LastEventCount            int
	IntervalRounds            int
	LastAssistantMessageCount int
	Ratio                     int
	MinRoundsToTrigger        int
	MinWordsCount             int
	MinWordsRounds            int
	TrggerRoundsAfterFollowup int
}

// 注释以解决类型切换模板未更新问题
//var SystemRoleStandardPromptTemplate = ""

func (c LLMApiConfig) GetSystemRoleStandard() string {
	SystemRoleStandardPromptTemplate := ""
	if SystemRoleStandardPromptTemplate == "" {
		systemRoleStandardBytes, err := os.ReadFile(c.SystemRoleStandard)
		if err != nil {
			fmt.Println("Read system role template file failed:", err)
		}
		SystemRoleStandardPromptTemplate = string(systemRoleStandardBytes)
	}
	return SystemRoleStandardPromptTemplate
}

func (c LLMApiConfig) GetSystemRoleStandardCall() string {
	SystemRoleStandardPromptTemplate := ""
	if SystemRoleStandardPromptTemplate == "" {
		systemRoleStandardBytes, err := os.ReadFile(c.SystemRoleStandardCall)
		if err != nil {
			fmt.Println("Read system role standard call file failed:", err)
		}
		SystemRoleStandardPromptTemplate = string(systemRoleStandardBytes)
	}
	return SystemRoleStandardPromptTemplate
}

var GlobalConfig *Config
var TimeZoneLocation *time.Location

func Now() time.Time {
	return time.Now().In(TimeZoneLocation)
}

func NowShanghai() time.Time {
	return time.Now().In(util.ShanghaiLocation)
}

func FormatTime(t time.Time) string {
	return t.Format(time.DateTime)
}

func FormatTimePtr(t *time.Time) string {
	if t == nil {
		return ""
	}
	return FormatTime(*t)
}

type ModelConfig struct {
	ModelUrl       string
	PersonalPrompt map[string]interface{}
}

type FollowupConfig struct {
	Url                   string
	Timeout               int
	MinIntervalMinutes    int                       // 距离上次推送最小间隔(分钟)
	MaxDailyUserPush      int                       // 单用户每日推送上限
	MaxDailyCharacterPush int                       // 单角色每日推送上限
	ChatRoundsToSend      int                       // 调用模型时发送的聊天轮次
	Priority              map[string]PriorityConfig // 角色优先级配置
	RecentMessageInterval int                       // 距离用户最近一次发消息的时间间隔（秒）
}

type PriorityConfig struct {
	DaysMin         int // 最小天数（用于近期、远期）
	DaysMax         int // 最大天数（用于近期）
	MessageCountMin int // 最小消息数量
	MessageCountMax int // 最大消息数量
	Priority        int // 优先级（数字越小优先级越高）
}

// 默认模型配置
var DefaultLLMApiConfig *AssistantModelConfig
var DefaultModelName string

func GetDefaultLLMApiConfig() *AssistantModelConfig {
	if DefaultLLMApiConfig == nil {
		for _, modelConfig := range GlobalConfig.AssistantModel {
			if modelConfig.Default {
				DefaultLLMApiConfig = &modelConfig
				DefaultModelName = modelConfig.Name
				return DefaultLLMApiConfig
			}
		}
		panic("no default model found")
	}
	return DefaultLLMApiConfig
}

func (c *ModelConfig) GetPersonaPrompt() map[string]interface{} {
	if c.PersonalPrompt != nil && len(c.PersonalPrompt) > 0 {
		return c.PersonalPrompt
	}

	var personaPrompt map[string]interface{}

	data, err := os.ReadFile("./etc/personal_prompt.json")
	if err != nil {
		panic(fmt.Sprintf("Failed to read email config file: %v", err))
	}

	err = json.Unmarshal(data, &personaPrompt)
	if err != nil {
		panic(fmt.Sprintf("Failed to unmarshal email config file: %v", err))
	}

	c.PersonalPrompt = personaPrompt

	return personaPrompt
}

var standardConfig map[string]interface{}

func GetStandardConfig() map[string]interface{} {
	if standardConfig != nil && len(standardConfig) > 0 {
		return standardConfig
	}

	data, err := os.ReadFile("./etc/config.json")
	if err != nil {
		panic(fmt.Sprintf("Failed to read email config file: %v", err))
	}

	err = json.Unmarshal(data, &standardConfig)
	if err != nil {
		panic(fmt.Sprintf("Failed to unmarshal email config file: %v", err))
	}

	return standardConfig
}
