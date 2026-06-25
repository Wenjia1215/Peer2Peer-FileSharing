# P2P-Drive

P2P-Drive is a Go/Fiber backend prototype for peer-to-peer file sharing using IPFS. The API accepts file uploads, forwards them to a locally running IPFS daemon, stores the returned IPFS metadata in MongoDB, and lets users retrieve file records associated with their owner token.

This repository is a backend API project, not a complete frontend application.

## Repository description

A Go/Fiber API backend for IPFS-based peer-to-peer file sharing with MongoDB metadata storage, user registration/login, owner-token file tracking, and IPFS swarm peer status endpoints.

## Features

- Register users and assign UUID-based owner tokens.
- Login users and return their stored owner token.
- Upload files to IPFS through a local IPFS daemon.
- Store IPFS hash, filename, size, gateway link, and owner token in MongoDB.
- Retrieve file metadata records by owner token.
- Retrieve raw IPFS block data by content hash.
- Check the local IPFS node's connected swarm peer count.
- Serve Swagger documentation at `/swagger/*`.

## Tech stack

- Go 1.19
- Fiber web framework
- IPFS HTTP API
- MongoDB / MongoDB Atlas
- Swagger / swaggo

## Project structure

```text
.
├── main.go                  # Server entry point
├── go.mod                   # Go module definition
├── .env.example             # Environment variable template
├── setup/
│   └── routerSetup.go       # Route registration and middleware
├── routes/
│   ├── mongodb.go           # MongoDB connection and persistence methods
│   ├── v0-add-route.go      # Upload file to IPFS and save metadata
│   ├── v0-get-route.go      # Retrieve raw IPFS block data
│   ├── v0-login-route.go    # Login endpoint
│   ├── v0-register-route.go # Registration endpoint
│   ├── v0-userFiles-route.go# File history endpoint
│   └── v0-peers-route.go    # IPFS peer count endpoint
├── models/                  # Request and response models
├── sec/                     # Password hashing and token helpers
└── docs/                    # Swagger documentation files
```

## How it works

1. A user registers with an email and password.
2. The backend creates a UUID owner token and stores the user record in MongoDB.
3. The user logs in and receives the stored owner token.
4. The client uploads a file using `multipart/form-data` and sends the owner token as a query parameter.
5. The backend forwards the file to the local IPFS node at `127.0.0.1:5001`.
6. IPFS returns a content hash.
7. The backend creates a public gateway link using the configured IPFS gateway URL.
8. The backend stores the file metadata in MongoDB.
9. The user can retrieve all file metadata records associated with the owner token.

## Setup

### Prerequisites

- Go 1.19 or later
- IPFS installed locally
- MongoDB Atlas or another MongoDB deployment

### 1. Configure environment variables

Copy `.env.example` and set your own values:

```bash
cp .env.example .env
```

Export the variables before running the server:

```bash
export MONGO_URI="mongodb+srv://<username>:<password>@<cluster-host>/?retryWrites=true&w=majority"
export PASSWORD_SECRET="replace-this-with-a-long-random-secret"
export IPFS_API_URL="http://127.0.0.1:5001"
export IPFS_GATEWAY_URL="https://ipfs.io/ipfs"
export PORT="8082"
```

`MONGO_URI` is required. The other values have development defaults.

### 2. Start IPFS

Initialize IPFS once if needed:

```bash
ipfs init
```

Start the daemon:

```bash
ipfs daemon
```

The backend expects the IPFS API to be available at `http://127.0.0.1:5001` unless `IPFS_API_URL` is changed.

### 3. Install dependencies

```bash
go mod download
```

### 4. Run the server

```bash
go run .
```

The API will run at:

```text
http://localhost:8082
```

## API endpoints

### Health check

```http
GET /health
```

Response:

```json
{
  "status": "ok"
}
```

### Register user

```http
POST /userRegister
Content-Type: application/json
```

Example request:

```json
{
  "Username": "alice",
  "UserPassword": "example-password",
  "Number": "3051234567",
  "Email": "alice@example.com",
  "FirstName": "Alice",
  "LastName": "Example"
}
```

Example response:

```json
{
  "status": "registered",
  "Token": "generated-owner-token"
}
```

### Login user

```http
GET /userLogin?Username=<email>&Password=<password>
```

Example response:

```json
{
  "Token": "stored-owner-token"
}
```

### Upload file to IPFS

```http
POST /fileAdd?Token=<owner-token>
Content-Type: multipart/form-data
```

Required form field:

```text
File=<uploaded-file>
```

Example:

```bash
curl -X POST "http://localhost:8082/fileAdd?Token=<owner-token>" \
  -F "File=@./example.pdf"
```

Example response:

```json
{
  "Hash": "Qm...",
  "Name": "example.pdf",
  "Size": "12345",
  "Link": "https://ipfs.io/ipfs/Qm.../",
  "Owner": "owner-token"
}
```

### List files by owner token

```http
GET /userFiles?Token=<owner-token>
```

Example response:

```json
{
  "userfiles": [
    {
      "Hash": "Qm...",
      "Name": "example.pdf",
      "Size": "12345",
      "Link": "https://ipfs.io/ipfs/Qm.../",
      "Owner": "owner-token"
    }
  ]
}
```

### Retrieve raw IPFS block data

```http
GET /get?arg=<ipfs-hash>
```

This forwards the request to:

```text
POST /api/v0/block/get?arg=<ipfs-hash>
```

on the configured local IPFS node.

### Get IPFS peer count

```http
GET /peers
```

Example response:

```json
{
  "peers": 42
}
```

### Swagger documentation

```http
GET /swagger/*
```

Local URL:

```text
http://localhost:8082/swagger/index.html
```

## Important notes

This is still a prototype. Before using it in production, review the following:

- Passwords are HMAC-hashed with `PASSWORD_SECRET`, but this should be replaced with a dedicated password-hashing algorithm such as bcrypt or Argon2 before real deployment.
- The owner token is currently used as a simple file ownership key, not a full authorization layer.
- Uploaded file encryption is not implemented.
- The project does not include a frontend UI.
- MongoDB indexes and uniqueness constraints should be configured explicitly for production.
- Swagger docs may need regeneration after endpoint changes.

## What was cleaned in this version

- Removed the standalone `login.go` JWT demo that created a duplicate `main()` function.
- Removed the committed `swag` binary.
- Removed unused Gin-based helper code.
- Fixed MongoDB configuration to use `MONGO_URI`.
- Fixed the missing `os` import issue.
- Fixed the registration email-exists condition.
- Fixed password hashing so registration and login use the submitted password consistently.
- Replaced server-killing `os.Exit()` calls inside handlers with HTTP error responses.
- Removed package-level request/response globals from handlers.
- Added request validation and safer IPFS/MongoDB error handling.
- Added `.env.example` and `.gitignore`.

## Suggested GitHub topics

```text
go, golang, fiber, ipfs, p2p, file-sharing, mongodb, swagger, distributed-storage, backend-api
```

## License

No license is included. Add a license before publishing if you want others to use, modify, or distribute the project.
