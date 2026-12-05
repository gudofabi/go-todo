# Go Todo

A todo app with a Go REST API, MySQL database, and Vue desktop interface powered by Wails v3.

## How it works

The API and desktop app are separate programs. Starting the desktop app does **not** start the API.

```text
Vue page → Pinia todo store → HTTP request
                                  ↓
                    Vite /api proxy (development)
                                  ↓
                    Go API at localhost:8080
                                  ↓
                 Handler → Service → Repository
                                  ↓
                                MySQL
```

The Go API returns JSON. The store saves the returned todos, pagination, loading state, and errors. Vue renders that state in the todo table.

Wails displays the Vue app in a native WebView. During development, Wails serves frontend requests through Vite. The same Vue interface can also be opened in a browser.

### Why the development proxy exists

In development, `desktop/frontend/src/stores/todoStore.ts` uses `/api` as its API base URL. `desktop/frontend/vite.config.ts` forwards those requests to the origin configured in `VITE_API_URL`.

For example:

```text
GET /api/todos?page=1&per_page=10
    → http://localhost:8080/api/todos?page=1&per_page=10
```

This lets the browser and desktop WebView make requests through their frontend origin, instead of calling the API across origins directly. The `/api` path is preserved by the proxy.

## Requirements

- Go compatible with both modules; `api/go.mod` currently requires Go 1.27.4.
- Node.js 20.19+ in the 20.x line, or 22.12+; npm.
- MySQL running locally.
- Wails CLI v3.1.0 (`wails3`).
- On macOS, Xcode with a working compiler and SDK available through `xcrun`.
- The `migrate` CLI if using the Makefile's database migration commands.

## First-time setup

Run these commands from the repository root unless a step changes directories.

### 1. Configure the API

If `api/.env` does not exist yet, copy the example:

```sh
cp api/.env.example api/.env
```

Edit `api/.env` with your MySQL credentials:

```dotenv
DB_HOST=localhost
DB_PORT=3306
DB_DATABASE=sample
DB_USERNAME=your_mysql_user
DB_PASSWORD=your_mysql_password
APP_PORT=8080
```

Create the configured database in MySQL before applying migrations. For example, using a MySQL account with permission to create databases:

```sql
CREATE DATABASE sample;
```

The API loads `.env` from its working directory and checks the database connection on startup. Run it from `api/`.

### 2. Install API dependencies and create the table

```sh
cd api
go mod download
make migrate
cd ..
```

`make migrate` uses the `migrate` CLI and the credentials in `api/.env` to apply the SQL files in `api/migrations/`. Only run migrations against the intended database.

### 3. Configure the frontend

Create or update `desktop/frontend/.env`:

```dotenv
VITE_APP_NAME="Go Todo"
VITE_API_URL=http://localhost:8080/api
VITE_APP_ENV=development
```

The URL must include `/api`. If the API port changes, update this URL too. Restart the desktop dev task after changing environment values.

Frontend variables prefixed with `VITE_` are exposed to the frontend; keep database passwords in `api/.env`.

### 4. Install desktop dependencies

```sh
cd desktop
go mod download
cd frontend
npm install
```

## Run locally

Use two terminals and leave both running.

### Terminal 1: Go API

From the repository root:

```sh
cd api
make server
```

The API listens at `http://localhost:8080` by default. It binds to localhost, so it is intended for access from this machine.

Check that it returns data:

```sh
curl 'http://localhost:8080/api/todos?page=1&per_page=10'
```

### Terminal 2: Desktop app

From the repository root:

```sh
cd desktop
wails3 task dev
```

This task builds the desktop app, starts Vite on port `9245`, and opens the native window. Frontend changes reload through Vite; Go changes trigger the Wails development watcher.

On macOS, the task automatically sets:

| Setting | Purpose |
| --- | --- |
| `SDKROOT` | Selects the macOS SDK reported by `xcrun`. |
| `CC` | Selects Xcode's Clang compiler. |
| `EXTRA_TAGS=private_mac_apis` | Enables opening Web Inspector programmatically. |

Use `wails3 task dev` for these project settings. Plain `wails3 dev` bypasses this task wrapper and may need the same environment variables set manually.

To stop either process, press `Ctrl+C` in its terminal.

### Open the interface in a browser

While the desktop development task is running, visit:

```text
http://127.0.0.1:9245/#/todos
```

