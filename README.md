## Description

journey to the west


## How to Start Project

### 1. Development (Live Reload)

#### Prerequisites
- [Docker](https://www.docker.com/) installed

#### Steps
1. Copy environment file:
	```bash
	cp env-sample .env
	# Edit .env and set your PRIVATE_KEY
	```
2. Run project with live reload:
	```bash
	./go-dev.bash dev
	```
	Akses aplikasi di [http://localhost:8080](http://localhost:8080)

### 2. Production (Docker)

#### Build & Run
1. Copy environment file:
	```bash
	cp env-sample .env
	# Edit .env dan isi PRIVATE_KEY
	```
2. Build image dan run container:
	```bash
	docker build -f Dockerfile-prod -t go-block-chain-prod .
	docker run --rm -it -p 8080:8080 --env-file .env go-block-chain-prod
	```

### 3. Manual (Without Docker)

#### Requirement
- Go 1.25+ terinstall

#### Run
```bash
cp env-sample .env
go mod tidy
go run main.go
```

---
## Endpoints

- `GET /health` — Testing API
- `POST /hash` — Hash string With SHA-256

---
## Scripts

See All Command:
```bash
./go-dev.bash
```