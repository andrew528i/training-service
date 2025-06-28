swagger:
	rm -rf ./backend/pkg/api_client/*
	@echo "backend swagger docs"
	cd ./backend/internal/transport/rest && go tool swag init -g app.go --parseInternal --parseDependency

	@echo "backend go client"
	cd ./backend/internal/transport/rest/docs && ./gen-go-client.sh

	rm -rf ./license/pkg/api_client/*
	@echo "license-generator swagger docs"
	cd ./license/internal/transport/rest && go tool swag init -g app.go --parseInternal --parseDependency

	@echo "license-generator go client"
	cd ./license/internal/transport/rest/docs && ./gen-go-client.sh