For frontend-only development, start Vite from `desktop/frontend/` with `npm run dev` instead of starting the desktop task. Keep the API running. Avoid starting two Vite servers on port `9245`.

## Inspect the desktop app

`desktop/main.go` currently enables developer tools and opens Web Inspector on startup. On macOS, the development task supplies the required `private_mac_apis` tag.

Use the **desktop window's** Web Inspector to examine its Console and Network requests. Chrome's DevTools only inspect the browser tab, even when the desktop window displays the same interface.

## Project layout

| Path | Responsibility |
| --- | --- |
| `api/main.go` | Loads environment settings, connects to MySQL, and starts HTTP. |
| `api/routes/` | Registers todo endpoints and applies CORS headers. |
| `api/handlers/` | Reads and validates HTTP requests and returns JSON. |
| `api/services/` | Applies todo business rules. |
| `api/repositories/` | Executes SQL queries. |
| `api/models/` | Defines todo data. |
| `api/pagination/` | Builds pagination settings and responses. |
| `api/migrations/` | Defines the database schema. |
| `desktop/main.go` | Creates the native Wails application and window. |
| `desktop/frontend/src/pages/todos/` | Contains the list and create pages. |
| `desktop/frontend/src/components/TodoForm.vue` | Contains the create form. |
| `desktop/frontend/src/stores/todoStore.ts` | Sends API requests and holds frontend state. |
| `desktop/frontend/vite.config.ts` | Configures Vite and the development API proxy. |
| `desktop/Taskfile.yml` | Defines the desktop development entry point. |

## API endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| `GET` | `/api/todos` | List todos with pagination and filters. |
| `GET` | `/api/todos/{id}` | Retrieve a todo. |
| `POST` | `/api/todos` | Create a todo. |
| `PUT` | `/api/todos/{id}` | Update a todo. |
| `PATCH` | `/api/todos/{id}/complete` | Mark a todo completed. |
| `DELETE` | `/api/todos/{id}` | Delete a todo. |

The list endpoint accepts `page`, `per_page`, `search`, `completed`, `sort_by`, and `sort_order`. Its JSON response contains `data`, `current_page`, `per_page`, `total`, and `last_page`.

These are backend capabilities; the current UI does not expose every endpoint.

## Checks and builds

Run API tests from `api/`:

```sh
go test ./...
```

Type-check and build the frontend from `desktop/frontend/`:

```sh
npm run build
```

Build a production desktop binary from `desktop/`. On macOS, explicitly select the working Xcode toolchain:

```sh
SDKROOT="$(xcrun --sdk macosx --show-sdk-path)" CC="$(xcrun --find clang)" wails3 build
```

The default desktop binary is written under `desktop/bin/`. A desktop build does not bundle or start the Go API or MySQL.

The Vite proxy exists only during development. Production frontend builds call `VITE_API_URL` directly, so a packaged desktop release needs its own verified API connectivity, CORS, and macOS transport configuration. Packaged app connectivity has not been verified here.

## Troubleshooting

| Symptom | Check or action |
| --- | --- |
| `ERR_CONNECTION_REFUSED` on port `8080` | Start the API with `make server` and confirm it stays running. |
| `bind: address already in use` | Another process owns the port. Inspect it with `lsof -nP -iTCP:8080 -sTCP:LISTEN`; stop the duplicate server in its terminal. |
| Browser works, desktop shows `Load failed` | Inspect the desktop WebView's Console and Network tabs. Confirm development calls use `/api` and restart the dev task after proxy changes. |
| Proxy returns `502` or reports a connection failure | Confirm the API is running and `VITE_API_URL` has the correct host and port. |
| Linker reports `tapi error` or `unknown architecture arm64e.x1` | Use `wails3 task dev` so the Xcode compiler and SDK are selected together. |
| Inspector does not open | Use the desktop dev task and confirm the build succeeds with `private_mac_apis`. |
| Vite reports port `9245` is in use | Stop the previous frontend or Wails dev process before starting another. |
| Vite cannot resolve a store import | Check the importing file's location. `src/components/TodoForm.vue` imports `../stores/todoStore`; pages under `src/pages/todos/` use `../../stores/todoStore`. |
| Database connection or table error | Check MySQL, `api/.env`, the configured database, and migrations. |

After changing Go API code, restart `make server`; that command does not watch files automatically. A startup message alone does not prove the API stayed running—check for subsequent errors or use the `curl` command above.
