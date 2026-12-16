.PHONY: start-dev stop-dev

# Start Postgres, Redis, migrations, demo data, and the API.
start-dev:
	docker compose up --build

# Stop the app and its containers.
stop-dev:
	docker compose down
