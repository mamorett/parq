# Parq — The Extensible Parquet Explorer & Editor

<p align="center">
  <img src="logo.png" alt="Parq Logo" width="400" />
</p>

![Go](https://img.shields.io/badge/Go-00ADD8?style=for-the-badge&logo=go&logoColor=white)
![React](https://img.shields.io/badge/React-20232A?style=for-the-badge&logo=react&logoColor=61DAFB)
![BlueprintJS](https://img.shields.io/badge/BlueprintJS-137CBD?style=for-the-badge&logo=blueprintjs&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-green?style=for-the-badge)

**Parq** is a high-performance, modern web application designed for exploring, searching, and editing Parquet datasets—specifically optimized for AI/Vision datasets containing image paths and rich metadata.

---

## 🚀 Key Features

- **📂 Multi-File Support**: Browse multiple Parquet files from a single server instance with an intuitive file switcher in the UI.
- **🛠️ Batch Config Generator**: `parq discover --dir /data/` scans a directory and generates a unified `parqs.json` for all Parquet files.
- **🔍 Smart Autodiscovery**: Point Parq at any Parquet file; it automatically detects column types, identifies media paths, and parses datetime formats.
- **📁 Directory Autodiscovery**: Run without a config file and Parq will automatically scan the current directory for all `.parquet` files.
- **🖼️ Media Probing**: Automatically extracts image dimensions, aspect ratios, and file sizes from path columns for visual confirmation.
- **⚡ Advanced Search & Filtering**: Full-text search with boolean operators (`AND`, `OR`, `-exclude`, `(group)`), `"exact phrases"`, inline column/media modifiers (`prompt:..`, `name:..`, `path:..`, `subdir:..`, `ext:png,jpg`, `aspect:16:9`, `has:image`), a collapsible Advanced Search & Filters panel with removable filter chips, and contextual match snippets.
- **📝 Inline Editing**: Edit string columns directly in the UI and safely persist changes back to the original Parquet file.
- **🔗 Path Remapping**: Use regex rules to reconnect media paths inside your Parquet to local or remote mount points at runtime without mutating the database.
- **🔄 Live Refresh**: Refresh the parquet file list dynamically without a full page reload.
- **🎨 Editorial Theme**: A beautiful, professional interface using premium serif/sans-serif typography and a tailored dark mode palette.
- **📦 Containerized Deployments**: Self-contained multi-stage Docker build — the binary embeds all frontend assets via Go's `//go:embed`, so the runtime image needs no external static files.

---

## 🐳 Running with Docker

Parq ships as a **single self-contained binary** — the React frontend is compiled to static assets by Vite, then embedded directly into the Go binary at build time via `//go:embed`. The runtime Docker image contains only the binary and CA certificates; no external static files are needed.

### 1. Building the Docker Image

You can build the Docker image locally from the repository root:

```bash
docker build -t parq .
```

Alternatively, if you have `make` installed, use the provided shortcut:

```bash
make docker
```

### 2. Running the Docker Container

Once built, you can run the Parq container in different modes depending on your configuration requirements.

#### Option A: Zero-Config Directory Autodiscovery (Recommended)
Mount your local data directory containing `.parquet` files. Parq will scan the folder and expose all found datasets:

```bash
docker run -d \
  -p 8080:8080 \
  -v /path/to/your/data:/data \
  parq -parquet-dir /data
```

#### Option B: Config-Driven Multi-File Setup
Mount your data directory along with a pre-generated `parqs.json` configuration file:

```bash
docker run -d \
  -p 8080:8080 \
  -v /path/to/your/data:/data \
  parq -config /data/parqs.json
```

#### Option C: Single Parquet File
Serve a single target parquet file directly:

```bash
docker run -d \
  -p 8080:8080 \
  -v /path/to/your/data:/data \
  parq -parquet /data/my_dataset.parquet
```

Visit `http://localhost:8080` in your web browser to explore your datasets.

---

## ☸️ Running with Docker Compose

For more complex environments or persistent environments, use the provided `docker-compose.yml`. 

1. Prepare your local directory structure:
   ```bash
   mkdir -p data
   # Place your parquet files and/or parqs.json configuration in the ./data directory
   ```
2. Start the service in the background:
   ```bash
   docker compose up -d --build
   ```
3. Open `http://localhost:8080`.

To configure the container via Docker Compose, modify the environment variables and volume mounts in `docker-compose.yml`:

```yaml
services:
  parq:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./data:/data:ro
      - ./schema.json:/schema.json
    environment:
      - PORT=8080
      - PARQ_PARQUET=/data/vision_ai.parquet
      - PARQ_SCHEMA=/schema.json
      - PARQ_CORS_ORIGINS=*
    restart: unless-stopped
```

---

## ⚙️ Configuration (`parqs.json`)

Define how each Parquet file should be processed and displayed in the UI. If a file does not have explicit `columns`, Parq will run an autodiscovery scan on it at startup.

### Example Configuration

```jsonc
{
  "parquets": [
    // Zero-config entry (autodiscover columns at runtime)
    { 
      "path": "/data/vision_ai.parquet",
      "name": "Vision AI Dataset" 
    },

    // Explicit config for granular field control
    {
      "path": "/data/metadata.parquet",
      "name": "High Res Metadata",
      "columns": [
        {
          "name": "image_path",
          "type": "path",
          "label": "Source Image",
          "probe_dimensions": true,
          "remap": [
            { "pattern": "^/old/mnt/(.+)$", "replace": "/data/new/$1" }
          ]
        },
        {
          "name": "prompt",
          "type": "string",
          "label": "AI Prompt",
          "searchable": true,
          "editable": true
        },
        {
          "name": "rating",
          "type": "int",
          "label": "Quality Score",
          "sortable": true
        }
      ],
      "default_sort": { "column": "rating", "order": "desc" },
      "thumbnail": { "column": "image_path", "max_size": 300, "format": "webp" },
      "pagination": { "default_page_size": 20, "page_size_options": [10, 20, 50, 100] }
    }
  ]
}
```

### Config Parameter Schema

| Field | Type | Description |
|-------|------|-------------|
| `path` | `string` | Absolute path to the `.parquet` file. |
| `name` | `string` | *(Optional)* Custom label in the UI dataset dropdown. Defaults to the filename without extension. |
| `columns` | `array` | *(Optional)* Column specifications. If omitted, schema autodiscovery is run at startup. |
| `default_sort` | `object` | Defines default sort field and direction (e.g. `{"column": "id", "order": "desc"}`). |
| `pagination` | `object` | Configures default page sizes (e.g. `{"default_page_size": 10, "page_size_options": [5, 10, 20]}`). |
| `thumbnail` | `object` | Specifies which column is used for generating card previews. |

---

## 🛠️ CLI Tool: `parq discover`

The Parq binary includes a CLI tool that automatically analyzes Parquet files to generate valid `parqs.json` structures, removing the need to write configuration files by hand.

### Single File Discovery
Analyze a single parquet file and output its configuration schema to `stdout`:
```bash
go run main.go discover --parquet /data/file.parquet
```

### Batch Directory Scanning
Scan a folder for all parquet files and output a unified `parqs.json` config:
```bash
go run main.go discover --dir /data/ --output /data/parqs.json
```

### Mixed Selection
```bash
go run main.go discover --parquet /data/a.parquet --dir /data/subdir/
```

---

## 🔍 Advanced Features

### Path Remapping
Parquet datasets often contain absolute file paths referencing machines where they were created. Path remapping allows you to rewrite these paths dynamically at runtime using Regex match rules.

**Example rule:**
```json
{
  "pattern": "^/mnt/storage/images/(.+)$",
  "replace": "/local/data/mount/$1"
}
```
If the column contains `/mnt/storage/images/cat_001.png`, the backend will resolve and serve the file from `/local/data/mount/cat_001.png`.

### Smart Search Engine
The search bar (in the top Navbar) and the collapsible **Filters** panel support boolean logic, exact phrases, and inline modifiers against all columns marked as `"searchable": true`:

| Operator / Modifier | Description | Example |
|---------------------|-------------|---------|
| `word1 word2` | **AND**: Both words must exist in the record (implicit). | `forest snow` |
| `word1 OR word2` | **OR**: Either word can exist in the record. | `forest OR desert` |
| `"exact phrase"` | **Phrase**: Matches the exact quoted substring. | `"golden hour"` |
| `-word` | **NOT**: Exclude records containing this word or phrase. | `forest -snow` |
| `( ... )` | **Grouping**: Control operator precedence. | `(forest OR mountain) -snow` |
| `<col>:value` | **Column filter**: Match a specific schema column (e.g. `prompt:`, `model:`). | `prompt:"cyberpunk city"` |
| `name:value` / `path:value` | **Path filters**: Filter by filename or full file path. | `name:0001 path:outputs/2026` |
| `subdir:value` | **Subfolder**: Filter by directory path segment. | `subdir:2026` |
| `ext:png,jpg` / `type:webp` | **File extension**: Filter by one or more media extensions. | `ext:png,webp` |
| `aspect:value` | **Aspect ratio**: `square`, `portrait`, `landscape`, or `W:H` (e.g. `16:9`). | `aspect:16:9` |
| `has:image` / `-has:image` | **Image presence**: Require valid/missing probed image files. | `has:image` |
| `has:<col>` / `-has:<col>` | **Column presence**: Require non-empty or empty column values. | `has:prompt` |

The backend uses a **two-phase filtering pipeline**:
1. **Phase 1 (In-memory)**: Evaluates column filters, paths, extensions, dates, and boolean expressions with zero disk I/O, annotating `matched_fields` and contextual `snippet` previews.
2. **Phase 2 (Parallel image probing)**: When image-level filters (`aspect`, `minSize`, `maxSize`, `hasImage`) are active, candidate files are probed in parallel via a bounded worker pool and cached in memory. When inactive, only the paginated slice is probed.

---

## 👩‍💻 Local Development

### Prerequisites
- **Go** 1.25+
- **Node.js** 22+

### Building from Source

The `make build` target produces a self-contained binary:

```bash
make build
```

This runs two stages in order:
1. **Frontend build** — `cd web && npm run build` compiles TSX/React via Vite into `web/dist/`.
2. **Go build** — `go build` compiles the server, embedding `web/dist/` into the binary via `//go:embed all:dist` in `web/embed.go`.

The resulting `./parq` binary contains both the Go server and all frontend assets. No external files are needed at runtime.

```bash
./parq -parquet-dir /data
```

### Setup Steps
1. Clone this repository.
2. Initialize project dependencies:
   ```bash
   go mod tidy
   cd web && npm install
   ```
3. Generate a testing configuration:
   ```bash
   cd ..
   go run main.go discover --dir ./testdata/ --output parqs.json
   ```
4. Start the Go API server in hot-reload mode:
   ```bash
   go run main.go -config ./parqs.json -addr :8080
   ```
   By default the server serves the **embedded** frontend assets baked in at compile time. During development, pass `-static-dir ./web/dist` to serve from disk instead so you can rebuild the frontend without recompiling Go.
5. In a separate terminal, launch the Vite development server:
   ```bash
   cd web && npm run dev
   ```
6. Open your browser to the Vite server address (usually `http://localhost:5173`). The Vite dev server proxies API requests to the Go backend on `:8080`.

---

## 🏗️ Architecture

```
   ┌────────────────────────────────────────────────────────┐
   │                       WEB BROWSER                      │
   │   ┌────────────────────────────────────────────────┐   │
   │   │                    React SPA                   │   │
   │   │  (Vite, React 18, TanStack Query, BlueprintJS) │   │
   │   └───────────────┬───────────────────▲────────────┘   │
   └───────────────────┼───────────────────┼────────────────┘
                       │ HTTP/JSON Requests│ Serve Static Files / Images
                       ▼                   │
   ┌────────────────────────────────────────────────────────┐
   │                       GO BACKEND                       │
   │   ┌────────────────────────────────────────────────┐   │
   │   │                 api.NewRouter                  │   │
   │   └───────────────────────┬────────────────────────┘   │
   │                           ▼                            │
   │   ┌────────────────────────────────────────────────┐   │
   │   │                 store.MultiStore               │   │
   │   │   Holds MemoryStores & Configs per Parquet     │   │
   │   └───────────────┬───────────────────▲────────────┘   │
   │                   │ Read/Write        │ File Watcher   │
   │                   ▼                   │ (fsnotify)     │
   └───────────────────┼───────────────────┼────────────────┘
                       ▼                   │
               [ *.parquet files ] ────────┘
```

- **Backend**: Go REST API. High-performance parquet reader/writer driven by the `parquet-go` engine. File modification watcher (`fsnotify`) automatically reloads data stores on file changes. Frontend assets are embedded into the binary at compile time via `//go:embed` — no external files required at runtime.
- **Frontend**: Dense React 18 Single-Page Application optimized for high-volume metadata analysis. Uses BlueprintJS for interface grids and TanStack Query for caching and syncing. Compiled by Vite to `web/dist/`, then baked into the Go binary.
- **Search System**: Recursive descent parser building Abstract Syntax Trees (ASTs) for fast boolean queries inside memory stores.

---

## 📋 API Reference

The backend exposes a developer-friendly HTTP API:

| Endpoint | Method | Query Parameters | Description |
|----------|--------|------------------|-------------|
| `/api/parquets` | `GET` | — | Returns list of all available Parquet identifiers. |
| `/api/schema` | `GET` | `parquet=<name>` | Retrieves column schemas for the specified parquet. |
| `/api/meta` | `GET` | `parquet=<name>` | Fetches dataset properties, row count, and config parameters. |
| `/api/rows` | `GET` | `parquet=<name>&q=<query>&fields=<cols>&name=<f>&pathFilter=<p>&ext=<exts>&aspect=<r>&minSize=<b>&maxSize=<b>&fromDate=<d>&toDate=<d>&hasImage=<bool>&col.<name>=<v>&subdir=<s>&sort=<col>&order=<asc/desc>&page=<n>&size=<n>` | Queries, filters (two-phase), sorts, and paginates rows. Also accepts legacy `search` and `search_col` parameters. |
| `/api/rows/{idx}` | `GET` | `parquet=<name>` | Retrieves a single row by index. |
| `/api/rows/{idx}` | `PUT` | `parquet=<name>` | Updates columns in a row and saves to disk. |
| `/api/file` | `GET` | `parquet=<name>&column=<col>&path=<file_path>&dl=<1/0>` | Serves or downloads a local file referenced in a path column. |
| `/api/thumbnail` | `GET` | `parquet=<name>&column=<col>&path=<file_path>` | Generates a cached scaled down thumbnail image. |
| `/api/stats` | `GET` | `parquet=<name>&column=<col>` | Computes value distributions for a given column. |
| `/api/discover` | `POST` | — | Triggers autodiscovery scan for a submitted path. |

---

## ⚙️ Configuration Reference

### Command-Line Server Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-config` | `./parqs.json` | Path to the multi-parquet JSON configuration. |
| `-addr` | `:8080` | Bind address for the server. |
| `-base-path` | `/` | URL prefix when running behind a reverse proxy. |
| `-static-dir` | *(embedded)* | Path to compiled React assets on disk. Overrides the embedded frontend; useful during development. |
| `-cors-origins` | `*` | Allowed CORS origins for browser access. |
| `-auto-discover` | `false` | Enable startup scanning if config file is absent. |
| `-parquet` | — | Specify a single parquet file path. |
| `-parquet-dir` | — | Directory path to scan for all `.parquet` files. |

### Environment Variables

If command-line flags are not explicitly passed, the server falls back to these environment variables:

| Variable | Fallback Target | Description |
|----------|-----------------|-------------|
| `PORT` | `-addr` | Alternative to define the listening port. |
| `CONFIG_PATH` | `-config` | Path to the parquet config file. |
| `PARQ_SCHEMA` | `-schema` | Legacy schema config file path. |
| `PARQ_CORS_ORIGINS` | `-cors-origins` | Allowed CORS origins list. |
| `PARQ_PARQUET` | `-parquet` | Target parquet file path. |

---

## 📄 License

This project is licensed under the MIT License. See [LICENSE](LICENSE) for details.
