include .env

up:
	sudo docker-compose up --build -d
stop:
	docker-compose down
logs:
	docker-compose logs -f
migrate-up:
	migrate -path back/migrations -database "$(POSTGRES_CONN_LOCAL)" up
migrate-down:
	migrate -path back/migrations -database "$(POSTGRES_CONN_LOCAL)" down
