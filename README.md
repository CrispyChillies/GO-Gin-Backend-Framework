# GO-Gin-Backend-Framework

A basic REST API built with the [Gin](https://github.com/gin-gonic/gin) framework in Go.

## Features

- Simple RESTful API structure
- Example public and private endpoints
- Basic authentication middleware
- Easy to extend for your own backend needs

## Getting Started

### Prerequisites

- Go 1.18 or newer installed

### Installation

Clone the repository:

```bash
git clone https://github.com/CrispyChillies/GO-Gin-Backend-Framework.git
cd GO-Gin-Backend-Framework
```

Install dependencies:

```bash
go mod tidy
```

### Running the Server

```bash
go run main.go
```

The server will start at [http://localhost:8080](http://localhost:8080).

## Example API Endpoints

### Public

- `GET /public/submissions`  
  Returns all submissions.

### Private (Requires Authorization header)

- `GET /private/submissions`  
  Returns submissions for a specific user.

- `POST /private/submissions`  
  Creates a new submission.  
  Example JSON body:
  ```json
  {
    "user_id": 101,
    "video": "video3.mp4",
    "result": "Pending"
  }
  ```

## Authentication

Private routes require an `Authorization` header:

```
Authorization: Bearer secret-token
```

## Project Structure

```
.
├── go.mod
├── main.go
└── internals
    ├── handlers
    ├── middleware
    └── models
```

##
