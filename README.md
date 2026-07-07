# Stability Team Technical Test

This repository contains a simple Task Manager API built with Go and Fiber.
The application has been updated to improve reliability and API correctness.

## Setup

Install dependencies:

```bash
go mod tidy
```

Run the server:

```bash
go run main.go
```

The server will run at:
http://localhost:3000

## Available Endpoints

- GET /tasks
- GET /tasks/:id
- POST /tasks
- DELETE /tasks/:id

## Issues Found and Fixed

1. Missing task lookups returned HTTP 200 instead of 404.
2. Deleting a non-existing task also returned a success response.
3. Invalid task IDs were silently treated as zero and caused incorrect behavior.
4. Empty task titles were accepted even though the API should require a title.

## What Changed

- Added proper HTTP status codes for not found and bad request cases.
- Fixed task lookup and deletion logic so the in-memory store returns the correct task reliably.
- Added input validation for task creation, including trimming and rejecting empty titles.
- Added automatic ID generation for new tasks when no ID is provided.

## Improvement Added

A small but useful improvement was added: new tasks now validate their input before being stored, and the API returns clear error messages for invalid requests.

## Verification

You can verify the behavior with:

```bash
go test ./...
```
