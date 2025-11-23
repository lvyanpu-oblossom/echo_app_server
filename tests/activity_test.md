# 活动接口

## create activity

curl -X POST "http://localhost:8888/api/explore/activities" -H "X-API-Key: 4eac2d2a4a2b9e878b05e3e18600b3e4" -H "Content-Type: application/json" --data '{"description":"Test activity description","from_time":"2024-01-01 00:00:00","icon":"test_icon.png","name":"Test Activity","sort":1,"status":1,"to_time":"2024-12-31 23:59:59"}'
--------------------------------
响应体:
{
  "data": {
    "id": 19
  }
}

## update activity

curl -X PATCH "http://localhost:8888/api/explore/activities/1" -H "Content-Type: application/json" -H "X-API-Key: 4eac2d2a4a2b9e878b05e3e18600b3e4" --data '{"description":"Updated test activity description","name":"Updated Test Activity","sort":2,"status":1}'
--------------------------------
响应体:

--------------------------------

## add activity works

curl -X POST "http://localhost:8888/api/explore/activities/1/works" -H "X-API-Key: 4eac2d2a4a2b9e878b05e3e18600b3e4" -H "Content-Type: application/json" --data '{"works":[6,7,8]}'
--------------------------------
响应体:

--------------------------------

## top activity work

curl -X POST "http://localhost:8888/api/explore/activities/1/top/8" -H "X-API-Key: 4eac2d2a4a2b9e878b05e3e18600b3e4"
--------------------------------
响应体:

--------------------------------

## bottom activity work

curl -X POST "http://localhost:8888/api/explore/activities/1/bottom/8" -H "X-API-Key: 4eac2d2a4a2b9e878b05e3e18600b3e4"
--------------------------------
响应体:

--------------------------------

## delete activity works

curl -X DELETE "http://localhost:8888/api/explore/activities/1/works" -H "Content-Type: application/json" -H "X-API-Key: 4eac2d2a4a2b9e878b05e3e18600b3e4" --data '{"works":[1,2]}'
--------------------------------
响应体:

--------------------------------

## get activities

curl -X GET "http://localhost:8888/api/explore/activities/all?page_no=1&page_size=10"
--------------------------------
响应体:
{
  "data": {
    "activities": [
      {
        "description": "Test activity description",
        "from_time": "2024-01-01 00:00:00",
        "icon": "test_icon.png",
        "id": 19,
        "name": "Test Activity",
        "sort": 1,
        "status": "inactive",
        "to_time": "2024-12-31 23:59:59"
      },
      {
        "description": "Test activity description",
        "from_time": "2024-01-01 00:00:00",
        "icon": "test_icon.png",
        "id": 18,
        "name": "Test Activity",
        "sort": 1,
        "status": "inactive",
        "to_time": "2024-12-31 23:59:59"
      },
      {
        "description": "Test activity description",
        "from_time": "2024-01-01 00:00:00",
        "icon": "test_icon.png",
        "id": 17,
        "name": "Test Activity",
        "sort": 1,
        "status": "inactive",
        "to_time": "2024-12-31 23:59:59"
      },
      {
        "description": "Test activity description",
        "from_time": "2024-01-01 00:00:00",
        "icon": "test_icon.png",
        "id": 16,
        "name": "Test Activity",
        "sort": 1,
        "status": "inactive",
        "to_time": "2024-12-31 23:59:59"
      },
      {
        "description": "Test activity description",
        "from_time": "2024-01-01 00:00:00",
        "icon": "test_icon.png",
        "id": 15,
        "name": "Test Activity",
        "sort": 1,
        "status": "inactive",
        "to_time": "2024-12-31 23:59:59"
      },
      {
        "description": "Test activity description",
        "from_time": "2024-01-01 00:00:00",
        "icon": "test_icon.png",
        "id": 14,
        "name": "Test Activity",
        "sort": 1,
        "status": "inactive",
        "to_time": "2024-12-31 23:59:59"
      },
      {
        "description": "Test activity description",
        "from_time": "2024-01-01 00:00:00",
        "icon": "test_icon.png",
        "id": 13,
        "name": "Test Activity",
        "sort": 1,
        "status": "inactive",
        "to_time": "2024-12-31 23:59:59"
      },
      {
        "description": "Test activity description",
        "from_time": "2024-01-01 00:00:00",
        "icon": "test_icon.png",
        "id": 12,
        "name": "Test Activity",
        "sort": 1,
        "status": "inactive",
        "to_time": "2024-12-31 23:59:59"
      },
      {
        "description": "Test activity description",
        "from_time": "2024-01-01 00:00:00",
        "icon": "test_icon.png",
        "id": 11,
        "name": "Test Activity",
        "sort": 1,
        "status": "inactive",
        "to_time": "2024-12-31 23:59:59"
      },
      {
        "description": "Test activity description",
        "from_time": "2024-01-01 00:00:00",
        "icon": "test_icon.png",
        "id": 10,
        "name": "Test Activity",
        "sort": 1,
        "status": "inactive",
        "to_time": "2024-12-31 23:59:59"
      }
    ],
    "total": 19
  }
}
--------------------------------

