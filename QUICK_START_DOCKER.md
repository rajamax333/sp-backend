# 🚀 Quick Start - Docker Deployment

Get your SP Shop Backend running in Docker in 5 minutes!

---

## ⚡ Super Quick Start (Local)

```bash
# 1. Copy environment file
cp .env.docker .env

# 2. Start everything
docker-compose up -d

# 3. Check if it's running
curl http://localhost:8080/health
```

**That's it!** Your backend is running at http://localhost:8080 🎉

---

## 🌐 Deploy to Railway (Free Hosting)

### Step 1: Prepare Your Code

```bash
# Make sure all Docker files are committed
git add Dockerfile docker-compose.yml railway.json .dockerignore
git commit -m "Add Docker configuration"
git push
```

### Step 2: Deploy to Railway

1. **Go to:** https://railway.app
2. **Click:** "Start a New Project"
3. **Select:** "Deploy from GitHub repo"
4. **Choose:** Your repository
5. **Add MySQL Database:**
   - Click "New" → "Database" → "Add MySQL"
   - Railway will auto-create the database

### Step 3: Configure Environment Variables

In Railway dashboard, go to your service → "Variables" tab:

```env
PORT=8080
ENV=production
JWT_SECRET=your-super-secret-key-change-this
JWT_EXPIRY=24h
ALLOWED_ORIGINS=https://your-frontend-domain.com
```

**Database variables** (Railway auto-provides these, but map them):
- `DB_HOST` → Use Railway's MySQL host
- `DB_PORT` → Use Railway's MySQL port (usually 3306)
- `DB_USER` → Use Railway's MySQL user
- `DB_PASSWORD` → Use Railway's MySQL password
- `DB_NAME` → sp_accounts_sales
- `DB_SSLMODE` → disable

### Step 4: Deploy!

Railway will automatically deploy. Check the logs to ensure it's running.

**Your API is now live!** 🚀

Railway will give you a URL like: `https://your-app.railway.app`

---

## 🧪 Test Your Deployment

### Local Testing

```bash
# Health check
curl http://localhost:8080/health

# Create a test user
curl -X POST http://localhost:8080/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "password": "testpass123",
    "role": "user"
  }'
```

### Production Testing

Replace `localhost:8080` with your Railway URL:

```bash
# Health check
curl https://your-app.railway.app/health

# Create a test user
curl -X POST https://your-app.railway.app/api/v1/auth/signup \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "password": "testpass123",
    "role": "user"
  }'
```

---

## 🛠️ Common Commands

### Local Development

```bash
# Start services
docker-compose up -d

# Stop services
docker-compose down

# View logs
docker-compose logs -f backend

# Rebuild after code changes
docker-compose up -d --build

# Access database
docker-compose exec db mysql -u spuser -p sp_accounts_sales

# Reset everything (⚠️ deletes data)
docker-compose down -v
docker-compose up -d
```

### Railway Deployment

```bash
# Install Railway CLI (optional)
npm i -g @railway/cli

# Login
railway login

# Link to your project
railway link

# View logs
railway logs

# Run commands in production
railway run <command>
```

---

## 🔒 Security Checklist

Before going to production:

- [ ] Change `JWT_SECRET` to a random 32+ character string
- [ ] Change `DB_PASSWORD` to a strong password
- [ ] Update `ALLOWED_ORIGINS` with your actual frontend URL
- [ ] Never commit `.env` file to git
- [ ] Enable HTTPS (Railway provides this automatically)
- [ ] Review all environment variables

---

## 🐛 Troubleshooting

### "Connection refused" error

```bash
# Check if services are running
docker-compose ps

# Check logs
docker-compose logs backend
docker-compose logs db
```

### Database connection error

```bash
# Restart database
docker-compose restart db

# Check database is healthy
docker-compose exec db mysqladmin ping -h localhost -u root -p
```

### Port already in use

```bash
# Change port in .env
PORT=8081

# Restart
docker-compose down
docker-compose up -d
```

### Railway deployment fails

1. Check build logs in Railway dashboard
2. Ensure Dockerfile is in repository root
3. Verify environment variables are set
4. Check that database is created and running

---

## 📚 What's Next?

1. ✅ **Connect your frontend** - Update your frontend to use the deployed backend URL
2. ✅ **Set up CI/CD** - Railway auto-deploys on git push
3. ✅ **Monitor your app** - Use Railway's built-in monitoring
4. ✅ **Add custom domain** - Railway allows custom domains on free tier
5. ✅ **Scale up** - Upgrade Railway plan when needed

---

## 💡 Pro Tips

- **Railway auto-deploys** on every git push to main branch
- **Use Railway CLI** for easier management
- **Check logs regularly** to catch issues early
- **Set up health checks** to monitor uptime
- **Use environment variables** for all configuration

---

## 🆘 Need Help?

- 📖 Full guide: See `DOCKER_DEPLOYMENT.md`
- 🐛 Issues: Check troubleshooting section above
- 💬 Railway support: https://railway.app/help
- 📚 Docker docs: https://docs.docker.com/

---

**Happy Deploying! 🚀**

