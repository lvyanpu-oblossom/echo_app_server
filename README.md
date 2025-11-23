# 阿里云fc函数部署
## 1.下载部署工具
    npm install @serverless-devs/s -g
## 2. 配置账号 参看 https://docs.serverless-devs.com/user-guide/config/ 配置密钥-引导式配置
    执行 s config add
    执行时 【Please create alias for key pair】配置，即【账户简称】设为：aliyun （即可不执行第3步）
    配置完成后 s config get 获取当前配置、配置参考如下： 
    aliyun: 
        __provider:      Alibaba Cloud
        AccessKeyID:     LTA******************K
        AccessKeySecret: ghk************************x
        AccountID:       137**********0
## 3.修改deploy_aliyun_test.sh文件里的access为第2步配置账户时的alias（默认aliyun）
## 4.chmod +x deploy_aliyun_test.sh
## 5.make deploy_aliyun_test
## 以上即部署成功

## 注意事项：.sh里的部署命令，默认都是只部署代码不改配置。基本无需修改。
    .sh里的部署命令配置如下，了解即可：
    # 仅部署代码 不改函数配置 （无需带环境变量）
    # s deploy --use-local --type code
    # 部署代码 部署函数配置 （必须带环境变量）
    # s deploy --use-local


# 注意
## 调取AI接口时必须打印接口地址、入参、出参。
## 所有error都要打印出来，便于发现问题。

# 接口文档

## 作品

### GET /works/recommend/{version}
**推荐作品**
```
参数：
- version: 版本，可选值为：all, u1
- page: int?, // 可选
- count: int?=20, // 可选，默认为20

返回:{
    "works": [
        {
            id, name, avatar, favorites, visitors, description, additional,
            detail,//1.5版本起不再使用
            messages: [{message}] 仅推荐已聊过天的人物时返回当前persona的最新的10条聊天信息，否则不返回messages字段
            "persona_info": {
                "persona": {
                    "id": int, // ID
                    "name": string, // 名称
                    "desc": string, // 介绍
                    "img": string, // 图片
                    "sex": string, // 男 male 女 female 其他 other        
                    "created_at": timestamp,
                    "updated_at": timestamp,     
                },
                "last_persona":{
                    "id": int, // ID
                    "name": string, // 名称
                    "desc": string, // 介绍
                    "img": string, // 图片
                    "sex": string, // 男 male 女 female 其他 other        
                    "created_at": timestamp,
                    "updated_at": timestamp,        
                },//上次最近使用的persona，若无则为空     
                "builtin_personas":[{id,name,desc,img,sex,created_at,updated_at}]?,//personas表里的记录，
                "all_bond_relations":[string], 
                "current_bond_relation": string?, // 当前激活的bond_relation
                "reputation_level": int, // 好感度等级，1,2,3,4,5
                "reputation_value": int, // 好感度数值
                "greeting_content": string, // 通用开场白
                "greeting_audios": [string], // 通用开场白每段正文的音频url列表
                "greeting_replies": [string], // 通用开场白每段正文的回复列表
            },
            "rounds": int?, //聊天总轮次，包括删除掉的消息，只统计assistant的数量
            "unread": int? // 未读消息数，只考虑"from"为空从头开始查时返回
            "next": any? //无表示无更多历史消息
        }
    ]
}
说明：从works表中is_deleted==0%%status==3&&recommend_status==1里面，随机抽取count条记录返回
version=='all': 只返回workType=='story'的记录
version=='u1': 代表 workType==('story'||'character')

配置：
RecommendWorks:
  all:
    story: 20
  story:
    story: 20
  u1:          
    story: 4
    character: 16

注意：推荐人物时，不推荐已经聊过天的人物

```

### POST /works/recommend/exposure/{work_id}
**推荐作品曝光**
```
```

### GET /works/search/{type}
**搜索作品**
```
不校验token
参数：
   type: 作品类型，可选值为：all, story, character, agent, interact
   keyword: string?, // 可选
   need_total: bool?=false, // 可选，默认为False
   count: int?=20, // 可选，默认为20
   from: any? //无表示从头开始。值为前一次查询结果中的next属性的值

返回:
{
    "works": [{
            id, name,type,status, avatar, favorites, visitors, description, additional
    }, ...],
    "next": any? //无表示无下一页
    "total": int? //need_total为True时返回
}
只返回status==3 AND is_deleted==0 的记录，按created_at倒排序
```

