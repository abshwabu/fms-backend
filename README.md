# Finance Management System (FMS) - Backend API

**Developed by Team 9**

The Finance Management System (FMS) is a backend service that centralizes budgeting, cash requests, expense tracking, and reporting. This repository implements a Clean Architecture approach with clearly separated layers (Domain, Usecases, Repositories, Delivery, Infrastructure).

---

## Quick summary

- Language: Go
- Router: Gorilla Mux
- Database: MongoDB
- Auth: JWT
- Logging: Middleware-based logging to `go.log`
- Server default port: 8081

---

## Getting started (short)

1. Ensure MongoDB is running (default: mongodb://localhost:27017).
2. From the project root:

```bash
go mod tidy
go run main.go
```

Server listens on http://localhost:8081 by default.
Access logs are automatically written to `go.log` in the root directory.

---

## Authentication

Protected endpoints require an Authorization header:

```
Authorization: Bearer <JWT_TOKEN>
Content-Type: application/json
```

---

## API Endpoints & Payloads

Below is a reference for the HTTP endpoints implemented in this backend, the expected request payloads, and notes about authentication and responses.

### 1) Users & Authentication

- POST /users/register
  - Description: Register a new user
  - Auth: No
  - Request JSON:
    ```json
    {
      "name": "Alice Example",
      "email": "alice@example.com",
      "password": "secret-password",
      "department": "HR"
    }
    ```
  - Notes: Registration is restricted to the `Staff` role by default.
  - Response: Created user (without password hash)

- POST /users/login
  - Description: Login and return JWT
  - Auth: No
  - Request JSON:
    ```json
    { "email": "alice@example.com", "password": "secret-password" }
    ```
  - Response:
    ```json
    { "token": "<JWT_TOKEN>" }
    ```

- GET /users/profile
  - Description: Get current authenticated user profile
  - Auth: Yes (Bearer token)
  - Response: user object

- GET /users
  - Description: List users (administrative)
  - Auth: Yes (Admin role required)

---

### 2) Budgets

- POST /budgets
  - Description: Create a budget request
  - Auth: Yes
  - Request JSON (example):
    ```json
    {
      "department": "HR",
      "title": "Q2 Training Budget",
      "amount": 5000.00,
      "period_start": "2025-04-01T00:00:00Z",
      "period_end": "2025-06-30T23:59:59Z"
    }
    ```
  - Notes: Newly created budgets default to status `pending`. Some server fields (id, timestamps, remaining_balance, spent_amount) are assigned on creation.

- GET /budgets
  - Description: List all budgets
  - Auth: Yes

- GET /budgets/{id}
  - Description: Get budget details
  - Auth: Yes

- GET /budgets/{id}/summary
  - Description: Budget usage summary
  - Auth: Yes
  - Response (example):
    ```json
    {
      "id": "603...",
      "department": "HR",
      "title": "Q2 Training Budget",
      "amount": 5000.00,
      "spent_amount": 1200.00,
      "remaining_balance": 3800.00,
      "status": "approved",
      "period_start": "2025-04-01T00:00:00Z",
      "period_end": "2025-06-30T23:59:59Z"
    }
    ```

- PATCH /budgets/{id}/approve
  - Description: Approve a budget (Finance or Admin role required)
  - Auth: Yes
  - Body: none
  - Notes: Approver recorded from JWT claims.

---

### 3) Cash Requests

- POST /cash-requests
  - Description: Submit a cash request (linked to a budget)
  - Auth: Yes
  - Request JSON:
    ```json
    {
      "budget_id": "603...",
      "amount": 250.00,
      "description": "Training materials"
    }
    ```
  - Notes: Server will set `user_id` based on JWT and initial status `pending`.

- GET /cash-requests
  - Description: List cash requests
  - Auth: Yes

- PATCH /cash-requests/{id}/approve
  - Description: Approve a cash request (Finance role required)
  - Auth: Yes
  - Body: none

- PATCH /cash-requests/{id}/disburse
  - Description: Mark an approved cash request as disbursed (Finance/Admin)
  - Auth: Yes
  - Body: none
  - Notes: Request must be `approved` before disbursement; disbursing user is recorded.

---

### 4) Expenses

- POST /expenses
  - Description: Create an expense record
  - Auth: Yes
  - Request JSON:
    ```json
    {
      "budget_id": "603...",
      "department": "HR",
      "amount": 120.50,
      "category": "Training",
      "description": "Purchase of projectors",
      "receipt_url": "" // optional
    }
    ```
  - Notes: Server sets `user_id` from JWT and starts with status `pending`.

- POST /expenses/{id}/receipts
  - Description: Upload a receipt file for an expense
  - Auth: Yes
  - Request: multipart/form-data with field `receipt` (file)
  - Response:
    ```json
    { "message": "Receipt uploaded", "receipt_url": "./uploads/<file>" }
    ```

- GET /expenses
  - Description: List expenses. Finance/Admin see all; Staff see their own.
  - Auth: Yes

- GET /expenses/{id}
  - Description: Get an expense by id
  - Auth: Yes

- PATCH /expenses/{id}/verify
  - Description: Verify (approve) or reject an expense (Finance/Admin only)
  - Auth: Yes
  - Request JSON:
    ```json
    { "action": "verify" }   // or { "action": "reject" }
    ```
  - Notes: When verifying, the system checks the linked budget's availability and deducts funds on success. If insufficient funds, a 409/Conflict is returned.

- GET /expenses/reports/summary
  - Description: Aggregate verified spending by category
  - Auth: Yes
  - Response: array of objects like `{ "_id": "Training", "total_amount": 1234.50, "count": 12 }`

---

## Logging & Auditing

The system maintains two types of logs:

1.  **Access Logs (`go.log`)**: Every HTTP request is logged with its timestamp, method, URI, status code, and processing duration.
2.  **Audit Logs (Stdout)**: Critical actions like database connections and security events are logged to stdout using the internal audit logger.

