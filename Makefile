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
