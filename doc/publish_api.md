### POST /publish/story
**发布小说**
```
request:
{
    "name": string, //作品名称
    "author_id": int?, //发布用户ID
    "origin_author_name": string?, //原著作者
    "chapters": [
        {
            "title": string,
            "content": string,
        }
    ],
    "tags": [string],
    "cover": string?,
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
        "character_avatar":{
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
        }
    }
}
response:{
    "work_id": int
}

1. 处理流程
1.1 调用函数 createWork，参数 request，返回 workID
1.2 调用函数 createCharacter, 参数 request，workID

2. 函数 createWork，参数 request.
2.1 works表中添加一条记录，各字段对应的值为：
    name: request.name,
    author_id: request.author_id，
    type: "story"
    avatar: request.cover??request.task_output.story_cover.port2rait,
    description: request.story_foreword.foreword.cn,
    additional：{
        "origin_author_name": request.origin_author_name,
        "tags": request.tags??[request.story_extraction.novel_type]
    }
    detail：{
        "foreword": request.story_foreword.foreword.cn
    }
    detail2：{}
    detail3：{"chapters": request.chapters}
    extra: {"task_output": request.task_output}
2.2 保存works表，返回workID

3. 函数 createCharacters, 参数request，workID
3.1 将多个人物信息添加到works表
for(character in request.task_output.story_extraction.character_settings): // 遍历小说中的角色
    works表中新增一条记录：
    name: character.name,
    author_id: request.author_id，
    parent_work_id: {workID}, 
    type: "character"
    avatar: request.character_avatar.characters[character].avatar,
    description: character.stages[0].appearances,
    additional：{
        "origin_author_name": request.origin_author_name,
        "portrait": request.character_avatar.characters[character].portrait,
        "background": request.character_avatar.characters[character].background,
        "greeting_content": character.stages[0].greeting_content,
    }
    detail：{}
    detail2：{} 
    detail3：{}
    extra: {"task_output": character}
    
    保存works表
```

4. 函数 GetNested 动态获取多层map[string]interface{}的值，失败时返回自定义错误
```
func GetNested(data map[string]interface{}, path string) (interface{}, error) {
	keys := strings.Split(path, ".")
	current := interface{}(data)
	for _, key := range keys {
		m, ok := current.(map[string]interface{})
		if !ok {
			return nil, config.NewCodeError(config.ErrorParameterInvalid.Code, config.ErrorParameterInvalid.Message+": path="+path)
		}
		current, ok = m[key]
		if !ok {
			return nil, config.NewCodeError(config.ErrorParameterInvalid.Code, config.ErrorParameterInvalid.Message+": path="+path)
		}
	}
	return current, nil
}
```