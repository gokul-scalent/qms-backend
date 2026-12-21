# ----------------------------------------------------------MIGRATIONS----------------------------------------------------------------------------

migrate:
	bash deployments/scripts/migration.sh

migrateup:
	migrate -path deployments/migrations/up -database "mysql://root:root@tcp(localhost:3307)/qmsdb" up

migratedown:
	migrate -path deployments/migrations/down -database "mysql://root:root@tcp(localhost:3307)/qmsdb" down

# ----------------------------------------------------------RUN SERVICES SCRIPT-------------------------------------------------------------------

run-core:
	cd ./services/core/app && wire
	cd ./services/core/app/ && go run .

# ----------------------------------------------------------GENERATE PROTOC FILE------------------------------------------------------------------

deploy-qms-core:
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o qms-core-service -ldflags "-X main.version=1.0.0 -X 'main.build=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)' -X main.commit=$(shell git rev-parse HEAD)" ./services/core/app
	scp qms-core-service root@185.230.138.44:/tmp/
	rm qms-core-service
	ssh root@185.230.138.44 sudo systemctl stop qms-core.service
	ssh root@185.230.138.44 sudo rm -f /home/qms/core-service/qms-core-service
	ssh root@185.230.138.44 sudo mv /tmp/qms-core-service /home/qms/core-service/
	ssh root@185.230.138.44 sudo systemctl start qms-core.service

