#!/bin/bash

# 确保脚本在出错时终止
set -e

echo "===== 开始部署到阿里云Function Compute (Web函数) ====="

# 创建构建目录
BUILD_DIR="./build-fc"
mkdir -p $BUILD_DIR

# 【必填】设置函数计算参数
FC_FUNCTION_NAME="echo-app"
FC_SERVICE_NAME="echo-service"
FC_REGION="cn-beijing"  # 根据需要修改区域
LISTENING_PORT=8888

# 1. 交叉编译适用于Linux的二进制文件
echo "正在为Linux环境交叉编译..."
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o $BUILD_DIR/bootstrap ./cmd/main.go

# 2. 复制配置文件到构建目录
echo "复制配置文件..."
mkdir -p $BUILD_DIR/etc
# 【必填】为当前环境准备单独的配置文件
cp ./etc/echoappservice.yaml $BUILD_DIR/etc/
cp ./etc/email_config.json $BUILD_DIR/etc/
cp ./etc/system_role_template.txt $BUILD_DIR/etc/
cp ./etc/system_role_standard.txt $BUILD_DIR/etc/
cp ./etc/system_role_standard_call.txt $BUILD_DIR/etc/
cp ./etc/personal_prompt.json $BUILD_DIR/etc/
cp ./etc/config.json $BUILD_DIR/etc/


# 3. 创建ZIP包
echo "创建部署包..."
cd $BUILD_DIR
zip -r ../echo-function.zip ./* 
cd ..

echo "部署包已创建: $(pwd)/echo-function.zip"

# 4. 使用Serverless工具部署 (如果已安装)
if command -v s &> /dev/null; then
    echo "检测到Serverless工具，创建s.yaml..."
    
    # 创建Funcraft配置文件
    cat > s.yaml << EOF
edition: 1.0.0
name: transform_fun
access: aliyun
services:
  fc-${FC_SERVICE_NAME}-${FC_FUNCTION_NAME}:
    component: devsapp/fc
    props:
      region: ${FC_REGION}
      service:
        name: ${FC_SERVICE_NAME}
        description: ${FC_SERVICE_NAME}
        internetAccess: true
        logConfig:
          project: writer-test
          logstore: writer-test-logs
      function:
        caPort: ${LISTENING_PORT}
        name: ${FC_FUNCTION_NAME}
        handler: bootstrap
        timeout: 60
        memorySize: 512
        runtime: custom
        customRuntimeConfig:
          command: ["./bootstrap"]
        codeUri: ./echo-function.zip
        environmentVariables:
          MYSQL_HOST: "fake"
          MYSQL_PORT: "fake"
          MYSQL_DATABASE: "fake"
          MYSQL_USER: "fake"
          MYSQL_PASSWORD: "fake"
          Native_Model_Key: "fake"
      triggers:
        - name: httpTrigger
          type: http
          config:
            authType: anonymous
            methods:
              - GET
              - POST
              - PUT
              - DELETE
              - HEAD
              - PATCH
EOF
    echo "使用Serverless Devs部署..."
    # 仅部署代码 不改配置
    s deploy --use-local --type code
    # 部署代码 部署配置
    # s deploy --use-local
else
    echo "====== 部署指南 ======"
    echo "1. 登录阿里云函数计算控制台: https://fc.console.aliyun.com/"
    echo "2. 创建服务: ${FC_SERVICE_NAME}"
    echo "3. 创建函数: ${FC_FUNCTION_NAME}"
    echo "   - 运行环境: 自定义运行时"
    echo "   - 函数代码: 上传ZIP包 $(pwd)/writer-function.zip"
    echo "   - 启动命令: ./bootstrap"
    echo "   - 监听端口: ${LISTENING_PORT}"
    echo "   - 环境变量: 设置数据库连接信息"
    echo ""
    echo "提示: 安装Funcraft可简化部署流程 npm install @alicloud/fun -g"
fi

echo "===== 部署脚本执行完成 =====" 
# customRuntimeConfig: 启动命令