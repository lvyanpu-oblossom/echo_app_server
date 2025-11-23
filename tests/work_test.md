# work

## 推荐
curl -X GET "http://localhost:8888/api/recommend/works/all?count=3" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhcHAiOiJ3cml0ZXIiLCJleHAiOjM1NTMyODA0MjYsImlhdCI6MTc1MzI4MDQyNiwibmFtZSI6IuS9nOWutl9BSGpKZXgiLCJzdWIiOiIxOTQ2MDQ2MTY5NDQ0NTE5OTM2In0.CczC1e6o1ZP2R0Pm5_P9FSRHhJ32lCjPdvgO0J003bo"
--------------------------------
响应体:
{
  "data": {
    "works": [
      {
        "additional": {
          "background": "",
          "greeting_content": "嘶——卑微的人类，胆敢冒犯我，今天就是你的死期！",
          "origin_author_name": "作家_eOi5e4",
          "portrait": ""
        },
        "avatar": "",
        "created_at": 1753150080,
        "description": "水桶粗细，赤红色，蛇鳞泛着金属光泽，头顶长着两只肉瘤，像是即将成型的犄角",
        "favorites": 0,
        "id": 6,
        "name": "赤蟒",
        "type": "character",
        "updated_at": 1753485448,
        "visitors": 0
      },
      {
        "additional": {
          "background": "https://example.com/character_background.jpg",
          "greeting_content": "哟，找我有什么事？别跟我扯什么大道理，我听不懂。有货要吗？没钱就滚蛋。",
          "origin_author_name": "AI助手",
          "portrait": "https://example.com/character_portrait.jpg"
        },
        "avatar": "https://zhizhi-public.oss-cn-beijing.aliyuncs.com/0718-360.jpg",
        "created_at": 1753140330,
        "description": "12岁少年模样，手臂以一种非人类的角度反折在身后。12岁少年模样，手臂以一种非人类的角度反折在身后。12岁少年模样，手臂以一种非人类的角度反折在身后。",
        "favorites": 0,
        "id": 2,
        "name": "汪夕故事",
        "type": "character",
        "updated_at": 1753485339,
        "visitors": 0
      },
      {
        "additional": {
          "background": "",
          "greeting_content": "喂，你是谁？怎么会出现在这里？看你的样子，是遇到什么麻烦了吧？",
          "origin_author_name": "作家_eOi5e4",
          "portrait": ""
        },
        "avatar": "",
        "created_at": 1753164148,
        "description": "",
        "favorites": 0,
        "id": 9,
        "name": "猎户",
        "type": "character",
        "updated_at": 1753485448,
        "visitors": 0
      }
    ]
  }
}
--------------------------------
curl -X GET "http://localhost:8888/api/recommend/works/story?count=3" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhcHAiOiJ3cml0ZXIiLCJleHAiOjM1NTMyODA0MjYsImlhdCI6MTc1MzI4MDQyNiwibmFtZSI6IuS9nOWutl9BSGpKZXgiLCJzdWIiOiIxOTQ2MDQ2MTY5NDQ0NTE5OTM2In0.CczC1e6o1ZP2R0Pm5_P9FSRHhJ32lCjPdvgO0J003bo"
--------------------------------
响应体:
{
  "data": {
    "works": [
      {
        "additional": {
          "origin_author_name": "AI助手",
          "tags": [
            "科幻",
            "冒险",
            "爱情"
          ]
        },
        "avatar": "https://zhizhi-media.oss-cn-beijing.aliyuncs.com/20250718/story_cover/a7629b2ebbe846dbafea6bc71d408d6a.png",
        "created_at": 1753140330,
        "description": "这是一个关于未来世界的故事",
        "favorites": 1,
        "id": 1,
        "name": "测试科幻故事测试科幻故事测试科幻故事测试科幻故事测试科幻故事测试科幻故事测试科幻故事测试科幻故事测试科幻故事测试科幻故事测试科幻故事测试科幻故事测试科幻故事测试科幻故事",
        "type": "story",
        "updated_at": 1753485339,
        "visitors": 0
      },
      {
        "additional": {
          "origin_author_name": "作家_eOi5e4",
          "tags": [
            "男频",
            "玄幻"
          ]
        },
        "avatar": "https://test-console-appbase.oss-cn-beijing.aliyuncs.com/writer/zhizhi_publish/00000.jpg",
        "created_at": 1753150080,
        "description": "\n黑松岭的风，裹挟着腐叶的腥气。我跌跌撞撞，分不清方向。商队早已不见踪影。只有身后，那腥红的蛇信，如跗骨之蛆。\n赤蟒！它来了！\n竹简！石屋！记忆如潮水般涌来。那夜，闪电撕裂夜空，古老的石屋凭空出现。我鬼使神差地走了进去，触摸了那卷竹简。脑海中，无数陌生的文字涌现。\n“引气……入体……”\n来不及多想。赤蟒已经近在咫尺。腥风扑面。绝望之际，我按照竹简上的方法，尝试着调动体内的气息。\n“嘶！”\n赤蟒痛苦地嘶鸣。它的鳞片，竟然开始脱落！我成功了？\n逃！必须逃！\n我踉跄着跑进密林深处。然而，更可怕的东西，在等着我。\n“桀桀……”\n刺耳的怪笑，从四面八方传来。山魈！它们围了上来。\n绝望再次涌上心头。\n“小子，别怕！跟我来！”一个猎户模样的人，拉着我躲进了一座破败的山神庙。\n“没用的！它们会找到我们的！”猎户绝望地看着庙外，越来越多的山魈。\n突然，我摸到了胸前冰冷的玄铁令牌。令牌上的纹路，和石屋里的图案，一模一样！\n“这是……”猎户瞪大了眼睛，声音颤抖，“护城大阵的……星图？！”\n他猛地抓住我的手：“快！激活它！也许……我们还有一线生机！”\n我按照记忆中的方式，将令牌按在地面。一道光芒，瞬间亮起。星图浮现。\n山神庙剧烈震动。\n“轰！”\n一道光柱冲天而起。山魈们发出痛苦的哀嚎，纷纷退散。\n赤蟒也停下了脚步，猩红的眼睛里，充满了恐惧。\n我们得救了？\n不！\n赤蟒头顶，那个丑陋的肉瘤，突然裂开。一对犄角，缓缓探出——\n它，在进化！\n猎户的脸色，瞬间变得惨白：“糟了！这畜生……要成精了！”\n他喃喃自语：“青阳城……要变天了……”\n我紧紧握着玄铁令牌，心中的疑问，却越来越多。石屋，竹简，令牌……这一切，究竟意味着什么？\n还有猎户口中的“青阳城”……\n那座城，真的能给我们带来希望吗——\n还是说，更大的阴谋，正在那里等着我们……\n'''",
        "favorites": 0,
        "id": 3,
        "name": "青石纪元故事",
        "type": "story",
        "updated_at": 1753485339,
        "visitors": 0
      },
      {
        "additional": {
          "origin_author_name": "作家_eOi5e4",
          "tags": [
            "男频",
            "玄幻"
          ]
        },
        "avatar": "https://test-console-appbase.oss-cn-beijing.aliyuncs.com/writer/zhizhi_publish/0.jpg",
        "created_at": 1753165149,
        "description": "'''\n黑松岭的风，裹挟着腐叶的腥气。我跌跌撞撞，分不清方向。商队早已不见踪影。只有身后，那腥红的蛇信，如跗骨之蛆。\n赤蟒！它来了！\n竹简！石屋！记忆如潮水般涌来。那夜，闪电撕裂夜空，古老的石屋凭空出现。我鬼使神差地走了进去，触摸了那卷竹简。脑海中，无数陌生的文字涌现。\n“引气……入体……”\n来不及多想。赤蟒已经近在咫尺。腥风扑面。绝望之际，我按照竹简上的方法，尝试着调动体内的气息。\n“嘶！”\n赤蟒痛苦地嘶鸣。它的鳞片，竟然开始脱落！我成功了？\n逃！必须逃！\n我踉跄着跑进密林深处。然而，更可怕的东西，在等着我。\n“桀桀……”\n刺耳的怪笑，从四面八方传来。山魈！它们围了上来。\n绝望再次涌上心头。\n“小子，别怕！跟我来！”一个猎户模样的人，拉着我躲进了一座破败的山神庙。\n“没用的！它们会找到我们的！”猎户绝望地看着庙外，越来越多的山魈。\n突然，我摸到了胸前冰冷的玄铁令牌。令牌上的纹路，和石屋里的图案，一模一样！\n“这是……”猎户瞪大了眼睛，声音颤抖，“护城大阵的……星图？！”\n他猛地抓住我的手：“快！激活它！也许……我们还有一线生机！”\n我按照记忆中的方式，将令牌按在地面。一道光芒，瞬间亮起。星图浮现。\n山神庙剧烈震动。\n“轰！”\n一道光柱冲天而起。山魈们发出痛苦的哀嚎，纷纷退散。\n赤蟒也停下了脚步，猩红的眼睛里，充满了恐惧。\n我们得救了？\n不！\n赤蟒头顶，那个丑陋的肉瘤，突然裂开。一对犄角，缓缓探出——\n它，在进化！\n猎户的脸色，瞬间变得惨白：“糟了！这畜生……要成精了！”\n他喃喃自语：“青阳城……要变天了……”\n我紧紧握着玄铁令牌，心中的疑问，却越来越多。石屋，竹简，令牌……这一切，究竟意味着什么？\n还有猎户口中的“青阳城”……\n那座城，真的能给我们带来希望吗——\n还是说，更大的阴谋，正在那里等着我们……\n'''",
        "favorites": 2,
        "id": 11,
        "name": "青石纪元",
        "type": "story",
        "updated_at": 1753485448,
        "visitors": 0
      }
    ]
  }
}
--------------------------------
curl -X GET "http://localhost:8888/api/recommend/works/story?count=1" -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhcHAiOiJ3cml0ZXIiLCJleHAiOjM1NTMyODA0MjYsImlhdCI6MTc1MzI4MDQyNiwibmFtZSI6IuS9nOWutl9BSGpKZXgiLCJzdWIiOiIxOTQ2MDQ2MTY5NDQ0NTE5OTM2In0.CczC1e6o1ZP2R0Pm5_P9FSRHhJ32lCjPdvgO0J003bo"
--------------------------------
响应体:
{
  "data": {
    "works": [
      {
        "additional": {
          "origin_author_name": "作家_eOi5e4",
          "tags": [
            "男频",
            "玄幻"
          ]
        },
        "avatar": "https://test-console-appbase.oss-cn-beijing.aliyuncs.com/writer/zhizhi_publish/0.jpg",
        "created_at": 1753164148,
        "description": "'''\n黑松岭的风，裹挟着腐叶的腥气。我跌跌撞撞，分不清方向。商队早已不见踪影。只有身后，那腥红的蛇信，如跗骨之蛆。\n赤蟒！它来了！\n竹简！石屋！记忆如潮水般涌来。那夜，闪电撕裂夜空，古老的石屋凭空出现。我鬼使神差地走了进去，触摸了那卷竹简。脑海中，无数陌生的文字涌现。\n“引气……入体……”\n来不及多想。赤蟒已经近在咫尺。腥风扑面。绝望之际，我按照竹简上的方法，尝试着调动体内的气息。\n“嘶！”\n赤蟒痛苦地嘶鸣。它的鳞片，竟然开始脱落！我成功了？\n逃！必须逃！\n我踉跄着跑进密林深处。然而，更可怕的东西，在等着我。\n“桀桀……”\n刺耳的怪笑，从四面八方传来。山魈！它们围了上来。\n绝望再次涌上心头。\n“小子，别怕！跟我来！”一个猎户模样的人，拉着我躲进了一座破败的山神庙。\n“没用的！它们会找到我们的！”猎户绝望地看着庙外，越来越多的山魈。\n突然，我摸到了胸前冰冷的玄铁令牌。令牌上的纹路，和石屋里的图案，一模一样！\n“这是……”猎户瞪大了眼睛，声音颤抖，“护城大阵的……星图？！”\n他猛地抓住我的手：“快！激活它！也许……我们还有一线生机！”\n我按照记忆中的方式，将令牌按在地面。一道光芒，瞬间亮起。星图浮现。\n山神庙剧烈震动。\n“轰！”\n一道光柱冲天而起。山魈们发出痛苦的哀嚎，纷纷退散。\n赤蟒也停下了脚步，猩红的眼睛里，充满了恐惧。\n我们得救了？\n不！\n赤蟒头顶，那个丑陋的肉瘤，突然裂开。一对犄角，缓缓探出——\n它，在进化！\n猎户的脸色，瞬间变得惨白：“糟了！这畜生……要成精了！”\n他喃喃自语：“青阳城……要变天了……”\n我紧紧握着玄铁令牌，心中的疑问，却越来越多。石屋，竹简，令牌……这一切，究竟意味着什么？\n还有猎户口中的“青阳城”……\n那座城，真的能给我们带来希望吗——\n还是说，更大的阴谋，正在那里等着我们……\n'''",
        "favorites": 2,
        "id": 7,
        "name": "青石纪元故事",
        "type": "story",
        "updated_at": 1753485448,
        "visitors": 0
      }
    ]
  }
}
--------------------------------