## get activity works

curl -X GET "http://localhost:8888/api/explore/activities/1/works?page_no=1&page_size=10"
--------------------------------
响应体:
{
  "data": {
    "total": 25,
    "works": [
      {
        "additional": "{\"timbre\": \"woman_256\", \"portrait\": \"/character_avatars/d88fab703be5402089a1da91dbf9303a.jpg\", \"background\": \"/character_avatars/9ae936607d554caeaa65808e6db425b6.png\", \"greeting_content\": \"你是谁呀？有什么事吗？年纪大了，眼神不好使，你可别见怪。\", \"origin_author_name\": \"\"}",
        "avatar": "/character_avatars/b2823a095f4f442f8547de1eeee1c4ae.jpg",
        "description": "米娜的祖母，双目失明，但对周围发生的事情非常敏感，关心米娜，但表达方式比较唠叨，虔诚的信徒。",
        "favorites": 0,
        "id": 30,
        "name": "瞎老太太",
        "status": 3,
        "type": "character",
        "visitors": 2
      },
      {
        "additional": "{\"timbre\": \"woman_256\", \"portrait\": \"/character_avatars/a7d7fc6f9cda491a94ecdba450bbbaaa.jpg\", \"background\": \"/character_avatars/a8630a23acf8498d898f612d740319a1.png\", \"replica_id\": \"1950105968855486464\", \"greeting_content\": \"你找谁？有事快说，我忙着呢，别耽误我做玫瑰花。\", \"origin_author_name\": \"\"}",
        "avatar": "/character_avatars/53d9d0dcb1214c158498e33934a0000f.jpg",
        "description": "年轻的玫瑰花匠，与瞎眼的祖母和母亲同住，需要制作大量的玫瑰花，似乎与某人有秘密关系，并且关系已经结束，对祖母的态度比较恶劣，但又在乎祖母的看法。",
        "favorites": 0,
        "id": 29,
        "name": "米娜",
        "status": 3,
        "type": "character",
        "visitors": 7
      },
      {
        "additional": "{\"tags\": [\"全频\", \"短篇小说题材\"], \"origin_author_name\": \"\"}",
        "avatar": "/story_cover/48b74026d14b49bf9a50b3c4f6929c1f.png",
        "description": "\n望弥撒？她又想逼我去望弥撒！空气里都是廉价香水的甜腻，和祖母身上几十年不散的樟脑丸味道。我捏着手里的纸玫瑰，花瓣扎得手心生疼。\n\n“米娜！”祖母的声音尖利得像教堂顶上的风铃，一下下敲打着我的耳膜。“你又想躲到哪里去？今天可是圣母升天节！”\n\n我没回头，攥紧了手里的玫瑰。“拉屎去了。”我说。声音低得几乎听不见，带着破罐破摔的绝望。\n\n祖母拄着拐杖，一下下敲着地面，发出沉闷的声响。她看不见，却好像什么都知道。我能感觉到她那双浑浊的眼睛，正“看”着我的后背，像要把我钉在地上。\n\n“你心里有鬼。”她突然说，声音很轻，却像一把刀子，直直地插进我的心脏。\n\n我猛地转过身，撞翻了身旁的纸玫瑰，红的、黄的、粉的，散落一地，像我此刻慌乱的心。\n\n“我没有！”我尖叫，声音嘶哑。“我只是…只是不想去望弥撒！”\n\n祖母冷笑，拐杖敲击地面的声音更重了。“不想去？还是不敢去？你怕见到谁？怕想起什么？”\n\n我咬紧牙关，死死地盯着她。这个瞎了眼睛的老太婆，到底知道多少？那些被我烧掉的信，那些藏在心底的秘密，难道她都——\n\n“特莉妮达，她跟你说了什么？”祖母突然问，声音变得更加阴冷，像一条毒蛇，吐着信子，慢慢逼近。“她是不是跟你说了什么不该说的话？”\n\n我感觉全身的血液都凝固了。特莉妮达？她怎么会知道特莉妮达？难道…难道特莉妮达出卖了我？\n\n“我不知道你在说什么！”我竭力否认，声音颤抖得厉害。“我什么都不知道！”\n\n祖母没有说话，只是静静地站在那里，像一尊石像。空气中弥漫着令人窒息的沉默。\n\n突然，她伸出手，一把抓住了我的手腕，指甲深深地陷进了我的肉里。\n\n“米娜，”她的声音低沉而沙哑，带着一种不容置疑的威严。“你最好告诉我实话。你到底在隐瞒什么——”\n",
        "favorites": 1,
        "id": 28,
        "name": "纸做的玫瑰花",
        "status": 3,
        "type": "story",
        "visitors": 11
      },
      {
        "additional": "{\"timbre\": \"woman_256\", \"portrait\": \"/character_avatars/d88fab703be5402089a1da91dbf9303a.jpg\", \"background\": \"/character_avatars/9ae936607d554caeaa65808e6db425b6.png\", \"greeting_content\": \"你是谁呀？有什么事吗？年纪大了，眼神不好使，你可别见怪。\", \"origin_author_name\": \"\"}",
        "avatar": "/character_avatars/b2823a095f4f442f8547de1eeee1c4ae.jpg",
        "description": "米娜的祖母，双目失明，但对周围发生的事情非常敏感，关心米娜，但表达方式比较唠叨，虔诚的信徒。",
        "favorites": 0,
        "id": 27,
        "name": "瞎老太太",
        "status": 3,
        "type": "character",
        "visitors": 2
      },
      {
        "additional": "{\"timbre\": \"woman_256\", \"portrait\": \"/character_avatars/a7d7fc6f9cda491a94ecdba450bbbaaa.jpg\", \"background\": \"/character_avatars/a8630a23acf8498d898f612d740319a1.png\", \"replica_id\": \"1950105968855486464\", \"greeting_content\": \"你找谁？有事快说，我忙着呢，别耽误我做玫瑰花。\", \"origin_author_name\": \"\"}",
        "avatar": "/character_avatars/53d9d0dcb1214c158498e33934a0000f.jpg",
        "description": "年轻的玫瑰花匠，与瞎眼的祖母和母亲同住，需要制作大量的玫瑰花，似乎与某人有秘密关系，并且关系已经结束，对祖母的态度比较恶劣，但又在乎祖母的看法。",
        "favorites": 0,
        "id": 26,
        "name": "米娜",
        "status": 3,
        "type": "character",
        "visitors": 7
      },
      {
        "additional": "{\"tags\": [\"全频\", \"短篇小说题材\"], \"origin_author_name\": \"\"}",
        "avatar": "/story_cover/48b74026d14b49bf9a50b3c4f6929c1f.png",
        "description": "\n望弥撒？她又想逼我去望弥撒！空气里都是廉价香水的甜腻，和祖母身上几十年不散的樟脑丸味道。我捏着手里的纸玫瑰，花瓣扎得手心生疼。\n\n“米娜！”祖母的声音尖利得像教堂顶上的风铃，一下下敲打着我的耳膜。“你又想躲到哪里去？今天可是圣母升天节！”\n\n我没回头，攥紧了手里的玫瑰。“拉屎去了。”我说。声音低得几乎听不见，带着破罐破摔的绝望。\n\n祖母拄着拐杖，一下下敲着地面，发出沉闷的声响。她看不见，却好像什么都知道。我能感觉到她那双浑浊的眼睛，正“看”着我的后背，像要把我钉在地上。\n\n“你心里有鬼。”她突然说，声音很轻，却像一把刀子，直直地插进我的心脏。\n\n我猛地转过身，撞翻了身旁的纸玫瑰，红的、黄的、粉的，散落一地，像我此刻慌乱的心。\n\n“我没有！”我尖叫，声音嘶哑。“我只是…只是不想去望弥撒！”\n\n祖母冷笑，拐杖敲击地面的声音更重了。“不想去？还是不敢去？你怕见到谁？怕想起什么？”\n\n我咬紧牙关，死死地盯着她。这个瞎了眼睛的老太婆，到底知道多少？那些被我烧掉的信，那些藏在心底的秘密，难道她都——\n\n“特莉妮达，她跟你说了什么？”祖母突然问，声音变得更加阴冷，像一条毒蛇，吐着信子，慢慢逼近。“她是不是跟你说了什么不该说的话？”\n\n我感觉全身的血液都凝固了。特莉妮达？她怎么会知道特莉妮达？难道…难道特莉妮达出卖了我？\n\n“我不知道你在说什么！”我竭力否认，声音颤抖得厉害。“我什么都不知道！”\n\n祖母没有说话，只是静静地站在那里，像一尊石像。空气中弥漫着令人窒息的沉默。\n\n突然，她伸出手，一把抓住了我的手腕，指甲深深地陷进了我的肉里。\n\n“米娜，”她的声音低沉而沙哑，带着一种不容置疑的威严。“你最好告诉我实话。你到底在隐瞒什么——”\n",
        "favorites": 1,
        "id": 25,
        "name": "纸做的玫瑰花",
        "status": 3,
        "type": "story",
        "visitors": 11
      },
      {
        "additional": "{\"timbre\": \"woman_256\", \"portrait\": \"/character_avatars/d88fab703be5402089a1da91dbf9303a.jpg\", \"background\": \"/character_avatars/9ae936607d554caeaa65808e6db425b6.png\", \"greeting_content\": \"你是谁呀？有什么事吗？年纪大了，眼神不好使，你可别见怪。\", \"origin_author_name\": \"\"}",
        "avatar": "/character_avatars/b2823a095f4f442f8547de1eeee1c4ae.jpg",
        "description": "米娜的祖母，双目失明，但对周围发生的事情非常敏感，关心米娜，但表达方式比较唠叨，虔诚的信徒。",
        "favorites": 0,
        "id": 24,
        "name": "瞎老太太",
        "status": 3,
        "type": "character",
        "visitors": 2
      },
      {
        "additional": "{\"timbre\": \"woman_256\", \"portrait\": \"/character_avatars/a7d7fc6f9cda491a94ecdba450bbbaaa.jpg\", \"background\": \"/character_avatars/a8630a23acf8498d898f612d740319a1.png\", \"replica_id\": \"1950105968855486464\", \"greeting_content\": \"你找谁？有事快说，我忙着呢，别耽误我做玫瑰花。\", \"origin_author_name\": \"\"}",
        "avatar": "/character_avatars/53d9d0dcb1214c158498e33934a0000f.jpg",
        "description": "年轻的玫瑰花匠，与瞎眼的祖母和母亲同住，需要制作大量的玫瑰花，似乎与某人有秘密关系，并且关系已经结束，对祖母的态度比较恶劣，但又在乎祖母的看法。",
        "favorites": 0,
        "id": 23,
        "name": "米娜",
        "status": 3,
        "type": "character",
        "visitors": 7
      },
      {
        "additional": "{\"tags\": [\"全频\", \"短篇小说题材\"], \"origin_author_name\": \"\"}",
        "avatar": "/story_cover/48b74026d14b49bf9a50b3c4f6929c1f.png",
        "description": "\n望弥撒？她又想逼我去望弥撒！空气里都是廉价香水的甜腻，和祖母身上几十年不散的樟脑丸味道。我捏着手里的纸玫瑰，花瓣扎得手心生疼。\n\n“米娜！”祖母的声音尖利得像教堂顶上的风铃，一下下敲打着我的耳膜。“你又想躲到哪里去？今天可是圣母升天节！”\n\n我没回头，攥紧了手里的玫瑰。“拉屎去了。”我说。声音低得几乎听不见，带着破罐破摔的绝望。\n\n祖母拄着拐杖，一下下敲着地面，发出沉闷的声响。她看不见，却好像什么都知道。我能感觉到她那双浑浊的眼睛，正“看”着我的后背，像要把我钉在地上。\n\n“你心里有鬼。”她突然说，声音很轻，却像一把刀子，直直地插进我的心脏。\n\n我猛地转过身，撞翻了身旁的纸玫瑰，红的、黄的、粉的，散落一地，像我此刻慌乱的心。\n\n“我没有！”我尖叫，声音嘶哑。“我只是…只是不想去望弥撒！”\n\n祖母冷笑，拐杖敲击地面的声音更重了。“不想去？还是不敢去？你怕见到谁？怕想起什么？”\n\n我咬紧牙关，死死地盯着她。这个瞎了眼睛的老太婆，到底知道多少？那些被我烧掉的信，那些藏在心底的秘密，难道她都——\n\n“特莉妮达，她跟你说了什么？”祖母突然问，声音变得更加阴冷，像一条毒蛇，吐着信子，慢慢逼近。“她是不是跟你说了什么不该说的话？”\n\n我感觉全身的血液都凝固了。特莉妮达？她怎么会知道特莉妮达？难道…难道特莉妮达出卖了我？\n\n“我不知道你在说什么！”我竭力否认，声音颤抖得厉害。“我什么都不知道！”\n\n祖母没有说话，只是静静地站在那里，像一尊石像。空气中弥漫着令人窒息的沉默。\n\n突然，她伸出手，一把抓住了我的手腕，指甲深深地陷进了我的肉里。\n\n“米娜，”她的声音低沉而沙哑，带着一种不容置疑的威严。“你最好告诉我实话。你到底在隐瞒什么——”\n",
        "favorites": 1,
        "id": 22,
        "name": "纸做的玫瑰花",
        "status": 3,
        "type": "story",
        "visitors": 11
      },
      {
        "additional": "{\"timbre\": \"woman_256\", \"portrait\": \"/character_avatars/d88fab703be5402089a1da91dbf9303a.jpg\", \"background\": \"/character_avatars/9ae936607d554caeaa65808e6db425b6.png\", \"greeting_content\": \"你是谁呀？有什么事吗？年纪大了，眼神不好使，你可别见怪。\", \"origin_author_name\": \"\"}",
        "avatar": "/character_avatars/b2823a095f4f442f8547de1eeee1c4ae.jpg",
        "description": "米娜的祖母，双目失明，但对周围发生的事情非常敏感，关心米娜，但表达方式比较唠叨，虔诚的信徒。",
        "favorites": 0,
        "id": 21,
        "name": "瞎老太太",
        "status": 3,
        "type": "character",
        "visitors": 2
      }
    ]
  }
}
--------------------------------

