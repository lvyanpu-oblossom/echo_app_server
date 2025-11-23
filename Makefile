
# function_name := TripleVTest
# prod_function_name := TripleV

deploy_aliyun_test:
	./deploy_aliyun_test.sh

deploy_aliyun_prod:
	./deploy_aliyun_prod.sh

deploy_aliyun_prod_admin:
	./deploy_aliyun_prod_admin.sh

deploy_aliyun_preview:
	./deploy_aliyun_preview.sh

# deploy_lambda_prod:
# 	GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ./output/bootstrap ./cmd/lambda
# 	zip -j ./output/bootstrap.zip ./output/bootstrap ./etc/prod/triplev.yaml	
# 	aws lambda --profile triplev update-function-code --function-name $(prod_function_name) --zip-file fileb://./output/bootstrap.zip
# 	rm ./output/bootstrap ./output/bootstrap.zip

create_api:
	goctl api go --api ./api/all.api --dir . --home ./script/.goctl-response_type

api_json:
	goctl api plugin -plugin goctl-swagger="swagger -filename echo.json"  -api ./api/all.api  -dir ./doc 														