### GET /works/{work_id}
**查询作品详情信息**
```
request:
{
    "need_favorited": bool?=false,
    "need_author": bool?=false,
    "need_detail2": bool?=false,
    "need_detail3": bool?=false,
    "need_extra": bool?=false,
}
response:
{
    "work": {
        id, name,type,status, avatar, favorites, visitors, description, additional, detail, detail2?, detail3?, extra?, 
        created_at, updated_at, deleted_at, is_deleted
    },
    "author": {//user表
        user_id, name,avatar
    },//可空，仅当need_author为True时返回
    "is_favorited": bool? //可空，仅当need_favorited为True时返回
    "story":{//小说类型need_detail3为True时返回
        "reading_progress":{ // 阅读进度，仅当need_detail3为True时返回
            "chapter": int,
            "offset": int
        }
    },
    "character":{//人物类型need_detail3为True时返回
        "chat_rounds": int,//聊天轮次
        "reputation_level": int, // 好感度等级，1,2,3,4,5
        "reputation_value": int, // 好感度数值
        "current_bond_relation": string?, // 当前激活的bond_relation
        "stories":[{works表基本信息}]//目前只返回parent_id不为空的work作品1条
    }
}
```

初始化聊天轮次：
```
insert into conversations_rounds (work_id,user_id,total_rounds)
SELECT work_id, user_id, count(*)
FROM works_messages
where role = 'assistant'
group by work_id, user_id;
```

## 作品收藏
### POST /works/{work_id}/favorite
**收藏作品**

### DELETE /works/{work_id}/favorite
**取消收藏作品**

### GET /works/favorites/{type}
**查询本人收藏的某类型作品列表**
```
满足status==3&&is_deleted==0条件的
按收藏时间(favorited_at)降序
只返回基础字段
request:
{
    "need_total": bool?=false, // 可选，默认为False
    "count": int?=20, // 可选，默认为20
    "from": any? //无表示从头开始。值为前一次查询结果中的next属性的值
}
response:
{
    "works": [
        {
            id, name, avatar, favorites, visitors, favorited_at
        }
    ],
    "next": any? //无表示无下一页
    "total": int? //need_total为True时返回
}
分页方式：works_id?, created_at?
```

## 小说
### GET /stories/{works_id}/characters
**查询故事中的角色**
```
不校验token
request: 无
response:{
    "characters": [
        {
            id, type, name, avatar, description, additional
        }
    ]
}
```

### POST /stories/{works_id}/reading_progress
**上报用阅读进度**
```
request:
{
    “chapter”: int,
    "offset": int,
}
说明：
1) 将进度写入到数据库表reading_progress中
2) 若当前用户是第一次阅读该作品（即添加记录时），works表的visitors字段加1
```

## 聊天和会话

### GET /conversations
**查询会话列表**
```
request:
{
    "count": int?=20, // 可选，默认为20
    "from": any? //无表示从头开始。值为前一次查询结果中的next属性的值
}
response:
{
    "conversations": [
        {
            "id": int, 
            "type": int,
            "work": {
                "id": int,
                "name": string,
                "avatar": string
                "additional": {...},
            }
            "persona":{
                "id": int,
                "name": string,
                "img": string
            },
            "last_message":{
                "id": int,
                "content": string,
                "created_at": timestamp
            },
            "unread": int // 未读消息数
        },
    ],
    "next": any? //无表示无下一页
    "total_unread": int // 未读消息总数
}
```

### DELETE /conversations/{conversation_id}
**删除会话**
```
将conversation记录is_deleted=1，不删除work_messages中的记录
```

