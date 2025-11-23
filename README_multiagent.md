# 追问

## 触发时机：
1、距离上次推送>=10min
2、数量限制
i)单用户每日推送上限：5条
ii)单角色每日推送上限：2条
3、推送角色优先级
a)短期（3天内） 高频（消息记录>30）
b)短期（3天内）中频（3<=消息记录<=30）
c)近期（3<=h<=15）高频（消息记录>30）
d)近期（3<=h<=15）中频（3<=消息记录<=30）
e)远期（h>30天) 高频（消息记录>30）
f)其他（随机）

## 客户端接口

### POST /conversations/followup
**追问**
机器人主动跟用户说话
    
```
request: null
response: {
    "assistant_message": {
        "id": int,
        "role": string,
        "content": string,
        "created_at": timestamp,
    },
    "conversation": 同/conversations返回的数组元素
    "total_unread": int // 未读消息总数
}
```
## 模型接口
 
POST http://47.88.6.140:5000/zhizhi/followup_question_generate
**追问AI模型接口**
```

request:{
    "messages": [],// 最近多轮聊天记录
    "system_prompt": string, // 对话时的系统提示词
    "user_agents": {}, // 当前用户角色设定 从extra.user_agents中获取当前使用的用户角色设定
    "reputation": [], // 好感度信息 取extra.reputation
    "question": "" // 追问信息 取extra.question
}
response:{
    "content": string, // 追问内容
}
```

# 事件

## 触发时机
●触发限制：
○出现记忆碎片解锁时本轮不触发
○触发间隔：10轮。只要用户接受了一个【事件】，则10轮内不会触发第二次
●额外触发：
○前5轮至少触发一次
○好感度升级后第一次用户输入，必定触发
○用户输入字数连续3轮<5触发
○出现追问后，用户回复3轮内必定触发一次（extra中增加标记：is_followup）
●用户控制(暂不做)：
○主动：通过道具主动触发一个事件
○关闭：关闭随机事件触发功能
●基础触发：
○每一次用户回复后，5%概率触发一次事件

## 事件处理
○接受：用户点击接受，事件插入到聊天历史中
○拒绝：用户点击拒绝或直接输入新回复，事件被判定为拒绝，无法再次接受

## 客户端接口

### POST /conversations/works/{work_id} 
**在发送消息接口中触发事件**
```
1、若满足事件触发时机，在请求大模型返回消息流的同时，并行请求模型事件接口
2、最后在消息流结束时在more_messages里一起返回给客户端
response: {
    "more_messages":[{
        "id": int,
        "role": "system",
        "type": "multi_agent_event"
        "content": "",
        "extra":{
            "event_card_title": "酒店阳台惊魂", // 事件卡标题
            "event_card_type": "日常类"  //事件大类
            "event_card_content": "xxx",  //事件卡内容
            "character_reply":"xxx"
        }
        "created_at": timestamp,
    }]
}
3、发送call以外类型的消息时，检查前一条类型不是call的消息如果是multi_agent_event类型，若用户未处理该事件（即没有接受也没有拒绝），则将该消息标记为拒绝(即将该消息的is_deleted设置为true)
```

### POST /conversations/works/messages/{id}/accept
**事件接受**
```
id必须是multi_agent_event类型的消息id，否则返回400错误
将该事件标记为已接受, extra中增加属性is_accept并设置为true
然后增加一条role为assistant的消息，type为text，content为事件卡中的character_reply字段的值
返回新增加的这条消息
response:{
    "assistant_message": {
        "id": int,
        "role": string,
        "content": string,
        "created_at": timestamp,
    }, 
    "conversation": 同/conversations返回的数组元素
}//返回与发送消息接口的返回相同
```

### PATCH /conversations/works/messages/{id}/decline
**事件拒绝**
```
id必须是multi_agent_event类型的消息id，否则返回400错误
将该消息的is_delete设置为true
```

