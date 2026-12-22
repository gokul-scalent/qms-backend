# ----------------------------------------------------------MIGRATIONS----------------------------------------------------------------------------

migrate:
	bash deployments/scripts/migration.sh

migrateup:
	migrate -path deployments/migrations/up -database "mysql://root:root@tcp(localhost:3307)/qms_db" up


sync-migrations:
	rsync -avz -e ssh /home/scalent-gokul/ws/qms-backend/deployments/migrations/up/ root@185.230.138.44:/home/qms/migrations/up/

#Migration command to run on server after sync-migrations
#migrate -path /home/qms/migrations/up/ -database "mysql://qms_user:QMS#Str0ngP@ssword@tcp(localhost:3306)/qms_db" up


# ----------------------------------------------------------RUN SERVICES SCRIPT-------------------------------------------------------------------

run-core:
	cd ./services/core/app && wire
	cd ./services/core/app/ && go run .

# ----------------------------------------------------------GENERATE PROTOC FILE------------------------------------------------------------------
