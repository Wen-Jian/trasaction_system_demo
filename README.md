# Internal Transfer System

A backend service for managing internal fund transfers between accounts. This system provides a RESTful API to create accounts and perform transactions, ensuring data consistency with transactional integrity and race condition prevention using Redis locks.

## Prerequisites

Before you begin, ensure you have the following installed:

- [Go](https://go.dev/doc/install) (version 1.25.3 or newer)
- [Docker and Docker Compose](https://docs.docker.com/get-docker/)
- [make](https://www.gnu.org/software/make/)
- [migrate](https://github.com/golang-migrate/migrate/tree/master/cmd/migrate) (for manual database migrations)

## Getting Started

Follow these steps to get the project up and running on your local machine.

### 1. Clone the Repository

```bash
git clone <your-repository-url>
cd internal-transfer-system
```

### 2. Start Services (Docker Compose)

This project uses Docker Compose to run PostgreSQL and Redis. The `docker-compose.yml` is also configured to automatically run the database migrations on startup.

To start all the required services, run:

```bash
docker compose up -d
```

This command will:
- Pull the required Docker images for PostgreSQL and Redis.
- Start the containers in the background (`-d`).
- Automatically run the `db-migration` service, which applies all SQL migrations from the `/migration` directory to the PostgreSQL database.

To stop the services, you can run:
```bash
docker compose down
```

### 3. Run the Application

Once the database and Redis are running, you can start the Go application.

```bash
go run cmd/main.go
```

This will build and run the application. The server will start on `http://localhost:8080` by default.

## API Usage Example

Here is an example of how to create a new account using `curl`. or refers to req.http file.
