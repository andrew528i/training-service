swagger:
	rm -rf ./backend/pkg/api_client/*
	@echo "backend swagger docs"
	cd ./backend/internal/transport/rest && go tool swag init -g app.go --parseInternal --parseDependency

	@echo "backend go client"
	cd ./backend/internal/transport/rest/docs && ./gen-go-client.sh