### POST /conversations/works/{work_id}
**发送消息（角色/互动故事）**
```
request:{
    "group_id": int?=0, // 可选，默认0表示单聊
    "contents": [string, ...],   // 消息内容,数组，可多条
    “stream": bool?=false, // 流式返回，默认为False
    "role": "user"|"system", // 可选，默认为"user",
    "type": role为"user"时值为”text"或"call"(默认"text"); role为”system“时为系统消息类型，必填项(如video_call_duration)
    "extra": json? // 可选，额外信息
}
response:{
    "content": string?, // 仅在流模式下才带有content返回
    "assistant_message": {
        "id": int,
        "role": string,
        "assistant_id": int?=0,// 0表示单聊或GM
        "content": string,
        "created_at": timestamp,
    }, // 流模式下，最后一条才带有assistant_message返回
    "more_messages": [{messages表各字段}],
    "conversation": 同/conversations返回的数组元素, 流模式下，最后一条才带有conversation返回
}
说明：若当前用户没有work_id的会话，则先新建

如果type=call,则消息的基本信息保存到works_messages(增加extra字段),聊天内容保存到表works_messages，其它逻辑相同。

针对text和call类型，不处理system类型的消息
发送消息时，记录rag、llm服务的调用情况到work_messages_log表

字段：
message_id int（work_messages表中assistant消息的id）
rag_time int RAG查询的毫秒数，没有查询写成0。（查询长记忆的时长）
llm_time int LLM查询返回首包的毫秒数（收包时间-发请求的时间）
input_tokens int LLM输入token数（流模式的最后一个包）
output_tokens int LLM输出token数
created_at timestamp
updated_at timestamp
```

```
system 消息：
具体格式与说明： 
{"type": "audio_call_duration", "extra": {"duration": int}}
{"type": "video_call_duration", "extra": {"duration": int}}
处理：自动对video_call_duration类型的asset进行消费

{"type": "unlock_memory_fragment", "extra": {"number":int, "name":"","content":"","round": int}}
若是文字聊天(type=='text'),回复消息后，
获取下一级未解锁轮次 := 角色的extra.memory_fragments数组中的round值>conversations_round.unlock_round的最小轮次）
若 conversations_round.total_round >= 下一级未解锁轮次
添加此系统消息，让conversations_round.unlock_round=下一级未解锁轮次，并添加到回复消息的more_messages里面
number为解锁的记忆碎片的序号，从1开始
```

发送call以外类型的消息时，检查前一条类型不是call的消息如果是multi_agent_event类型，若用户未处理该事件（即没有接受也没有拒绝），则将该消息标记为拒绝(即将该消息的is_deleted设置为true)


### GET /conversations/works/{work_id}
**查询历史消息（角色/互动故事）**
```
request:{
    "count": int?=20, // 可选，默认为20
    "from": any? //无表示从头开始。值为前一次查询结果中的next属性的值
}
response:{
    "messages": [
        {
            "id": int,
            "role": string, // "user" | "assistant"
            "type": "text"|"system",
            "content": string,
            "like": int, // 0: 无; 1: 点赞; -1: 点踩
            "extra": json? // 可选，额外信息
            "created_at": timestamp,
            "unread": int, // 返回当前聊天的未读消息数 只考虑"from"为空时，从数据库conversations表查unread值即可，from有值时肯定是0不用返回"
        }, ...
    ],
    "next": any? //无表示无下一页
    "rounds": int?, //聊天总轮次，包括删除掉的消息，只统计assistant的数量，只需from为空从头开始查时返回

    // 以下字段仅当from为null时返回
    "unread": int? // 未读消息数，只考虑"from"为空从头开始查时返回
    "work":{id, name,type,status, avatar, favorites, visitors, description, additional, detail, 
        created_at, updated_at},
    "persona":{
        "id": int, // ID
        "name": string, // 名称
        "desc": string, // 介绍
        "img": string, // 图片
        "sex": string, // 男 male 女 female 其他 other        
        "created_at": timestamp,
        "updated_at": timestamp,        
    },
    "last_persona":{
        "id": int, // ID
        "name": string, // 名称
        "desc": string, // 介绍
        "img": string, // 图片
        "sex": string, // 男 male 女 female 其他 other        
        "created_at": timestamp,
        "updated_at": timestamp,        
    },//上次最近使用的persona，若无则为空
    "builtin_personas":[{id,name,desc,img,sex,created_at,updated_at}]?,//personas表里的记录，
    "all_bond_relations":[string], 
    "current_bond_relation": string?, // 当前激活的bond_relation
    "reputation_level": int, // 好感度等级，1,2,3,4,5
    "reputation_value": int, // 好感度数值
    // 无聊天记录时返回以下字段
    "greeting_content": string, // 通用开场白
    "greeting_audios": [string], // 通用开场白每段正文的音频url列表
    "greeting_replies": [string], // 通用开场白每段正文的回复列表
}
说明：不要返回call类型的消息
```

