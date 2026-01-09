# Multi-Service File Storage & Search Platform

## 📌 Overview

This project is a **microservices-based file storage and search platform** with authentication, user management, file deduplication, full-text search, quotas, public file listing, and admin controls.

It is containerized using **Docker Compose** and provides a complete system including frontend, backend services, and supporting databases.

---

## 🚀 Features

- 🔑 **Authentication & Profiles** – JWT-based login/registration with user profiles and default quotas
- 📂 **File Upload & Deduplication** – Efficient storage with SHA-256 deduplication and per-user stats
- 🔎 **Search Service** – Elasticsearch-backed full-text and metadata search with filters
- 👤 **User Service** – Manage profiles, quotas, and settings
- 🛡 **Admin Service** – System stats, user management, quota updates, and file control
- 🌍 **Public File Service** – Browse files marked public with uploader info enrichment
- 💻 **Frontend** – React + TypeScript UI consuming backend APIs
- **Architecture Style**: Microservices, containerized via Docker Compose

---

## ⚙️ Technologies

- **Backend**: Go 1.25, Gin, Gorilla Mux, pgx/pg, bcrypt, uuid, CORS middleware
- **Search**: Elasticsearch 8, go-elasticsearch v8, esapi
- **Frontend**: React, TypeScript, Axios, React Router, Vite
- **Containerization**: Docker, Docker Compose
- **Database**: PostgreSQL 15

---

## 🗂 Entities & Data Models

### Users (`users`)
- Fields: `id`, `email`, `name`, `password_hash`, `role`, `created_at`, `updated_at`, `is_active`
- Relationships: referenced by `user_profiles`, `user_quotas`, `user_files`

### User Profiles (`user_profiles`)
- Fields: `user_id`, `full_name`, `storage_stats (json)`, `settings (json)`, `created_at`, `updated_at`

### User Quotas (`user_quotas`)
- Fields: `user_id`, `max_storage_bytes`, `used_storage_bytes`, `updated_at`

### File Contents (`file_contents`)
- Fields: `id`, `sha256_hash`, `size`, `created_at`, `reference_count`
- Purpose: physical content unit for deduplication

### User Files (`user_files`)
- Fields: `id`, `user_id`, `file_content_id`, `original_name`, `mime_type`, `uploaded_at`, `is_public`, `download_count`

### Search Index `files`
- Fields: `id`, `user_id`, `filename`, `original_name`, `mime_type`, `size`, `uploaded_at`, `is_public`, `uploader_name`, `tags`, `content`

---

## 🔌 Microservices / Modules

- **Auth Service**: Handles register/login, JWT issuance, profile retrieval; calls user-service to create profile/quota post-registration
- **Upload Service**: Uploads user files with SHA-256 deduplication and updates reference count if file is already present; list/get/delete files; serve downloads; toggle public access; internal APIs for storage usage and public file list
- **Search Service**: Authenticated search with filters; internal index/delete APIs; backed by Elasticsearch
- **User Service**: User profile retrieval/update, quotas, settings; internal APIs for profile creation and batch fetch to show multiple user uploads on Home page
- **Admin Service**: Admin-only: system stats, users CRUD, file listing/deletion, quota management, integrated to provide analysis & system statistics
- **Public File Service**: Public listing of files enriched with uploader info

---

## 🌐 API Endpoints

### Auth Service (8081)
- `POST /api/auth/register` – register user
- `POST /api/auth/login` – login user
- `GET /api/auth/profile` – get profile by token
- `GET /api/auth/validate` – validate token

### Upload Service (8080)
- Public: `GET /public/files/{id}`, `GET /public/download/{id}`
- Internal: `GET /internal/users/{userID}/storage`, `GET /internal/files/public`
- Authenticated: `GET /api/files`, `POST /api/files`, `GET /api/files/{id}`, `GET /api/files/{id}/download`, `DELETE /api/files/{id}`, `PATCH /api/files/{id}/share`, `GET /api/stats`

### Search Service (8083)
- `GET /health`
- `GET /api/search`
- Internal: `POST /internal/search/index`, `DELETE /internal/search/:id`

### User Service (8082)
- Internal: `POST /internal/users/profile`, `GET /internal/users/batch?ids=`
- Authenticated: `GET /api/users/profile`, `PUT /api/users/profile`, `GET /api/users/quota`, `GET /api/users/quota/validate`, `GET /api/users/stats`, `PUT /api/users/settings`

