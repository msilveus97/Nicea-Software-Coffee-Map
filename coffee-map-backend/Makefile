test-db-up:
	podman-compose -f test.compose.yml up -d

test-db-down:
	podman-compose -f test.compose.yml down

build-local:
	DATABASE_URL="postgres://postgres:example@localhost:5432/local" go run .