### POST /conversations/works/{work_id}/read
**清除指定会话的未读消息**
```
request:
{
}
response:
{
  "total_unread": int, //返回剩余的未读消息总数
}
```

### POST /conversations/works/messages/{id}/like
**点赞消息（角色/互动故事）**
```
request:
{
    "like_status": int // 0: 无; 1: 点赞; -1: 点踩
    "comments": {...} // 评论信息
}
response:{}
```

## 人设

### POST /personas
**创建全局人设**
```
request:{
    "name": string, // 名称
    "desc": string, // 介绍
    "img": string, // 头像
    "sex": string, // 男 male 女 female 其他 other
}
response:{
    persona:{
        "id": int, // ID
        "name": string, // 名称
        "desc": string, // 介绍
        "img": string, // 图片
        "sex": string, // 男 male 女 female 其他 other        
        "created_at": timestamp,
        "updated_at": timestamp,
    }
    }
对应数据库的personas表


新增用户编辑内容合规性检查逻辑，原有逻辑不变，当审核失败请求报错返回的type信息为"content_audit_failed"
response:
{
    "type": "content_audit_failed"
}

```

### PATCH /personas/{persona_id}
**修改全局人设**
```
request:{
    "name": string?, // 名称
    "desc": string?, // 介绍
    "img": string?, // 头像
    "sex": string?, // 男 male 女 female 其他 other
}
response:{
    persona:{
        "id": int, // ID
        "name": string, // 名称
        "desc": string, // 介绍
        "img": string, // 图片
        "sex": string, // 男 male 女 female 其他 other        
        "created_at": timestamp,
        "updated_at": timestamp,
    }
}
对应数据库的personas表

新增用户编辑内容合规性检查逻辑，原有逻辑不变，当审核失败请求报错返回的type信息为"content_audit_failed"
response:
{
    "type": "content_audit_failed"
}
```

### GET /personas/current
**获取当前用户的全局人设**
```
response:{
    persona:{
        "id": int, // ID
        "name": string, // 名称
        "desc": string, // 介绍
        "img": string, // 图片
        "sex": string, // 男 male 女 female 其他 other        
        "created_at": timestamp,
        "updated_at": timestamp,
    }
}
```

### POST /personas/current/{persona_id}
**设置当前用户的全局人设**
```
需检查persona_id必须是当前用户的人设，否则返回400错误
```

### GET /personas
**查询当前用户的全局人设列表**
```
response:{
    "list":[
        "id": int, // ID
        "name": string, // 名称
        "desc": string, // 介绍
        "img": string, // 图片
        "sex": string, // 男 male 女 female 其他 other        
        "created_at": timestamp,
        "updated_at": timestamp,
    ],
    "current_id ": int, // 当前人设
}
```

### GET /works/{work_id}/personas
**查询作品的用户人设列表**
```
response:{
    "list":[
        "name": string, // 名称
        "desc": string, // 介绍
        "img": string, // 图片
        "sex": string, // 男 male 女 female 其他 other        
        "relation": string, 
        "answers": string, 
        "created_at": timestamp,
        "updated_at": timestamp,
    ]
}
```

### GET /works/{work_id}/personas/used
**查询作品已使用的用户人设ID**
```
response:{
    "ids":[string]
}
```

### POST /works/{work_id}/persona/{persona_id}
**设置作品的当前用户人设**
```
request:无
response:{
    "conversation": {
        "id": int, 
        "type": int,
        "work": {
            "id": int,
            "name": string,
            "avatar": string
            "additional": {...},
        }
        "last_message":{
            "id": int,
            "content": string,
            "created_at": timestamp
        },
        "unread": int // 未读消息数    
    },
    "reputation_level": int, // 好感度等级，1,2,3,4,5
    "reputation_value": int, // 好感度数值
    "current_bond_relation": string?, // 当前激活的bond_relation
}
处理：
* 作品当前人设切换或设置后，conversations表里增加和修改记录，将persona_id设置为智能体的当前persona_id，并将is_deleted设置为0
* 在work_messages表里，添加一条开场白消息，并更新conversations表里的last_message（删除原来第1次聊天时插入开场白的处理）
（容错处理：如果没有找到开场白，开场白默认“你好！”）
```