### Admin Service (8084)
- `GET /api/admin/stats`, `GET /api/admin/users`, `POST /api/admin/users`, `PUT /api/admin/users/:id`, `DELETE /api/admin/users/:id`
- Files: `GET /api/admin/files`, `DELETE /api/admin/files/:id`
- Quotas: `GET /api/admin/users/:id/quota`, `PUT /api/admin/users/:id/quota`

### Public File Service (8085)
- `GET /public-files` – list public files with uploader info

---

## 🔐 Security & Authentication

- JWT issued by auth-service
- All backend services validate JWT
- Most of the routes require **Authorization : Bearer < USER_TOKEN >** Header for secure validation 
- Admin routes protected by `AdminAuthMiddleware`
- File ownership enforced at repository level
- Internal endpoints require `X-Internal-Request: true`
- Secure password hashing with bcrypt

---

## 🐳 Dockerization & Deployment

- `docker-compose.yml` brings up:
    - PostgreSQL 15
    - Elasticsearch 8.11.0
    - Backend services (`auth-service`, `upload-service`, `search-service`, `user-service`, `admin-service`, `public-file-service`)
    - Frontend (React/Vite)
- Volumes: `elastic_data`, `postgres_data`, `upload_data`
- Networks: `app-network` (bridge)

---

## 🛠️ Local Setup & How to Run

