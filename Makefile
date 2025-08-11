.PHONY: up
up:
	devcontainer up --workspace-folder .

.PHONY: exec
exec:
	devcontainer exec --workspace-folder . bash

.PHONY: tools
tools:
	go install -tags 'mysql' github.com/golang-migrate/migrate/v4/cmd/migrate@v4.18.3


.PHONY: migrate
migrate: tools
	migrate -source file:$(shell pwd)/migrations -database "mysql://root:$${MYSQL_ROOT_PASSWORD}@tcp($${MYSQL_HOST}:3306)/go_db_parallel_test" up

.PHONY: db
db:
	mysql -h $${MYSQL_HOST} -u root -p$${MYSQL_ROOT_PASSWORD} go_db_parallel_test