### POST /works/{work_id}/relation
**设置作品当前人设的关系**
```
request:{
    "relation": string 
}
response:无
```

### POST /works/{work_id}/reputation_level
**设置作品当前人设的好感度等级**
```
request:{
   "level": int 
}
response:无
```

## 发现（App和管理端）

### GET /explore/banners/{type}
**返回横幅列表**
```
不校验token
type: all/active/inactive，App固定使用active
request:{
   page_no: int, //页号
   page_size: int //每页数量
   from_time: string? // 可选，格式为"YYYY-MM-DD 00:00:00"
   to_time: string? // 可选，格式为"YYYY-MM-DD 23:59:59"
   id_or_name: string? // 可选，id或名称
}
response:{
    "total": int,//总数
    "banners":[
        {
            id,name,type,cover_url,link_url,status,from_time,to_time
        }
    ]
}
```

### GET /explore/activities/{type}
**返回活动列表**
```
不校验token
type: all/active/inactive，App固定使用active
request:{
   page_no: int, //页号
   page_size: int=20 //每页数量，默认20
   from_time: string? // 可选，格式为"YYYY-MM-DD 00:00:00"
   to_time: string? // 可选，格式为"YYYY-MM-DD 23:59:59"
   id_or_name: string? // 可选，活动id或活动名称
   sub_work_count: int=0 // 可选，默认0；携带多少个二级的works
}
response:{
    "total": int,//总数
    "activities":[
        {
            id,name,icon,description,status,sort,from_time,to_time,
            works: [{work}]
        }
    ]
}

```

### GET /explore/activities/{activity_id}/works
**返回活动下包含或不包含的作品列表**
```
不校验token
request:{
   page_no: int, //页号
   page_size: int=20 //每页数量，默认20
   type: include/exclude // include表示包含活动下的作品，exclude表示不包含活动下的作品   
}
response:{
    "total": int,//总数    
    "activity":{ //  page_no=1时返回
        id,name,icon,description,status,sort,from_time,to_time
    }
    "works":[
        {
            id, name,type,status, avatar, favorites, visitors, description, additional
        }
    ]
}
```

## 活动(管理端专用)

### POST /explore/activities
**创建活动**
```
需要API_KEY
request:{
   id,name,description,status,sort,from_time,to_time
   icon: ?
}
response:{
    id: int
}
```

### PATCH /explore/activities/{activity_id}
**修改活动**
```
需要API_KEY
request:{
   id?,name?,description?,status?,sort?,from_time?,to_time?
   icon: ?
}
response:无
```

### POST /explore/activities/{activity_id}/works
**添加活动作品**
```
需要API_KEY
request:{
   "works": [work_id,...]
}
response:无
```

### DELETE /explore/activities/{activity_id}/works
**移除活动作品**
```
需要API_KEY
request:{
   "works": [work_id,...]
}
response:无
```

### POST /explore/activities/{activity_id}/top/{work_id}
**活动作品置顶**
```
需要API_KEY
request:无
response:无
```

### POST /explore/activities/{activity_id}/bottom/{work_id}
**活动作品置底**
```
需要API_KEY
request:无
response:无
```


## 横幅(管理端专用)

### POST /explore/banners
**创建横幅**
```
需要API_KEY
request:{
   name,type,status,sort?,from_time,to_time
   cover: ?,
   link_url: string //可选
   activity_id: int? // 可选。活动id
}
response:{
    id: int
}
```

### PATCH /explore/banners/{id}
**修改横幅**
```
需要API_KEY
request:{
   name?,type?,link_url?,status?,sort?,from_time?,to_time?
   cover: ?
}
response:无
```

## 聊天消息离线RAG处理

