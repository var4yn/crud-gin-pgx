# Example CRUD in Go with Gin & PGX (PostgreSQL)

This is a simple example of a CRUD API written in **Go**, using:

- [Gin](https://github.com/gin-gonic/gin) — web framework  
- [PGX](https://github.com/jackc/pgx) — PostgreSQL driver & pool

It demonstrates how to perform basic **Create, Read, Update, Delete** operations on a `users` table in **PostgreSQL**.

## PostgreSQL Table
```
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    useds INT NOT NULL
)
```

## Model
```
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Useds int    `json:"useds"`
}
```


## API Endpoints

### 1. Create User
**POST** /users/  

**Body (JSON):**
{
  "name": "Piter"
}

**Response (201 Created):**
{
  "id": 1,
  "name": "Piter",
  "useds": 0
}

### 2. Get User

**GET** /users/:id  

**Response (200 OK):**
{
  "id": 1,
  "name": "Piter",
  "useds": 0
}

### 3. Update User

**PUT** /users/:id

**Body (JSON):**
{
  "name": "New Name"
}

**Response (200 OK):**
{
  "id": 1,
  "name": "New Name",
  "useds": 0
}

### 4. Delete User

**DELETE** /users/:id 

**Response (200 OK):**
{
  "status": "deleted"
}

### 5. Get All Users

**GET** /users/  

**Response (200 OK):**
[
  {
    "id": 1,
    "name": "Piter",
    "useds": 0
  },
  {
    "id": 2,
    "name": "Viktor",
    "useds": 3
  }
]

### 6. Increment User `useds`

**PUT** /users/:id/increment  

**Response (200 OK):**
{
  "id": 1,
  "name": "Piter",
  "useds": 1
}