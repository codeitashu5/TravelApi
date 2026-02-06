# Travel Routes API

A Go API that merges route data from XML and JSON sources and filters results based on query parameters.

## Project Structure

```
.
├── main.go           # API server with merge & filter logic
├── go.mod
├── models/
│   └── models.go     # Route data structures
├── sources/
│   ├── xml_source.go # Reads & parses XML routes
│   ├── json_source.go# Reads & parses JSON routes
│   └── converter.go  # Converts to common model
└── data/
    ├── routes.xml    # XML route data
    └── routes.json   # JSON route data
```

## Route Data Fields

Each route contains:
- `id` - Unique identifier
- `start_destination` - Origin city
- `end_destination` - Destination city
- `start_time` - Departure time (RFC3339)
- `end_time` - Arrival time (RFC3339)
- `price` - Ticket price

## API Endpoint

### GET /routes

Returns merged routes from both XML and JSON sources, optionally filtered by query parameters.

**Query Parameters:**
| Parameter          | Description                        |
|--------------------|------------------------------------|
| `start_destination`| Filter by origin (case-insensitive)|
| `end_destination`  | Filter by destination              |
| `start_time`       | Routes starting on/after this time |
| `end_time`         | Routes ending on/before this time  |

**Examples:**

```bash
# All routes
curl "http://localhost:8080/routes"

# New York to Boston only
curl "http://localhost:8080/routes?start_destination=New%20York&end_destination=Boston"

# Routes starting after 10:00
curl "http://localhost:8080/routes?start_time=2025-02-06T10:00:00Z"

# Routes ending before 18:00
curl "http://localhost:8080/routes?end_time=2025-02-06T18:00:00Z"

# Combined filters
curl "http://localhost:8080/routes?start_destination=New%20York&end_destination=Boston&start_time=2025-02-06T08:00:00Z&end_time=2025-02-06T20:00:00Z"
```

## Run

```bash
go run .
```

Server runs at http://localhost:8080
