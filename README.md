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
## FIXED
# Technical Test - Fullstack Developer Internship (Stability Team)

## 1. Issues Found
1. **Incorrect Status Code**: In `handlers.go`, the `GetTask` endpoint returns a HTTP 200 status code when a task is not found, instead of a 404 Not Found.
2. **Ignored Error Handling**: The `strconv.Atoi(idParam)` function in both `GetTask` and `DeleteTask` ignores errors. If a non-numeric string is passed as an ID, it fails silently.
3. **Missing ID Generation**: In `store.go`, the `AddTask` function appends a new task without generating a unique ID.
4. **Unsafe Slice Deletion**: In `store.go`, the `DeleteTask` function continues to loop after deleting an element from the slice, which can lead to slice bounds out of range panics or unexpected behavior.

## 2. Fixes Implemented
1. Updated `GetTask` to return `fiber.StatusNotFound` (404) when `task == nil`.
2. Handled the `err` from `strconv.Atoi`. If an error occurs, the API now returns a `fiber.StatusBadRequest` (400) with an "invalid task ID" message.
3. Modified the `AddTask` function to simulate an auto-increment feature by finding the highest current ID in the slice and adding 1 to the new task.
4. Added a `break` statement inside the `DeleteTask` loop so it safely exits the loop immediately after the target task is deleted.

## 3. Improvements Made
* **Added Input Validation**: Implemented a validation check in the `CreateTask` endpoint (`POST /tasks`). The API now checks if the task `Title` is empty. If it is, it rejects the request and returns a 400 Bad Request status, ensuring data integrity before storing it in memory.