### Prerequisites
- [Docker](https://www.docker.com/products/docker-desktop/) and Docker Compose
- Node.js (for frontend)
- Code editor (e.g., VS Code)

### Step 1: Clone the Repository
```bash
git clone https://github.com/BalkanID-University/vit-2026-capstone-internship-hiring-task-pratyush2905
cd vit-2026-capstone-internship-hiring-task-pratyush2905
```

### Step 2: Build and Run Services
```bash
docker compose up --build
```

**Services:**
- search-service: 8083
- auth-service: 8081
- user-service: 8082
- upload-service: 8080
- admin-service: 8084
- public-file-service: 8085
- PostgreSQL: 5432
- Elasticsearch: 9200

**Note:** Ensure these ports are free.

### Step 3: Verify Container Status
After building, check if all containers are running:
```bash
docker ps -a
```

If any containers are not running (showing status other than "Up"), restart them:
```bash
docker compose up -d
```

### Step 4: Database Setup Verification
Connect to PostgreSQL and verify tables are created:

1. **Get PostgreSQL container ID:**
```bash
docker ps -a
```

2. **Connect to PostgreSQL:**
```bash
docker exec -it <postgres_container_id> psql -U postgres
```

3. **Connect to database and check tables:**
```sql
\c file_service;
\dt
```

4. **If tables are missing, run initialization scripts:**
```sql
-- Copy and paste the contents of db-init/initdb.sql here
-- Then run the create_admin.sql script to create admin user
```

**Admin User Credentials:**
- Email: `admin@system.com`
- Password: `password`

### Step 5: Run Frontend
```bash
cd frontend
npm install
npm run dev
```

Access frontend at **http://localhost:5173**

### Step 6: Access Services
- Backend APIs: ports 8080–8085
- Elasticsearch: http://localhost:9200
- PostgreSQL: postgres/postgres on port 5432, DB file_service

### Shutting Down
```bash
docker compose down
```

---

## ⚠️ Troubleshooting & Cautions

### Step-by-Step Container Verification

**After running `docker compose up --build`, always verify all containers are running properly:**

1. **Check container status:**
```bash
docker ps -a
```

2. **Expected output should show all services with STATUS "Up":**
```
CONTAINER ID   IMAGE                          STATUS         PORTS
abc123        auth-service:latest            Up 2 minutes   0.0.0.0:8081->8081/tcp
def456        upload-service:latest          Up 2 minutes   0.0.0.0:8080->8080/tcp
ghi789        search-service:latest          Up 2 minutes   0.0.0.0:8083->8083/tcp
jkl012        user-service:latest            Up 2 minutes   0.0.0.0:8082->8082/tcp
mno345        admin-service:latest           Up 2 minutes   0.0.0.0:8084->8084/tcp
pqr678        public-file-service:latest     Up 2 minutes   0.0.0.0:8085->8085/tcp
stu901        postgres:15                    Up 2 minutes   0.0.0.0:5432->5432/tcp
vwx234        elasticsearch:8.11.0           Up 2 minutes   0.0.0.0:9200->9200/tcp
```

3. **If any container shows STATUS other than "Up" (like "Exited", "Restarting", "Created"):**
```bash
# Restart the entire stack in detached mode
docker compose up -d

# Or check specific service logs
docker compose logs <service-name>

# Example: Check why elasticsearch failed
docker compose logs elasticsearch
```

### Database Setup Verification (CRITICAL STEP)

**PostgreSQL tables must be created manually if not auto-initialized:**

1. **Get PostgreSQL container ID:**
```bash
docker ps -a
# Look for the postgres:15 image and copy its CONTAINER ID
```

2. **Connect to PostgreSQL instance:**
```bash
docker exec -it <postgres_container_id> psql -U postgres
# Example: docker exec -it stu901 psql -U postgres
```

3. **Enter PostgreSQL shell and connect to database:**
```sql
\c file_service;
```

4. **Check if tables exist:**
```sql
\dt
```

5. **Expected output should show all tables:**
```
            List of relations
 Schema |     Name      | Type  | Owner 
--------+---------------+-------+-------
 public | file_contents | table | postgres
 public | user_files    | table | postgres
 public | user_profiles | table | postgres
 public | user_quotas   | table | postgres
 public | users         | table | postgres
```

6. **If no tables are found (empty list), manually initialize database:**

**Option A: Run the init script directly:**
```bash
# From your project root directory
docker exec -i <postgres_container_id> psql -U postgres -d file_service < db-init/initdb.sql
```

**Option B: Manual copy-paste in psql shell:**
```sql
-- Copy the entire content from db-init/initdb.sql and paste in psql shell
-- This will create all tables and schema

-- Then run the admin creation script
-- Copy content from db-init/create_admin.sql and execute
```

7. **Verify admin user creation:**
```sql
SELECT email, role FROM users WHERE role = 'admin';
```
**Expected output:**
```
      email       | role 
------------------+------
 admin@system.com | admin
```

### Common Issues and Solutions

**Issue 1: Elasticsearch fails to start**
```bash
# Check logs
docker compose logs elasticsearch

# Solution: Increase memory allocation in docker-compose.yml
environment:
  - ES_JAVA_OPTS=-Xms1g -Xmx1g  # Increase from 512m to 1g
```

**Issue 2: Port conflicts**
```bash
# Check what's using the ports
netstat -tulpn | grep :8080
netstat -tulpn | grep :5432
netstat -tulpn | grep :9200

# Solution: Stop conflicting services or change ports in docker-compose.yml
```

**Issue 3: Database connection errors**
```bash
# Check if PostgreSQL is accepting connections
docker exec -it <postgres_container_id> pg_isready

# Wait for services to stabilize (30-60 seconds after startup)
sleep 60
```

**Issue 4: Missing admin user for admin panel access**
```sql
-- Manual admin creation if automated script failed
INSERT INTO users (id, email, name, password_hash, role, is_active) 
VALUES (gen_random_uuid(), 'admin@system.com', 'System Admin', 
'$2a$10$92IXUNpkjO0rOQ5byMi.Ye4oKoEa3Ro9llC/.og/at2.uheWG/igi', 
'admin', true);

-- Password: "password"
```

**Issue 5: File upload failures**
```bash
# Check upload service storage permissions
docker compose exec upload-service ls -la /app/uploads

# Check user quota settings in database
docker exec -it <postgres_container_id> psql -U postgres -d file_service -c "SELECT * FROM user_quotas;"
```

### Service Dependency Wait Times

**After `docker compose up --build`, wait for services in this order:**
1. **PostgreSQL** (5-10 seconds to be ready)
2. **Elasticsearch** (15-30 seconds to initialize)
3. **Auth Service** (depends on PostgreSQL)
4. **User Service** (depends on Auth + PostgreSQL)
5. **Upload Service** (depends on all above + Search)
6. **Other services** (should start within 60 seconds total)

**Check service health:**
```bash
# Check Elasticsearch
curl http://localhost:9200/_cluster/health

# Check PostgreSQL
docker exec -it <postgres_container_id> pg_isready

# Check individual services
curl http://localhost:8081/health
curl http://localhost:8083/health
```

### Data Persistence Notes

- **Volumes persist between restarts**: Uploaded files and database data survive container restarts
- **To completely reset**: `docker compose down -v` (⚠️ This deletes all data)
- **Backup important files** before running volume cleanup commands

Following these troubleshooting steps ensures all components are properly initialized before testing the application.

## 🧪 Local API Testing (Postman)

### Register
```http
POST http://localhost:8081/api/auth/register
Content-Type: application/json

{
    "name": "Test User",
    "email": "test@example.com",
    "password": "password123"
}
```

### Login
```http
POST http://localhost:8081/api/auth/login
Content-Type: application/json

{
    "email": "test@example.com",
    "password": "password123"
}
```

*Note: Copy JWT token from response for authenticated requests*

### List Files
```http
GET http://localhost:8080/api/files
Authorization: Bearer <JWT_TOKEN>
```

**This pattern applies to all authenticated endpoints.**

---
