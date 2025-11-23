
# 发布作品(管理端用)

## POST /publish/story
**上架小说**
```
request:
{
    "work_id": int?, //作品ID，可选，若非空，则更新作品
    "name": string, //作品名称
    "author_id": string?, //发布用户ID
    "origin_author_name": string?, //原著作者
    "chapters": [
        {
            "title": string,
            "content": string,
        }
    ],
    "tags": [string],
    "cover": string?,
    "recommend_status": int?, //推荐状态 默认0不推荐，1为推荐
    "task_output": {
        "story_extraction":{
            "novel_type": "科幻",
            "world_settings": {...},
            "character_settings": [{
                "name": "汪夕",
                "role": "主角/配角/男主/女主等",
                "stages": [{
					"section": "黑市少年",
					"name": "汪夕",
					"gender": "男",
					"age": "儿童",
					"species": "人类",
					"occupation_identity": "黑市非法脑机产品贩卖者",
					"appearances": "12岁少年模样，手臂以一种非人类的角度反折在身后",
					"attire": "藏蓝色衬衣，棕色长裤，衣服上面有黑色的液体痕迹",
					"vocal_timbre": "叛逆少年音",
					"personality_tags": "渴望家庭和正常生活，依赖脑机LSD",
					"backgrounds": "自幼被范任伦控制，在黑市贩卖非法脑机产品，没有父母和亲戚，唯一的精神寄托是脑机LSD和洛城中学门口的女孩。",
					"language_style": "语气冲动，叛逆，对成人世界充满不信任，用词直接。",
					"greeting_content": "哟，找我有什么事？别跟我扯什么大道理，我听不懂。有货要吗？没钱就滚蛋。",
				}, ...],
            }, ...]
        },
        "story_foreword":{
            "foreword":{
               "cn":"中文前言内容",
               "en":"English foreword content"
            }
        },
        "story_cover": {
            "portrait":string // 封面图片的url 200x268
        },
        "character_avatars":{
            "characters": {
                "角色名字": {
                    "avatar":string // 封面图片的url 180x180
                    "portrait":string // 封面图片的url 200x268
                    "background":string // 背景图片的url 720x1280
                }
            }
        },
        "character_timbre":{
            "timbres": {
                "角色名字":{
                    "matched_voice": {
                        "user": "woman_151",
                        "gender": "female"
                    },
                    "matched_attributes": {
                        "gender": "female",
                        "age": "Child",
                        "personality": "Cheerful and lively"
                    }
                },
            }
        },
        "character_prompt":{
            "characters": {
            "角色名字": {
                    "prompt":string // 角色提示词
                }
            }
        },
        "multi_voices": {
            "chapters": [{
                "chapter": "0",
                "story_id": "2279",
                "paragraphs": [{
                    "audio": {
                        "user": null,
                        "gender": null
                    },
                    "index": 0,
                    "gender": null,
                    "speaker": "NOVEL_MONOLOGUE",
                    "duration_ms": 5828,
                    "cleaned_text": "林野的指尖刚触到石壁，整座山仿佛活了过来。​",
                    "audio_filename": "./download_immer/2279/0/0_0_immersion.mp3",
                    "speaker_normal": "NOVEL_MONOLOGUE",
                    "cleaned_text_no_tags": "林野的指尖刚触到石壁，整座山仿佛活了过来。​"
                }],
                "chapter_audio_filename": "/multi_voices/7a11189b451f4a76b971782d0924da46.mp3"
            }]
        }
    }
}
response:{
    "work_id": int
    "character_ids": {
        "角色名字": int, // 角色的work_id
    }
}
处理：
1) works表中添加记录，各字段对应的值为：
    name: request.name,
    author_id: request.author_id，
    type: "story"
    avatar: request.cover??request.task_output.story_cover.portrait,
    description: request.task_output.story_foreword.foreword.cn,
    additional：{
        "origin_author_name": request.origin_author_name,
        "tags": request.tags??[request.task_output.story_extraction.novel_type]
        "recommend_video": request.task_output.story_foreword_video.video,
    }
    detail：{
        "foreword": request.task_output.story_foreword.foreword.cn
    }
    detail2： 
    detail3：{
        "chapters": request.chapters,
        "voices": {
            "chapters": request.task_output.multi_voices.chapters[
                {
                    "paragraphs": [{
                        "duration_ms": duration_ms,
                        "content": cleaned_text_no_tags,
                    }],
                    "audio_url": chapter_audio_filename
                }
            ]        
        }
    }
    extra: {
        "task_output": request.task_output
    }
    recommend_status: request.recommend_status
2) 将人物信息添加到works表
for(character in request.task_output.story_extraction.character_settings) // 遍历小说中的角色
    name: character.name,
    author_id: request.author_id，
    parent_work_id: int, // 所属的父作品ID，即上一步产生的小说ID
    type: "character"
    avatar: request.task_output.character_avatar.characters[character].avatar,
    description: character.stages[0].backgrounds,
    additional：{
        "origin_author_name": request.origin_author_name,
        "portrait": request.task_output.character_avatar.characters[character].portrait,
        "background": request.task_output.character_avatar.characters[character].background,
        "gender": character.stages[0].gender=="男"?1:"女"?2:0,
        "greeting_content": character.stages[0].greeting_content,
        "timbre": request.task_output.character_timbre.timbres[character].matched_voice.user,
    }
    detail：{
    }
    detail2： 
    detail3：{        
    }
    extra: {
        "task_output": character
    }
更新作品时，先直接更新作品字段，然后遍历原有的角色，按角色名称找到新的角色，找到的直接更新，找不到的删除(is_deleted=1)，最后再提交上新出现的角色。
```

