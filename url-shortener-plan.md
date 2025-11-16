# 📋 URL Shortener Project - Complete Implementation Plan

## 🎯 Project Overview
Build a URL shortener with analytics dashboard using:
- **Backend**: Go (Standard library `net/http` - minimal external dependencies)
- **Frontend**: React (Vite)
- **Database**: PostgreSQL (Render/Supabase/Neon free tier)
- **Cache**: Redis (Render/Upstash free tier)
- **Hosting**: Render (backend + PostgreSQL + Redis) + Vercel (frontend)

**Note**: This project prioritizes using Go's standard library (`net/http`, `encoding/json`, etc.) and minimizes external dependencies to only what's absolutely necessary (database drivers, Redis client, JWT, bcrypt).

---

## 📦 Phase 1: Prerequisites & Account Setup

### 1.1 Install Required Software

#### Go Installation
- [ ] Download Go from https://go.dev/dl/
- [ ] Install Go (Windows: use installer, verify with `go version`)
- [ ] Set up GOPATH if needed (usually auto-configured)
- [ ] Verify installation: `go version`

#### Node.js & npm Installation
- [ ] Download Node.js LTS from https://nodejs.org/
- [ ] Install Node.js (includes npm)
- [ ] Verify installation: `node --version` and `npm --version`

#### Git Installation
- [ ] Download Git from https://git-scm.com/downloads
- [ ] Install Git
- [ ] Configure Git: `git config --global user.name "Your Name"` and `git config --global user.email "your.email@example.com"`
- [ ] Verify: `git --version`

#### Code Editor
- [ ] Install VS Code (or your preferred editor)
- [ ] Install Go extension for VS Code
- [ ] Install ESLint extension for VS Code

### 1.2 Create Accounts (All Free)

#### GitHub Account
- [ ] Sign up at https://github.com
- [ ] Create a new repository: `url-shortener`
- [ ] Make it public or private (your choice)
- [ ] Clone locally: `git clone https://github.com/YOUR_USERNAME/url-shortener.git`

#### Render Account
- [ ] Sign up at https://render.com (use GitHub login)
- [ ] Verify email if required
- [ ] Note: Free tier gives 750 hours/month

#### Vercel Account
- [ ] Sign up at https://vercel.com (use GitHub login)
- [ ] Verify email if required
- [ ] Free tier is generous for React apps

#### Database Account (Choose One)

**Option A: Render PostgreSQL (Recommended - Same Platform)**
- [ ] Already have Render account from above
- [ ] Go to Render dashboard
- [ ] Click "New" → "PostgreSQL"
- [ ] Configure database:
  - Name: `url-shortener-db`
  - Region: Choose closest to your backend region
  - PostgreSQL Version: 15 or 16 (choose the latest stable version available)
  - Plan: Free (90 days, then $7/month)
- [ ] Copy Internal Database URL (for Render services) or External Database URL (for external access)
- [ ] Free tier: 90 days free, then $7/month (or use Supabase/Neon for free tier)

