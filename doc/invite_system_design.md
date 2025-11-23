# 邀请系统完整设计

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

## 4. 数据库设计

[invtite_system.sql](./doc/sql/invite_system.sql)

## 5. 系统配置与规则

### 5.1 邀请码生成规则
- 长度：6-8位
- 字符集：大写字母和数字（排除0、O、I、1等易混淆字符）
- 唯一性：确保全局唯一

### 5.2 奖励类型
- `chat_duration`: 对话时长（分钟）
- 预留扩展：`premium_days`（会员天数）、`credits`（积分）等

### 5.3  邮件模板
- 申请确认邮件
- 审批通过邮件（包含邀请码）

## 6. 业务流程

### 6.1 申请流程
1. 用户提交邀请码申请
2. 系统记录申请信息
3. 管理员审核申请
4. 审核通过：生成邀请码，发送邮件

### 6.2 使用流程
1. 用户输入邀请码
2. 系统验证邀请码有效性
3. 创建用户奖励记录
4. 返回奖励信息

### 6.3 奖励消费流程
1. 用户使用需要消耗奖励的功能
2. 系统检查用户可用奖励
3. 扣除相应数值，记录使用日志
4. 更新奖励状态

## 其它说明

- 验证邀请码，未限时谁调用。A申请的邀请码，B也可以使用。


TODO

配置奖励