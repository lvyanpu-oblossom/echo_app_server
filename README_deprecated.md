

## 创建作品
~~### POST /works~~
**创建作品**
request:
{
    "name": "作品名称",
    "avatar": "头像链接",
    "additional": "附加信息",
    "detail": "作品详情",
    "detail2": "作品详情2",
    "detail3": "作品详情3",
    "extra": "额外信息"
}
response:{
    "work_id": 作品ID
}

~~### PATCH /works/{work_id}~~
**修改本人作品**
request:
{
    "name": "作品名称",
    "avatar": "头像链接",
    "additional": "附加信息",
    "detail": "作品详情",
    "detail2": "作品详情2",
    "detail3": "作品详情3",
}
处理：只能修改自己的作品，否则返回400(cannot_operate_others)

~~### DELETE /works/{work_id}~~
**删除作品**
处理：只能删除自己的作品，否则返回400(cannot_operate_others)

~~### GET /works/me/{type}~~
**查询本人创作的某类型作品列表**
满足status==3&&is_deleted==0条件的
按created_at降序排列
只返回基础字段
基础字段包括：id, name, avatar, additional, created_at,updated_at
request:
{
    "draft": bool?=false, // 可选，默认为False,只查询status为3的作品; true表示查询status不为3的作品(即status为0,1,2的作品)
    "need_total": bool?=false, // 可选，默认为False
    "count": int?=20, // 可选，默认为20
    "from": any? //无表示从头开始。值为前一次查询结果中的next属性的值
}
response:
{
    "works": [
        {
            id, name, avatar, favorites, visitors, created_at,updated_at,
        }
    ],
    "total": int? //need_total为True时返回
    "next": any? //无表示无下一页
}
分页方式：works_id?, created_at?


## 创建小说

~~### POST /stories/outline/generate~~
**生成大纲**
request
{
    "title": "故事标题",
    "perspective": "第一人称",
    "tags": ["标签1", "标签2"],
    "demand": "故事简介"
}
response
{
    "outline": "故事大纲",
    // 模型端成功生成后，将生成结果存入ai_content表，并给客户端返回ai_content表ID
    "ai_content_id": ai_content表ID
}
说明：流式返回
处理：生成结果存入ai_content表，类型story_outline，并返回ai_content_id

~~### POST /stories/chapter_outline/generate~~
**生成章纲**
request:
{
    "outline": string,
}
response: 
{
    "chapter_outline": "章纲", //md文本
    // 模型端成功生成后，将生成结果存入ai_content表，并给客户端返回ai_content表ID
    "ai_content_id": ai_content表ID
}
说明：流式返回
处理：生成结果存入ai_content表，类型story_chapter_outline，并返回ai_content_id

~~### POST /stories/generate~~
**生成小说**
request:
{
    ”input": {
        "work_id": 作品ID,
    }
}
处理：创建create_story任务,将input参数直接传入


~~### POST /stories/ai_content/{ai_content_id}/like~~
**AI内容点赞**
request:
{
    "like_status": int // 0: 无; 1: 点赞; -1: 点踩
}


# 模型接口

## 短篇小说
pub_url:    http://123.57.68.115:7002
模型返回示例：

    {
        "id": "chatcmpl-6649e1a8ba89401b86651dd13ae9d175",
        "choices": 
        [
            {
                "delta": 
                {
                    "content": "#",
                    "function_call": null,
                    "refusal": null,
                    "role": null,
                    "tool_calls": null
                },
                "finish_reason": null,
                "index": 0,
                "logprobs": null
            }
        ],
        "created": 1751773503,
        "model": "gemini",
        "object": "chat.completion.chunk",
        "service_tier": null,
        "system_fingerprint": null,
        "usage": null
    }

### 生成大纲
POST {pub_url}/api/gen_outlines
request
{
    "tags": ["标签1", "标签2"],
    "perspective": "first" //'first'/'third' 第一人称/第三人称,
    "custom_demand": string,
    "stream":	bool //默认流式
}
response:
{
    Choices []struct {
        Delta struct {
            Content string `json:"content"` // 模型生成的内容
        } `json:"delta"`
        FinishReason string `json:"finish_reason"`
    } `json:"choices"`
    Model   string                 `json:"model"`
    Created int64                  `json:"created"`
    Usage   map[string]interface{} `json:"usage"`
}

### 生成章纲
POST {pub_url}/api/gen_detail_outlines
request:
{
    "outline": string,
    "stream":	bool //默认流式
}
response:
md格式
{
    Choices []struct {
        Delta struct {
            Content string `json:"content"` // 模型生成的内容
        } `json:"delta"`
        FinishReason string `json:"finish_reason"`
    } `json:"choices"`
    Model   string                 `json:"model"`
    Created int64                  `json:"created"`
    Usage   map[string]interface{} `json:"usage"`
}
