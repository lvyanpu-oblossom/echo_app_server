# rag

## query

查询10条消息

    curl -X GET "http://localhost:8888/api/conversations/rag/query?count=10"

响应体:

    {
    "data": {
        "data": [
        {
            "content": [
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息"
            ],
            "userid": "1946046169444519936-1"
        }
        ],
        "taskid": "1949056774690574336"
    }
    }

查询100条消息

    curl -X GET "http://localhost:8888/api/conversations/rag/query"

响应体:

    {
    "data": {
        "data": [
        {
            "content": [
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息",
            "你好，这是一条测试消息",
            "这是第二条消息"
            ],
            "userid": "1946046169444519936-1"
        }
        ],
        "taskid": "1949056839295438848"
    }
    }

## save result

curl -X POST "http://localhost:8888/api/conversations/rag/result" -H "Content-Type: application/json" --data '{"message":"success","taskid":"1949056774690574336"}'

响应体:
    {
    "data": {}
    }


curl -X POST "http://localhost:8888/api/conversations/rag/result" -H "Content-Type: application/json" --data '{"message":"failure","taskid":"1949056839295438848"}'

响应体:
    {
    "data": {}
    }