## POST /publish/character
**上架角色**
```
request:
{
    "work_id": int?, //作品ID，可选，若非空，则更新作品
    "name": string?, //作品名称
    "author_id": string?, //发布用户ID
    "origin_author_name": string?, //原著作者
    "tags": [string]?,
    "recommend_status": int?, //推荐状态 默认0不推荐，1为推荐
    "avatar": string?, //头像的url
    "portrait": string?, //肖像的url
    "background": string?, //背景的url
    "gender": int? // 1男 2女 0未知
    "timbre": string?, //音色
    "description": string?, //描述
    "recommend_video": string?, //推荐视频的url
    "waiting_video": string?, //等待视频的url
    "greeting_content": string?, //打招呼内容   
    "greeting_replies": [string]?, //开场白回复
    "bg2replica_video": string?, //背景到智能体的变换视频url
    "replica2bg_video": string?, //智能体到背景的变换视频url
    "detail3":{
        "memory_fragments": [{
            "name": string, // 名称
            "content": string, // 内容
            "round": int,  // 轮次
        }]},
    "extra": {} // 智能体所有字段
}
response:{
    "work_id": int
}
处理：增加或修改works表中的记录
    name: reqeust.name,
    author_id: request.author_id，
    parent_work_id: 0, // 无父作品ID，即独立角色
    type: "character"
    avatar: request.avatar,
    description: request.description,
    additional：{
        "origin_author_name": request.origin_author_name,
        "portrait": request.portrait,
        "background": request.background,
        "recommend_video": request.recommend_video,
        "timbre": request.timbre,
        "gender": request.gender,
        "height": request.extra.height,
        "birthday": request.extra.birthday,
        "age": request.extra.age,
        "group": request.extra.group,
        "waiting_video": request.waiting_video,
        "classic_video": request.classic_video, //经典台词视频url
        "classic_audio": request.classic_audio, //经典台词音频url
        "classic_lines": request.extra.classic_lines, //经典台词
        "bg2replica_video": request.bg2replica_video, //背景到智能体的变换视频url
        "replica2bg_video": request.replica2bg_video, //智能体到背景的变换视频url
        "bgm": [string]
    },
    detail: {
        // 以下属性1.5版本起不再使用
        "greeting_content": request.greeting_content, // 通用开场白
        "greeting_audios": [string], // 通用开场白每段正文的音频url列表
        "greeting_replies": request.greeting_replies,
        "bgm": [string]
    }
    detail3: request.detail3
处理：
1、将request.user_agents.personas信息添加到persona表中 开场白和开场白每段正文的音频url列表放入extra字段
```

## PATCH /publish/works/{work_id}
**修改作品状态**
```
request:
{
    "recommend_status": int?, //推荐状态 默认0不推荐，1为推荐
    "is_deleted": int?, //是否删除 默认0不删除，1为删除,2为下架
}
response:{}
处理：
is_deleted设置非0时，同时将deleted_at字段设置为当前时间戳，同时将该work_id的所有子作品is_deleted为0的修改为1；
is_deleted设置为0时，同时将deleted_at字段设置为空，同时将该work_id的所有子作品is_deleted为2的修改为0；
```

## PATCH /publish/digital_man/work/{work_id}
**发布数字人**
```
request:
{
   "replica_id": string, // 数字人ID
}
response:{}
处理：
将replica_id保存到works表的addition字段中。
additional: {
    ...,
    "replica_id": request.replica_id,
}
```

## DELETE /publish/digital_man/work/{work_id}
**下架数字人**
```
request:无
response:无
处理：删除additional字段中的replica_id项
```

## POST /publish/game/turtle_soup
**上架角色**
```
request:
{
    "work_id": int?, //作品ID，可选，若非空，则更新作品
    "name": string?, //作品名称
    "cover": string?, //封面的url
    "answer": string?, //汤底
    "question": string?, //汤面
    "round": int?, // 轮次
}
response:{
    "work_id": int
}
处理：增加或修改works表中的记录
    name: reqeust.name,
    author_id: ""，
    parent_work_id: 0, // 无父作品ID，即独立角色
    type: "turtle_soup"
    avatar: reqeust.cover,
    description: request.description,
    detail: {
        "answer": string?, //汤底
        "question": string?, //汤面
        "round": int?, // 轮次
    },
    detail: {}

