# Include variables from the .envrc file
include .envrc

.PHONY: help
help:
	@echo 'Usage'
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'

# to be double sure before running commands
.PHONY: confirm
confirm:
	@echo -n 'Are you sure? [y/N] ' && read ans && [ $${ans:-N} = y ]


## run/greenlight: run the cmd/greenlight application
.PHONY: run/greenlight
run/greenlight:
	go run ./cmd/greenlight

## db/migration/create name=$1: create a new database migration
.PHONY: db/migration/create
db/migration/create:
	migrate create -seq -ext=.sql -dir=./migrations ${name}

## db/migration/up: apply all up database migrations
.PHONY: db/migration/up
db/migration/up: confirm
	migrate -path ./migrations -database ${GREENLIGHT_DB_DSN} up


## build/greenlight: build the cmd/greenlight application
.PHONY: build/greenlight
build/greenlight:
	go build -ldflags='-s' -o=./bin/greenlight ./cmd/greenlight
	GOOS=linux GOARCH=amd64 go build -ldflags='-s' -o=./bin/linux_amd64/greenlight ./cmd/greenlight

## production/connect: connect to production server
.PHONY: production/connect
production/connect:
	ssh -i greenlight.pem ubuntu@${PRODUCTION_HOST_IP}

## production/init: initial setup
.PHONY: production/init
production/init:
	ssh -i greenlight.pem ubuntu@${PRODUCTION_HOST_IP} 'mkdir -p ~/greenlight/setup' \
		&& scp -r -i greenlight.pem ./remote/setup/ ubuntu@${PRODUCTION_HOST_IP}:~/greenlight/ \
		&& ssh -i greenlight.pem ubuntu@${PRODUCTION_HOST_IP} 'sudo bash ~/greenlight/setup/01.sh'
	
	ssh -i greenlight.pem ubuntu@${PRODUCTION_HOST_IP} 'mkdir -p ~/greenlight/migrations' \
		&& scp -r -i greenlight.pem ./migrations ubuntu@${PRODUCTION_HOST_IP}:~/greenlight/
	
	scp -i greenlight.pem ./infra/docker-compose.yaml ubuntu@${PRODUCTION_HOST_IP}:~/greenlight/ \
		&& ssh -i greenlight.pem ubuntu@${PRODUCTION_HOST_IP} 'docker compose -f greenlight/docker-compose.yaml up -d --wait'
	
	ssh -i greenlight.pem ubuntu@${PRODUCTION_HOST_IP} "migrate -path ./greenlight/migrations -database '${GREENLIGHT_DB_DSN}' up"

	ssh -i greenlight.pem ubuntu@${PRODUCTION_HOST_IP} '\
		echo "GREENLIGHT_DB_DSN='${GREENLIGHT_DB_DSN}'" | sudo tee -a /etc/environment \
		&& echo "SMTP_USERNAME='${SMTP_USERNAME}'" | sudo tee -a /etc/environment \
		&& echo "SMTP_PASSWORD='${SMTP_PASSWORD}'" | sudo tee -a /etc/environment \
		&& echo "JWT_SECRET=${JWT_SECRET}" | sudo tee -a /etc/environment \
	'

## production/deploy/greenlight: deploy the greenlight to production
.PHONY: production/deploy/greenlight
production/deploy/greenlight:
	scp -i greenlight.pem ./bin/linux_amd64/greenlight ubuntu@${PRODUCTION_HOST_IP}:~/greenlight/greenlight.new \
		&& ssh -i greenlight.pem ubuntu@${PRODUCTION_HOST_IP} 'mv ~/greenlight/greenlight.new ~/greenlight/greenlight'
	scp -i greenlight.pem ./remote/production/greenlight.service ubuntu@${PRODUCTION_HOST_IP}:~/greenlight/
	scp -i greenlight.pem ./remote/production/Caddyfile ubuntu@${PRODUCTION_HOST_IP}:~/greenlight/
	ssh -i greenlight.pem ubuntu@${PRODUCTION_HOST_IP} '\
		migrate -path ~/greenlight/migrations -database $$GREENLIGHT_DB_DSN up \
		&& sudo mv ~/greenlight/greenlight.service /etc/systemd/system \
		&& sudo systemctl enable greenlight \
		&& sudo systemctl restart greenlight \
		&& sudo mv ~/greenlight/Caddyfile /etc/caddy/ \
		&& sudo systemctl reload caddy \
	'
	