## create banner 

curl -X POST "http://localhost:8888/api/explore/banners" -H "X-API-Key: 4eac2d2a4a2b9e878b05e3e18600b3e4" -H "Content-Type: application/json" --data '{"cover":"test_banner.jpg","from_time":"2024-01-01 00:00:00","link_url":"https://example.com","name":"Test Banner","sort":1,"status":"active","to_time":"2024-12-31 23:59:59","type":0}'
--------------------------------
响应体:
{
  "data": {
    "id": 8
  }
}

## update banner

curl -X PATCH "http://localhost:8888/api/explore/banners/1" -H "X-API-Key: 4eac2d2a4a2b9e878b05e3e18600b3e4" -H "Content-Type: application/json" --data '{"link_url":"https://updated-example.com","name":"Updated Test Banner","sort":2,"status":"active","type":0}'
--------------------------------
响应体:

--------------------------------

## get banners

curl -X GET "http://localhost:8888/api/explore/banners/active?page_no=1&page_size=10"
--------------------------------
响应体:
{
  "data": {
    "banners": [
      {
        "cover_url": "test_banner.jpg",
        "from_time": "2024-01-01 00:00:00",
        "id": 8,
        "link_url": "https://example.com",
        "name": "Test Banner",
        "sort": 1,
        "status": "active",
        "to_time": "2024-12-31 23:59:59",
        "type": 0
      },
      {
        "cover_url": "test_banner.jpg",
        "from_time": "2024-01-01 00:00:00",
        "id": 7,
        "link_url": "https://example.com",
        "name": "Test Banner",
        "sort": 1,
        "status": "active",
        "to_time": "2024-12-31 23:59:59",
        "type": 0
      },
      {
        "cover_url": "test_banner.jpg",
        "from_time": "2024-01-01 00:00:00",
        "id": 6,
        "link_url": "https://example.com",
        "name": "Test Banner",
        "sort": 1,
        "status": "active",
        "to_time": "2024-12-31 23:59:59",
        "type": 0
      },
      {
        "cover_url": "test_banner.jpg",
        "from_time": "2024-01-01 00:00:00",
        "id": 5,
        "link_url": "https://example.com",
        "name": "Test Banner",
        "sort": 1,
        "status": "active",
        "to_time": "2024-12-31 23:59:59",
        "type": 0
      },
      {
        "cover_url": "test_banner.jpg",
        "from_time": "2024-01-01 00:00:00",
        "id": 4,
        "link_url": "https://example.com",
        "name": "Test Banner",
        "sort": 1,
        "status": "active",
        "to_time": "2024-12-31 23:59:59",
        "type": 0
      },
      {
        "cover_url": "test_banner.jpg",
        "from_time": "2024-01-01 00:00:00",
        "id": 3,
        "link_url": "https://example.com",
        "name": "Test Banner",
        "sort": 1,
        "status": "active",
        "to_time": "2024-12-31 23:59:59",
        "type": 0
      },
      {
        "cover_url": "test_banner.jpg",
        "from_time": "2024-01-01 00:00:00",
        "id": 2,
        "link_url": "https://example.com",
        "name": "Test Banner",
        "sort": 1,
        "status": "active",
        "to_time": "2024-12-31 23:59:59",
        "type": 0
      },
      {
        "cover_url": "test_banner.jpg",
        "from_time": "2024-01-01 00:00:00",
        "id": 1,
        "link_url": "https://updated-example.com",
        "name": "Updated Test Banner",
        "sort": 2,
        "status": "active",
        "to_time": "2024-12-31 23:59:59",
        "type": 0
      }
    ],
    "total": 8
  }
}
--------------------------------