### GET /conversations/rag/query?count=100
```
无需token，header可加APIKey
count不设置，则默认查询100条message
request: 无
response:{
    "taskid": "xxxx",
    "data": [
        {
            "userid": "{userID}-{workID}",
            "content": [
                "你好",
                "爱吃西红柿"
            ],
        },
        {
            "userid": "{userID}-{workID}",
            "content": [
                "你好",
                "爱吃西红柿"
            ]
        }
    ]
}
处理：
1、rag_message_relation表按id升序，每次取10条rag_task_id=="" && status=="" 的记录,如果没有，则取task_id 不为空，且created_at > 1分钟的（之前的处理超时，再次处理）
- 以userid为单位，>=10条；或者最后一条与当前时间间隔10分钟以上，用户停留挺长时间没聊天了
2、用户聊天SendMessage时，同时向rag_message_relation表写入一条记录。rag模型取走，且处理成功后，则根据rag_task_id进行删除。

```

### POST /conversations/rag/result

```
无需token，header可加APIKey
request:{
    "taskid": "12345566778",    
    "message": "success"|"failure”
}
response:{}
```

## 邀请

## 1. 客户端接口

### POST /api/invite/apply
**申请邀请码**
```json
Request: {
    "asset_type": "xxx", // 必填，如 video_call_duration
    "email": "string",      // 邮箱地址，必填
    "purpose": "string?"    // 申请目的，可选
}
Response: 无
```

### GET /api/invite
**查看我的邀请申请**
```json
Response: {
    "code": 200,
    "data": {
        "invites": [{
            "id": 1,
            "email": "user@example.com",
            "purpose": "体验AI功能",
            "status": "pending",        // pending/approved/declined
            "create_time": "2006-01-02 15:04:05",  // 创建时间
            "approve_time": "2006-01-02 15:04:05", // 审批时间，可为null
        }]
    }
}
```

### GET /api/user/assets
**查看我的资产**
```json
Response: {
    "code": 200,
    "data": {
        "assets": [{
            "asset_type": "chat_duration",
            "total_amount": 180,
            "used_amount": 60,
            "available_amount": 120
        }, {
            "asset_type": "premium_days",
            "total_amount": 30,
            "used_amount": 10,
            "available_amount": 20
        }]
    }
}
```

### POST /api/user/assets/consume
**消费资产**
**暂时将此接口的功能移动到 发送消息**

request:
```json
{
    "asset_type": "video_call_duration", // 资产类型
    "consume_amount": 10,               // 消费数量
    "detail": {}                        // 详细信息
}
```
response:
```json
{
    "success": true,                    // 消费是否成功
    "remaining_amount": 20              // 剩余数量
}
```

### post /api/invite/use 
**使用邀请码**
request:
{
    "asset_type": "xxx", // 必填，如 video_call_duration
    "invite_code": "xxx" // 必填
}
response:
{
    "reward":{
        "type": "xxx",
        "value": 10,
        "description": "xxx"
    }
}

错误码：
- 400, invalid_invite_code // 邀请码无效
- 400, invite_code_already_used // 邀请码已经被使用

## 2. 管理端接口

### GET /api/manage/invite/applies
**邀请码申请列表**
```json
Request: {
    "status": "string?",        // "all", "pending", "approved", "declined"
    "page": 1,                  // 页码，默认1
    "page_size": 20,            // 每页数量，默认20
    "email": "string?",         // 按邮箱筛选
    "start_time": "int?",       // 开始时间（UTC时间戳）
    "end_time": "int?"          // 结束时间（UTC时间戳）
}
Response: {
    "code": 200,
    "data": {
        "list": [{
            "id": 1,
            "user_id": "user123",
            "email": "user@example.com",
            "purpose": "体验AI功能",
            "status": "pending",
            "create_time": "2006-01-02 15:04:05",
            "approve_time": "2006-01-02 15:04:05",
            "used": false,
            "used_time": null,
            "used_by": null
        }],
        "total": 100
    }
}
```

### POST /api/manage/invite/approve
**批准邀请码申请**

向用户邮箱发送邀请码

```json
Request: {
    "ids": [1, 2, 3]           // 申请ID列表
}
Response: 无
```

### POST /api/manage/invite/decline
**拒绝邀请码申请**
```json
Request: {
    "ids": [1, 2, 3],           // 申请ID列表
    "reason": "string?"         // 拒绝原因，可选
}
Response: 无
```

# 后台任务
## publish_story_consumer
轮询publish_story类型的任务，先保存整个output到publish_task_output字段中，然后根据将key值进行进一步处理