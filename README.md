# Todo gRPC

A small todo app built with Go, gRPC, and React.

The project includes:

- A Go gRPC server for todo operations
- A simple HTTP API layer for the frontend
- A sample Go client
- A React + Vite web app

## Tech Stack

- Go
- gRPC
- Protocol Buffers
- React
- Vite

## Project Structure

```text
.
|-- client/        # Sample Go gRPC client
|-- proto/         # Proto definitions and generated files
|-- server/        # Go server with gRPC and HTTP endpoints
|-- web/           # React frontend
|-- go.mod
```

## Run the Backend

Start the Go server from the project root:

```bash
go run ./server
```

This starts:

- gRPC server on `localhost:50051`
- HTTP server on `localhost:8080`

## Run the Go Client

With the server running:

```bash
go run ./client
```

## Run the Frontend

In a separate terminal:

```bash
cd web
npm install
npm run dev
```

The frontend will run on the local Vite dev server and call the backend HTTP API.

## API Endpoints

HTTP endpoints exposed by the backend:

- `GET /tasks` to list all tasks
- `POST /tasks` to create a task
- `PATCH /tasks/:id/complete` to mark a task as completed

## Notes

- Generated protobuf files are committed under `proto/`
- `web/node_modules` is ignored via `.gitignore`

## Author

Piyush Kumar Upadhayaya
