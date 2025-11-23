

## 创建群组会话
## POST /api/conversations/create
request:
{
  "work_id": int,          // 作品ID，必填
  "persona_id": int,       // 人设ID，可选
  "game_id": int           // 游戏ID，可选
  "agents" : []int64,      // 参与会话的智能体ID列表，可选
}
response:
{
  "group_id": int          // 创建的会话群组ID，成功时返回
}

示例json数据
request:
{
  "work_id": 100,         
  "persona_id": 975,      
  "game_id": 1,           
  "agents" : [1266,1332]    
}
response:
{
    "data": {
        "group_id": 862
    }
}



## 删除群组会话
## DELETE /api/conversations/delete/:group_id
request:
{
    "group_id": int,     //会话组ID,必填
}
response:{
}


## 更新群组会话
## patch /api/conversations/update/:group_id
request:
{
    "group_id"  int,     // 会话组ID,必填
    "user_id"  string,     // 用户ID,可选
    "work_id"  int,        // 作品ID,可选
    "persona_id"  int,     // 人设ID,可选
    "game_id"  int,        // 游戏ID,可选
    "type"  int,           // 会话类型,可选
    "last_message_id"  int, // 最后一条消息ID,可选
    "unread"  int,         // 未读消息数,可选
     
}
response:{
}

示例json数据
request:
{
  "user_id":"19258546285468",
  "work_id": 200000,         
  "persona_id": 1585,      
  "game_id": 1,           
  "agents" : [1266,1332,589]    ,
  "type":"狼人杀",
  "last_message_id":22,
  "Unread":1
}



## 获取会话列表
## POST /api/conversations/list
request:
{
    "user_id"  string,     // 用户ID,可选 
    "work_id"  int,        // 作品ID,可选   
    "persona_id"  int,     // 人设ID,可选
    "game_id"  int,        // 游戏ID,可选
    "page_no"  int,           // 会话类型,可选
    "page_size"  int,        // 分页大小,可选
   
}
response:{
    "total": int,        //状态码,200表示成功
    "list": [

        "id": int64,
        "user_id": string,
        "work_id": int64,
        "persona_id": int64,
        "game_id": int64,
        "type": string,
        "last_message_id": int64,
        "created_at": string,
        "updated_at": string,
        "unread": int,
    ],  
}

示例json数据
response：
{
    "data": {
        "total": 1,
        "list": [
            {
                "id": 862,
                "user_id": "wangyong",
                "work_id": 200000,
                "persona_id": 1585,
                "game_id": 1,
                "type": "狼人杀",
                "last_message_id": 0,
                "created_at": "2025-10-29 17:24:31",
                "updated_at": "2025-10-29 17:50:57",
                "unread": 0
            }
        ]
    }
}