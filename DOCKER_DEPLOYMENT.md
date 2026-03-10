# 🐳 Docker Deployment Guide

This guide covers deploying your SP Shop Backend with Docker, both locally and on free hosting platforms.

---

## 📋 Table of Contents

1. [Local Development with Docker](#local-development-with-docker)
2. [Free Hosting Options](#free-hosting-options)
3. [Production Deployment](#production-deployment)
4. [Troubleshooting](#troubleshooting)

---

## 🏠 Local Development with Docker

### Prerequisites

- Docker Desktop installed ([Download](https://www.docker.com/products/docker-desktop))
- Docker Compose (included with Docker Desktop)

### Quick Start

1. **Copy environment file:**
   ```bash
   cp .env.docker .env
   ```

2. **Edit `.env` file with your settings:**
   ```bash
   nano .env  # or use any text editor
   ```

3. **Start all services:**
   ```bash
   docker-compose up -d
   ```

4. **Check logs:**
   ```bash
   docker-compose logs -f backend
   ```

5. **Access your API:**
   - Backend: http://localhost:8080
   - Health check: http://localhost:8080/health

### Useful Commands

```bash
# Stop all services
docker-compose down

# Stop and remove volumes (⚠️ deletes database data)
docker-compose down -v

# Rebuild and restart
docker-compose up -d --build

# View logs
docker-compose logs -f

# Access database
docker-compose exec db mysql -u spuser -p sp_accounts_sales

# Access backend shell
docker-compose exec backend sh
```

---

## 🆓 Free Hosting Options

### Option 1: Railway.app (Recommended ⭐)

**Features:**
- ✅ Free tier: $5 credit/month
- ✅ MySQL database included
- ✅ Automatic deployments from GitHub
- ✅ Custom domains
- ✅ Environment variables management

**Steps:**

1. **Sign up:** https://railway.app
2. **Create new project** → "Deploy from GitHub repo"
3. **Add MySQL database:**
   - Click "New" → "Database" → "Add MySQL"
4. **Configure environment variables:**
   - Go to your service → "Variables"
   - Add all variables from `.env.docker`
   - Railway auto-provides `DATABASE_URL`, map it to your DB variables
5. **Deploy:**
   - Railway auto-detects Dockerfile
   - Deploys automatically on git push

**Railway Configuration:**

Create `railway.json` in your project root:
```json
{
  "$schema": "https://railway.app/railway.schema.json",
  "build": {
    "builder": "DOCKERFILE",
    "dockerfilePath": "Dockerfile"
  },
  "deploy": {
    "startCommand": "./main",
    "healthcheckPath": "/health",
    "healthcheckTimeout": 100,
    "restartPolicyType": "ON_FAILURE",
    "restartPolicyMaxRetries": 10
  }
}
```

---

### Option 2: Render.com

**Features:**
- ✅ Free tier available
- ✅ PostgreSQL/MySQL database
- ✅ Auto-deploy from GitHub
- ✅ SSL certificates

**Steps:**

1. **Sign up:** https://render.com
2. **Create Web Service:**
   - New → Web Service → Connect GitHub repo
   - Environment: Docker
   - Instance Type: Free
3. **Add MySQL Database:**
   - New → MySQL (or use external like PlanetScale)
4. **Set environment variables** in Render dashboard
5. **Deploy**

---

### Option 3: Fly.io

**Features:**
- ✅ Free tier: 3 VMs, 3GB storage
- ✅ Global deployment
- ✅ Built-in PostgreSQL (use MySQL via external service)

**Steps:**

1. **Install flyctl:**
   ```bash
   curl -L https://fly.io/install.sh | sh
   ```

2. **Login:**
   ```bash
   flyctl auth login
   ```

3. **Launch app:**
   ```bash
   flyctl launch
   ```

4. **Set secrets:**
   ```bash
   flyctl secrets set JWT_SECRET=your-secret
   flyctl secrets set DB_PASSWORD=your-password
   ```

5. **Deploy:**
   ```bash
   flyctl deploy
   ```

---

### Option 4: Free Database Options

If you need a separate free MySQL database:

#### PlanetScale (Recommended for MySQL)
- Free tier: 5GB storage, 1 billion row reads/month
- https://planetscale.com
- Serverless MySQL compatible with your app

#### Supabase (PostgreSQL alternative)
- Free tier: 500MB database, unlimited API requests
- https://supabase.com
- Would require changing from MySQL to PostgreSQL

#### Railway MySQL
- Included with Railway deployment
- $5 credit/month

---

## 🚀 Production Deployment

### Pre-deployment Checklist

- [ ] Change `JWT_SECRET` to a strong random value
- [ ] Change `DB_PASSWORD` to a strong password
- [ ] Update `ALLOWED_ORIGINS` with your frontend URL
- [ ] Set `ENV=production`
- [ ] Review and secure all environment variables
- [ ] Test locally with Docker first
- [ ] Backup your database

### Security Best Practices

1. **Never commit `.env` files to git**
2. **Use strong passwords** (20+ characters)
3. **Rotate secrets regularly**
4. **Enable HTTPS** (most platforms provide this free)
5. **Limit CORS origins** to your actual frontend domains
6. **Use environment variables** for all sensitive data

---

## 🔧 Troubleshooting

### Database Connection Issues

```bash
# Check if database is running
docker-compose ps

# Check database logs
docker-compose logs db

# Test database connection
docker-compose exec db mysql -u spuser -p sp_accounts_sales
```

### Backend Won't Start

```bash
# Check backend logs
docker-compose logs backend

# Rebuild without cache
docker-compose build --no-cache backend
docker-compose up -d backend
```

### Port Already in Use

```bash
# Change port in .env file
PORT=8081

# Or stop the conflicting service
lsof -ti:8080 | xargs kill -9
```

### Database Migrations

```bash
# Run migrations manually
docker-compose exec backend ./main

# Or access database and run SQL
docker-compose exec db mysql -u spuser -p sp_accounts_sales < database/migrations/your_migration.sql
```

---

## 📊 Monitoring

### Health Checks

```bash
# Check backend health
curl http://localhost:8080/health

# Check database health
docker-compose exec db mysqladmin ping -h localhost -u root -p
```

### View Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f backend
docker-compose logs -f db

# Last 100 lines
docker-compose logs --tail=100 backend
```

---

## 🎯 Next Steps

1. ✅ Test locally with `docker-compose up`
2. ✅ Choose a hosting platform (Railway recommended)
3. ✅ Set up your database
4. ✅ Configure environment variables
5. ✅ Deploy and test
6. ✅ Set up your frontend to connect to the deployed backend

---

## 📚 Additional Resources

- [Docker Documentation](https://docs.docker.com/)
- [Docker Compose Documentation](https://docs.docker.com/compose/)
- [Railway Documentation](https://docs.railway.app/)
- [Render Documentation](https://render.com/docs)
- [Fly.io Documentation](https://fly.io/docs/)

---

**Need help?** Check the troubleshooting section or create an issue in your repository.