**Option B: Supabase (Free Tier)**
- [ ] Sign up at https://supabase.com
- [ ] Create new project
- [ ] Note project name and region
- [ ] Go to Settings → Database
- [ ] Copy connection string (you'll need this later)
- [ ] Free tier: 500MB database

**Option C: Neon (Free Tier)**
- [ ] Sign up at https://neon.tech
- [ ] Create new project
- [ ] Copy connection string
- [ ] Free tier: 0.5GB database

#### Redis Account (Choose One)

**Option A: Render Redis (Recommended - Same Platform)**
- [ ] Already have Render account from above
- [ ] Go to Render dashboard
- [ ] Click "New" → "Redis"
- [ ] Configure Redis:
  - Name: `url-shortener-redis`
  - Region: Choose closest to your backend region
  - Plan: Free (25MB maxmemory)
- [ ] Copy Internal Redis URL (for Render services) or External Redis URL (for external access)
- [ ] Free tier: 25MB maxmemory (or use Upstash for more generous free tier)

**Option B: Upstash (Free Tier)**
- [ ] Sign up at https://upstash.com
- [ ] Create new Redis database
- [ ] Choose region closest to your Render region
- [ ] Copy Redis URL (you'll need this later)
- [ ] Free tier: 10,000 commands/day

---

## 🏗️ Phase 2: Project Setup & Structure

### 2.1 Initialize Project Structure

```bash
# Navigate to your project directory
cd url-shortener

# Create directory structure
mkdir -p backend/cmd/server
mkdir -p backend/internal/handler
mkdir -p backend/internal/controller
mkdir -p backend/internal/entity
mkdir -p backend/internal/repository
mkdir -p backend/internal/middleware
mkdir -p backend/internal/router
mkdir -p backend/config
mkdir -p frontend/src/components
mkdir -p frontend/src/services
mkdir -p frontend/src/utils
```

### 2.2 Initialize Go Backend

```bash
cd backend
go mod init url-shortener/backend
```

**Install Minimal Go Dependencies (Only Essential):**
```bash
# Database driver (required for PostgreSQL)
go get github.com/jackc/pgx/v5
go get github.com/jackc/pgx/v5/stdlib

# Redis client (required for Redis caching)
go get github.com/redis/go-redis/v9

# JWT for authentication (standard library doesn't have JWT)
go get github.com/golang-jwt/jwt/v5

# Password hashing (standard library doesn't have bcrypt)
go get golang.org/x/crypto/bcrypt

# UUID generation (can use crypto/rand, but this is simpler)
go get github.com/google/uuid
```

**Note**: We're using Go's standard library for:
- HTTP server: `net/http` (no Gin framework)
- JSON: `encoding/json`
- Environment variables: `os.Getenv()` (no godotenv)
- CORS: Manual implementation with standard library
- URL parsing: `net/url`
- String operations: `strings`, `fmt`
- Database interface: `database/sql` (standard interface)
- Context: `context` package for request context
- Time: `time` package for timestamps
- Crypto: `crypto/rand` for random generation (UUID uses this)

**Why we keep these external dependencies:**
- `pgx`: PostgreSQL driver (required - standard library doesn't include DB drivers, pgx is actively maintained and more performant than lib/pq)
- `go-redis`: Redis client (required - standard library doesn't have Redis)
- `golang-jwt/jwt`: JWT implementation (standard library doesn't have JWT)
- `golang.org/x/crypto/bcrypt`: Password hashing (standard library doesn't have bcrypt)
- `google/uuid`: UUID generation (can use `crypto/rand` but this is simpler and standard)

**Total external dependencies: 5** (all essential, no framework dependencies)

### 2.3 Initialize React Frontend

```bash
cd ../frontend
npm create vite@latest . -- --template react
# Or if that doesn't work:
npm create vite@latest frontend -- --template react
```

**Install React Dependencies:**
```bash
cd frontend
npm install
npm install axios
npm install react-router-dom
npm install recharts  # For analytics charts
npm install date-fns  # For date formatting
```

---

## 💻 Phase 3: Backend Development

### 3.1 Database Schema Setup

**Create migration file or SQL script:**

```sql
-- Create links table
CREATE TABLE IF NOT EXISTS links (
    id SERIAL PRIMARY KEY,
    hash VARCHAR(10) UNIQUE NOT NULL,
    original_url TEXT NOT NULL,
    user_id INTEGER,
    created_at TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP,
    click_count INTEGER DEFAULT 0
);

-- Create analytics table
CREATE TABLE IF NOT EXISTS analytics (
    id SERIAL PRIMARY KEY,
    link_id INTEGER REFERENCES links(id) ON DELETE CASCADE,
    clicked_at TIMESTAMP DEFAULT NOW(),
    ip_address INET,
    user_agent TEXT,
    referrer TEXT,
    country VARCHAR(2)
);

-- Create users table (for authentication)
CREATE TABLE IF NOT EXISTS users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMP DEFAULT NOW()
);

-- Create indexes for performance
CREATE INDEX IF NOT EXISTS idx_links_hash ON links(hash);
CREATE INDEX IF NOT EXISTS idx_analytics_link_id ON analytics(link_id);
CREATE INDEX IF NOT EXISTS idx_analytics_clicked_at ON analytics(clicked_at);
CREATE INDEX IF NOT EXISTS idx_links_user_id ON links(user_id);
```

**Action Items:**
- [ ] Connect to your database (Render PostgreSQL/Supabase/Neon)
- [ ] Run the SQL script above
- [ ] Verify tables are created

### 3.2 Backend Code Structure

**Standard Library Approach:**
- Using `net/http` for HTTP server (no Gin framework)
- Using `http.ServeMux` or custom router for routing
- Using `encoding/json` for JSON parsing/encoding
- Using `os.Getenv()` for environment variables
- Manual CORS implementation
- Manual path parameter parsing

  **Files to create:**

  #### `backend/internal/router/router.go` (Optional - Simple Router)
  - [ ] Create a simple router struct to handle routing
  - [ ] Support for path parameters (e.g., `:hash`)
  - [ ] Support for HTTP methods (GET, POST, etc.)
  - [ ] Middleware support (chain of handlers)

  #### `backend/cmd/server/main.go`
  - [ ] Set up HTTP server using `net/http`
  - [ ] Set up database connection using `database/sql`
  - [ ] Set up Redis connection
  - [ ] Configure CORS middleware (manual implementation)
  - [ ] Register routes using custom router or `http.ServeMux`
  - [ ] Start server on PORT env variable using `http.ListenAndServe`

  #### `backend/internal/entity/link.go`
  - [ ] Define Link struct
  - [ ] Define Analytics struct
  - [ ] Define User struct

  #### `backend/internal/repository/postgres.go`
  - [ ] Database connection function using `database/sql` and `pgx/v5/stdlib`
  - [ ] Link CRUD operations using standard SQL queries
  - [ ] Analytics insertion
  - [ ] User authentication functions

  #### `backend/internal/repository/redis.go`
  - [ ] Redis connection function using `go-redis`
  - [ ] Cache get/set for redirects
  - [ ] Cache invalidation

  #### `backend/internal/controller/shorten_controller.go`
  - [ ] Business logic for URL shortening
  - [ ] URL validation using `net/url`
  - [ ] Hash generation logic
  - [ ] Orchestrate repository calls

  #### `backend/internal/controller/redirect_controller.go`
  - [ ] Business logic for redirects
  - [ ] Cache lookup logic
  - [ ] Analytics logging (async)

  #### `backend/internal/controller/analytics_controller.go`
  - [ ] Business logic for analytics
  - [ ] Data aggregation and formatting

  #### `backend/internal/controller/auth_controller.go`
  - [ ] Business logic for authentication
  - [ ] Password hashing using `bcrypt`
  - [ ] JWT token generation

  #### `backend/internal/handler/shorten.go`
  - [ ] HTTP handler for POST /api/shorten
  - [ ] Parse JSON using `encoding/json`
  - [ ] Call controller layer
  - [ ] Return JSON response using `encoding/json`

  #### `backend/internal/handler/redirect.go`
  - [ ] HTTP handler for GET /{hash}
  - [ ] Parse path parameters manually
  - [ ] Call controller layer
  - [ ] Return 302 redirect using `http.Redirect`

  #### `backend/internal/handler/analytics.go`
  - [ ] HTTP handler for GET /api/analytics/:hash
  - [ ] Parse path parameters
  - [ ] Call controller layer
  - [ ] Return JSON response

  #### `backend/internal/handler/auth.go`
  - [ ] HTTP handler for POST /api/register
  - [ ] HTTP handler for POST /api/login
  - [ ] Parse JSON request body
  - [ ] Call controller layer
  - [ ] Return JWT token in response

  #### `backend/internal/middleware/auth.go`
  - [ ] JWT validation middleware using standard `net/http` middleware pattern
  - [ ] Extract user from token
  - [ ] Add user to request context

  #### `backend/internal/middleware/cors.go`
  - [ ] CORS middleware implementation using standard library
  - [ ] Handle preflight OPTIONS requests
  - [ ] Set CORS headers manually (`Access-Control-Allow-Origin`, etc.)

#### `backend/config/config.go`
- [ ] Load environment variables using `os.Getenv()`
- [ ] Provide default values (e.g., PORT defaults to 8080)
- [ ] Validate required environment variables
- [ ] Return error if required vars are missing

#### `backend/.env.example` (Optional - for reference only)
- [ ] Create example env file with all required variables (for documentation)
- [ ] Note: We use `os.Getenv()` directly, not a .env file loader

#### `backend/go.mod` & `backend/go.sum`
- [ ] Already created, verify dependencies

**Action Items:**
- [ ] Create all files listed above
- [ ] Implement each handler
- [ ] Implement each controller
- [ ] Test locally with Postman/curl

### 3.3 Environment Variables (Backend)

**Note**: We'll use `os.Getenv()` from standard library instead of godotenv.

Set environment variables directly or create a simple config loader:

Create `backend/config/config.go`:
- [ ] Load environment variables using `os.Getenv()`
- [ ] Provide default values where appropriate
- [ ] Validate required environment variables

Environment variables needed:
```bash
# Set these in your shell or Render dashboard
export PORT=8080
export DATABASE_URL=your_database_connection_string
export REDIS_URL=your_redis_connection_string
export JWT_SECRET=your_random_secret_key_here
export CORS_ORIGIN=http://localhost:5173
```

**Action Items:**
- [ ] Create config package to load env vars
- [ ] Add all connection strings
- [ ] Generate JWT_SECRET (random string)
- [ ] For local development, set env vars in shell or use a simple .env loader (optional)

---

## 🎨 Phase 4: Frontend Development

### 4.1 Frontend Code Structure

**Files to create:**

#### `frontend/src/App.jsx`
- [ ] Set up React Router
- [ ] Define routes (/, /dashboard, /login, /register)
- [ ] Add navigation

#### `frontend/src/components/LinkForm.jsx`
- [ ] URL input form
- [ ] Submit to shorten endpoint
- [ ] Display short URL
- [ ] Copy to clipboard functionality

#### `frontend/src/components/Dashboard.jsx`
- [ ] List all user's shortened links
- [ ] Show click counts
- [ ] Link to analytics page

#### `frontend/src/components/AnalyticsChart.jsx`
- [ ] Display click statistics
- [ ] Time-series chart (using recharts)
- [ ] Click history table

#### `frontend/src/components/Login.jsx`
- [ ] Login form
- [ ] Store JWT token
- [ ] Redirect to dashboard

#### `frontend/src/components/Register.jsx`
- [ ] Registration form
- [ ] Password validation
- [ ] Auto-login after registration

#### `frontend/src/services/api.js`
- [ ] Axios instance with base URL
- [ ] API functions (shorten, getAnalytics, login, register)
- [ ] Token management

#### `frontend/src/utils/auth.js`
- [ ] Token storage helpers
- [ ] Auth check functions

#### `frontend/.env.example`
- [ ] Create example env file

**Action Items:**
- [ ] Create all component files
- [ ] Implement UI components
- [ ] Connect to backend API
- [ ] Test locally

### 4.2 Environment Variables (Frontend)

Create `frontend/.env` file:
```env
VITE_API_URL=http://localhost:8080
```

**Action Items:**
- [ ] Create `.env` file
- [ ] Add API URL
- [ ] Add `.env` to `.gitignore`

---

## 🐳 Phase 5: Docker Setup (Optional but Recommended)

### 5.1 Create Docker Files

#### `backend/Dockerfile`
- [ ] Multi-stage build
- [ ] Build Go binary
- [ ] Create minimal image

#### `frontend/Dockerfile`
- [ ] Build React app
- [ ] Serve with nginx

#### `docker-compose.yml`
- [ ] PostgreSQL service
- [ ] Redis service
- [ ] Backend service
- [ ] Frontend service
- [ ] Environment variables

**Action Items:**
- [ ] Create Dockerfile for backend
- [ ] Create Dockerfile for frontend
- [ ] Create docker-compose.yml
- [ ] Test locally: `docker-compose up`

---

## 🚀 Phase 6: Deployment

### 6.1 Deploy Backend to Render

**Note**: If using Render PostgreSQL and Redis, create these services first (see Phase 1.2) before deploying the backend.

**Steps:**
- [ ] Push code to GitHub
- [ ] Go to Render dashboard
- [ ] Click "New" → "Web Service"
- [ ] Connect GitHub repository
- [ ] Select repository and branch
- [ ] Configure service:
  - Name: `url-shortener-api`
  - Region: Choose closest
  - Branch: `main`
  - Root Directory: `backend`
  - Environment: `Go`
  - Build Command: `go build -o server ./cmd/server`
  - Start Command: `./server`
- [ ] Add Environment Variables:
  - `PORT`: `10000`
  - `DATABASE_URL`: (from Render PostgreSQL/Supabase/Neon - use Internal Database URL if using Render PostgreSQL)
  - `REDIS_URL`: (from Render Redis/Upstash - use Internal Redis URL if using Render Redis)
  - `JWT_SECRET`: (your secret)
  - `CORS_ORIGIN`: (will update after Vercel deploy)
- [ ] Click "Create Web Service"
- [ ] Wait for deployment
- [ ] Note your Render URL: `https://url-shortener-api.onrender.com`

**Action Items:**
- [ ] Complete Render deployment
- [ ] Test API endpoint
- [ ] Check logs for errors

### 6.2 Update CORS in Render

- [ ] Go to Render dashboard
- [ ] Edit environment variables
- [ ] Update `CORS_ORIGIN` with Vercel URL (after frontend deploy)

### 6.3 Deploy Frontend to Vercel

**Steps:**
- [ ] Push code to GitHub
- [ ] Go to Vercel dashboard
- [ ] Click "Add New" → "Project"
- [ ] Import GitHub repository
- [ ] Configure project:
  - Framework Preset: `Vite`
  - Root Directory: `frontend`
  - Build Command: `npm run build`
  - Output Directory: `dist`
- [ ] Add Environment Variable:
  - `VITE_API_URL`: `https://url-shortener-api.onrender.com`
- [ ] Click "Deploy"
- [ ] Wait for deployment
- [ ] Note your Vercel URL: `https://your-app.vercel.app`

**Action Items:**
- [ ] Complete Vercel deployment
- [ ] Test frontend
- [ ] Update CORS in Render with Vercel URL

### 6.4 Final Configuration

- [ ] Update Render CORS_ORIGIN with Vercel URL
- [ ] Test end-to-end flow:
  - [ ] Create account
  - [ ] Login
  - [ ] Shorten URL
  - [ ] Test redirect
  - [ ] View analytics

---

## 📝 Phase 7: Documentation

### 7.1 Create README.md

**Sections to include:**
- [ ] Project description
- [ ] Tech stack
- [ ] Features
- [ ] Prerequisites
- [ ] Local setup instructions
- [ ] Environment variables
- [ ] API endpoints documentation
- [ ] Deployment instructions
- [ ] Screenshots (optional)

### 7.2 Update .gitignore

```gitignore
# Backend
backend/.env
backend/server

# Frontend
frontend/.env
frontend/node_modules
frontend/dist

# General
.DS_Store
*.log
```

**Action Items:**
- [ ] Create comprehensive README
- [ ] Update .gitignore
- [ ] Add project screenshots (optional)

---

## ✅ Phase 8: Testing & Polish

### 8.1 Backend Testing

- [ ] Test all API endpoints
- [ ] Test authentication flow
- [ ] Test URL shortening
- [ ] Test redirects
- [ ] Test analytics collection
- [ ] Test error handling

### 8.2 Frontend Testing

- [ ] Test user registration
- [ ] Test login/logout
- [ ] Test URL shortening form
- [ ] Test dashboard display
- [ ] Test analytics charts
- [ ] Test responsive design

### 8.3 Integration Testing

- [ ] Test full user flow
- [ ] Test redirect functionality
- [ ] Test analytics tracking
- [ ] Test CORS configuration
- [ ] Test error scenarios

### 8.4 Performance Checks

- [ ] Check redirect speed (should be fast with Redis)
- [ ] Check dashboard load time
- [ ] Check API response times
- [ ] Optimize if needed

---

## 🎯 Phase 9: Bonus Features (Optional)

### 9.1 Additional Features

- [ ] Custom short URLs
- [ ] QR code generation
- [ ] Link expiration
- [ ] Password-protected links
- [ ] Bulk URL shortening
- [ ] Export analytics to CSV
- [ ] Email notifications
- [ ] Link preview images

### 9.2 Improvements

- [ ] Add unit tests
- [ ] Add integration tests
- [ ] Add API rate limiting
- [ ] Add request logging
- [ ] Add health check endpoint
- [ ] Add monitoring/alerting

---

## 📊 Progress Tracking

### Overall Progress
- [ ] Phase 1: Prerequisites & Account Setup
- [ ] Phase 2: Project Setup & Structure
- [ ] Phase 3: Backend Development
- [ ] Phase 4: Frontend Development
- [ ] Phase 5: Docker Setup
- [ ] Phase 6: Deployment
- [ ] Phase 7: Documentation
- [ ] Phase 8: Testing & Polish
- [ ] Phase 9: Bonus Features

---

## 🆘 Troubleshooting

### Common Issues

**Backend won't start:**
- Check PORT environment variable
- Check database connection string
- Check Redis connection string
- Review logs in Render dashboard

**Frontend can't connect to API:**
- Verify VITE_API_URL is correct
- Check CORS configuration in backend
- Verify backend is deployed and running

**Database connection errors:**
- Verify connection string format
- Check if database allows external connections
- Verify credentials

**Redis connection errors:**
- Verify Redis URL format
- Check Render/Upstash dashboard for status
- Verify region matches
- If using Render Redis, ensure you're using Internal Redis URL for services on Render

---

## 📚 Resources

### Documentation Links
- Go: https://go.dev/doc/
- Go net/http: https://pkg.go.dev/net/http
- Go encoding/json: https://pkg.go.dev/encoding/json
- Go database/sql: https://pkg.go.dev/database/sql
- PostgreSQL driver (pgx): https://github.com/jackc/pgx
- Redis client: https://github.com/redis/go-redis
- JWT: https://github.com/golang-jwt/jwt
- React: https://react.dev/
- Vite: https://vitejs.dev/
- Render: https://render.com/docs
- Vercel: https://vercel.com/docs
- Render PostgreSQL: https://render.com/docs/databases
- Render Redis: https://render.com/docs/redis
- Supabase: https://supabase.com/docs
- Upstash: https://docs.upstash.com/

### Useful Commands

**Backend:**
```bash
# Set environment variables (Windows PowerShell)
$env:PORT="8080"
$env:DATABASE_URL="your_connection_string"
$env:REDIS_URL="your_redis_url"
$env:JWT_SECRET="your_secret"
$env:CORS_ORIGIN="http://localhost:5173"

# Run locally
cd backend
go run cmd/server/main.go

# Build
go build -o server ./cmd/server

# Run tests
go test ./...
```

**Frontend:**
```bash
# Run locally
cd frontend
npm run dev

# Build
npm run build

# Preview build
npm run preview
```

---

## 🎉 Next Steps After Completion

1. Share on GitHub (make it public)
2. Add to portfolio/resume
3. Write a blog post about the experience
4. Share on LinkedIn/Twitter
5. Consider adding more features
6. Get feedback from peers

---

**Good luck with your project! 🚀**