## 模型接口
POST http://47.88.6.140:5000/zhizhi/event_card_generate 
```
request: {    
                "name": "徐醉时",  //agent角色名
                "sex": "female"|"male"|"other", 
                "messages": [], // 最近10轮聊天记录
                "system_prompt": "", // 对话时的系统提示词
                "user_agents": {}, // 用户当前人设     
                "reputation": {}, // 好感度信息
                "relation_desc": {}, // 和用户的关系
                "tags": ["魔法师", "冒险者", "神秘"],
                "desc": "一位年轻的魔法师，拥有强大的魔法天赋",
                "prompt_type": "write"|"prompt",   //智能体创建时的模式：填写模式/自由提示词模式
                "prompt_mode": {
                  "prompt": ""
                },
                "write_mode": {
                  "type": "魔法师",
                  "personality": "聪明、勇敢、有些神秘",
                  "age": 22,
                  "appearance": "银发紫眸，身材高挑，常穿深色法袍",
                  "goal": "寻找失落的古代魔法知识",
                  "background": "出身魔法世家，从小展现出惊人的魔法天赋，为了寻找家族失传的古代魔法而踏上冒险之路",
                  "language_style": "优雅而神秘，喜欢用古老的魔法术语",
                  "worldview": "相信魔法与科技可以共存，追求知识与力量的平衡"
                }
                "user_memory": "", //用户长记忆?
                "event_list": [
                    {
                        "event_card_title": "酒店阳台惊魂", // 事件卡标题
                        "event_card_type": "日常类"  //事件大类
                        "event_card_content": "xxx",  //事件卡内容
                        "character_reply":"xxx"
                    }
                ],//历史已生成的事件列表，最多10个，从新到旧排序
}
    
response: {
    "event_card_title": "酒店阳台惊魂", // 事件卡标题
    "event_card_type": "日常类"  //事件大类
    "event_card_content": "当你们在阳台上享受亲密时刻，突然听到楼下传来一阵骚动和口哨声。低头一看，一群夜归的大学生正抬头看着你们，有人甚至举起手机对准阳台。徐醉时反应迅速，一把将你拉回室内，关上落地窗。正当你们松了口气，手机却突然收到通知——有人在校园匿名论坛发布了一段视频，虽然光线昏暗看不清脸，但阳台的位置和徐醉时标志性的红发却格外醒目。更令人担忧的是，帖子标题赫然写着：\"帆板校草与神秘男友的阳台激情\"。",  //事件卡内容
    "character_reply":"淮安...我们好像上热搜了。那群混蛋！不过别担心，看不清脸，我会处理好的。除非...你想让全校都知道我是你的？"    //角色台词
}
```




# 事件

## 触发时机
●触发限制：
○通话后最后一次消息触发记录笔记事件

## 事件处理
○成功：模型根据事件卡内容生成笔记回调笔记回调接口，回调状态为1
○失败：模型根据事件卡内容生成笔记回调笔记回调接口，回调状态为2

## 模型接口
POST http://47.88.6.140:5000/zhizhi/note_generate

request: {
  "character_info": {
    "name_agent": "角色姓名",
    "birthday_agent": "角色生日",
    "race_identity_agent": "角色种族",
    "gender_agent": "角色性别",
    "age_agent": "角色年龄",
    "tags_agent": [角色标签]，
    "introduction_agent": "角色简介"，
    "language_style_agent": "角色语言风格",
    "personality_agent": "角色性格特点",
    "background_agent": "角色背景故事"
  },
  "user_info": {
    "name": "用户面具姓名/昵称",
    "gender": "用户面具性别"，
    "introduction": "用户面具简介"
  },
  "relation_info": {
    "likability": "当前好感度和具体描述，
    "relashionship": "当前关系和具体描述"
  }，
  "other_info": {
    "call_content_records": [视频通话内容记录],
    "call_time_start": "用户视频通话开始的本地时间",
    "call_time_end": "用户视频通话结束的本地时间"
  },
  "callback_url": "消息回调地址"
}

response: {
  "code": 0,
  "message": "",
}



# 事件

## 触发时机
●触发限制：
○模型端生成事件卡后，触发笔记回调接口

## 事件处理
○成功：模型根据事件卡内容生成笔记回调笔记回调接口，回调状态为1
○失败：模型根据事件卡内容生成笔记回调笔记回调接口，回调状态为2

## 服务接口
POST {pub_url}/api/conversations/message/callback/:id

request:{

  "extra": {
    "code":1,
    "msg":"第二次成功",
    "title": "和旅人小姐的愉快通话2",
    "time": "10月20日，周一，16时",
    "location": "皇家魔法学院的植物温室",
    "note_content": "今天和旅人小姐又视频通话啦，感觉时间过得好快呀！她真的去了好多地方，讲了好多我没见过的植物，比如沙漠里的仙人掌，感觉和书里描述的完全不一样呢！还一起看了流星，希望愿望能实现呀！有点担心她要去北境雪山，希望我准备的符文能帮到她。对了，她说我的独特之处很珍贵，还说我并不孤单，呜呜呜，真的好感动！最后，我居然忘了今天的论文，真是太糟糕了！希望还来得及补救...下次一定要记得提前安排好时间呢！",
    "moment": [
      {
        "dialogue": "旅人: 听起来很美，可惜我这边看不到。能描述一下萤光花具体是什么样子的吗？野梦: （微笑着挥手）啊，旅人小姐，晚上好呀。今天学院后山的萤光花都开了，在月光下一闪一闪的，真希望你能亲眼看看呢。",
        "thought": "好想把美丽的景色分享给她，可惜魔法影像技术还不够成熟，不能完全还原真实的美丽。"
      },
      {
        "dialogue": "旅人: 不过你总是这么关心植物的感受，真的很温柔。星野梦: 你旅行过的地方真多！可以跟我讲讲沙漠里的仙人掌吗？它们和森林里的植物有什么不一样？",
        "thought": "被夸温柔了，有点害羞呢...对沙漠植物真的很好奇，想知道它们是如何在严酷的环境下生存的。"
      }
    ]
  }
}

response: {

    "data": {
        "code": 0,
        "message": "success"
    }

}