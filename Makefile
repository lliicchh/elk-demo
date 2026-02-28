.PHONY: up down build test load query clean

# 构建并启动所有服务
up: build
	docker compose up -d
	@echo "等待 Elasticsearch 健康..."
	@until curl -sf 'http://localhost:9200/_cluster/health' > /dev/null 2>&1; do sleep 2; done
	@echo ""
	@echo "所有服务已启动："
	@echo "   Gateway:       http://localhost:8080"
	@echo "   User Service:  http://localhost:8081"
	@echo "   Order Service: http://localhost:8082"
	@echo "   Kibana:        http://localhost:5601"
	@echo "   Elasticsearch: http://localhost:9200"

# 构建 Go 服务镜像
build:
	docker compose build

# 停止容器
down:
	docker compose down

# 发送测试请求（覆盖所有服务的所有接口）
test:
	@echo "=== Gateway ==="
	@curl -s http://localhost:8080/hello | jq .
	@curl -s http://localhost:8080/time | jq .
	@curl -s http://localhost:8080/random | jq .
	@echo ""
	@echo "=== User Service ==="
	@curl -s 'http://localhost:8081/user/register?username=alice&password=123' | jq .
	@curl -s 'http://localhost:8081/user/register?username=bob&password=456' | jq .
	@curl -s 'http://localhost:8081/user/login?username=alice&password=123' | jq .
	@curl -s 'http://localhost:8081/user/login?username=alice&password=wrong' | jq .
	@curl -s 'http://localhost:8081/user/profile?username=alice' | jq .
	@curl -s 'http://localhost:8081/user/profile?username=nobody' | jq .
	@echo ""
	@echo "=== Order Service ==="
	@curl -s 'http://localhost:8082/order/create?user_id=alice' | jq .
	@curl -s 'http://localhost:8082/order/create?user_id=bob' | jq .
	@curl -s 'http://localhost:8082/order/create?user_id=alice' | jq .
	@curl -s 'http://localhost:8082/order/list?user_id=alice' | jq .
	@curl -s 'http://localhost:8082/order/cancel?order_id=1' | jq .
	@echo ""
	@echo "✅ 测试完成，稍后在 Kibana 查看日志"

# 批量模拟流量
load:
	@echo "模拟流量中..."
	@for i in $$(seq 1 30); do \
		curl -s http://localhost:8080/hello > /dev/null; \
		curl -s http://localhost:8080/random > /dev/null; \
		curl -s "http://localhost:8081/user/register?username=user$$i&password=pass$$i" > /dev/null; \
		curl -s "http://localhost:8081/user/login?username=user$$i&password=pass$$i" > /dev/null; \
		curl -s "http://localhost:8082/order/create?user_id=user$$i" > /dev/null; \
		curl -s "http://localhost:8082/order/list?user_id=user$$i" > /dev/null; \
		if [ $$((i % 5)) -eq 0 ]; then \
			curl -s http://localhost:8080/error > /dev/null; \
			curl -s "http://localhost:8081/user/login?username=user$$i&password=wrong" > /dev/null; \
			curl -s "http://localhost:8082/order/cancel?order_id=999" > /dev/null; \
		fi; \
	done
	@echo "已发送 ~200 请求（含部分错误请求）"

# 查询 ES 中最新日志
query:
	@curl -s 'http://localhost:9200/app-logs-*/_search?pretty&size=5' \
		-H 'Content-Type: application/json' \
		-d '{"sort":[{"@timestamp":"desc"}],"_source":["service","level","method","path","status","duration_ms","message"]}' \
		| jq '.hits.hits[]._source'

# 按服务查询
query-gateway:
	@curl -s 'http://localhost:9200/app-logs-*/_search?pretty&size=10' \
		-H 'Content-Type: application/json' \
		-d '{"query":{"term":{"service":"gateway"}},"sort":[{"@timestamp":"desc"}],"_source":["level","method","path","status","duration_ms","message"]}' \
		| jq '.hits.hits[]._source'

query-user:
	@curl -s 'http://localhost:9200/app-logs-*/_search?pretty&size=10' \
		-H 'Content-Type: application/json' \
		-d '{"query":{"term":{"service":"user-service"}},"sort":[{"@timestamp":"desc"}],"_source":["level","method","path","status","duration_ms","message"]}' \
		| jq '.hits.hits[]._source'

query-order:
	@curl -s 'http://localhost:9200/app-logs-*/_search?pretty&size=10' \
		-H 'Content-Type: application/json' \
		-d '{"query":{"term":{"service":"order-service"}},"sort":[{"@timestamp":"desc"}],"_source":["level","method","path","status","duration_ms","message"]}' \
		| jq '.hits.hits[]._source'

# 清理
clean:
	docker compose down -v --rmi local
