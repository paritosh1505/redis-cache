build :
	@go build -o bin/redisCache

run: build
	@./bin/redisCache