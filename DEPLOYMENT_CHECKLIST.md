# ✅ Deployment Checklist

Use this checklist to ensure a smooth deployment of your SP Shop Backend.

---

## 📋 Pre-Deployment Checklist

### Local Testing
- [ ] Docker is installed and running
- [ ] Copied `.env.docker` to `.env`
- [ ] Updated environment variables in `.env`
- [ ] Tested locally with `docker-compose up -d`
- [ ] Health check works: `curl http://localhost:8080/health`
- [ ] Can create a test user via API
- [ ] Database migrations run successfully
- [ ] All API endpoints tested and working

### Code Preparation
- [ ] All changes committed to git
- [ ] `.env` file is in `.gitignore` (never commit secrets!)
- [ ] Docker files added to repository:
  - [ ] `Dockerfile`
  - [ ] `docker-compose.yml`
  - [ ] `.dockerignore`
  - [ ] `railway.json` or `render.yaml`
- [ ] Code pushed to GitHub

### Security Review
- [ ] Changed `JWT_SECRET` from default value
- [ ] Changed `DB_PASSWORD` from default value
- [ ] Reviewed all environment variables
- [ ] No secrets in code or git history
- [ ] CORS origins configured correctly
- [ ] Using strong passwords (20+ characters)

---

## 🚀 Deployment Steps

### Option A: Railway.app (Recommended)

- [ ] **Step 1:** Sign up at https://railway.app
- [ ] **Step 2:** Create new project from GitHub repo
- [ ] **Step 3:** Add MySQL database
  - [ ] Click "New" → "Database" → "Add MySQL"
  - [ ] Note the database credentials
- [ ] **Step 4:** Configure environment variables:
  - [ ] `PORT=8080`
  - [ ] `ENV=production`
  - [ ] `JWT_SECRET=<your-secret>`
  - [ ] `JWT_EXPIRY=24h`
  - [ ] `ALLOWED_ORIGINS=<your-frontend-url>`
  - [ ] Database variables (auto-provided by Railway)
- [ ] **Step 5:** Deploy
  - [ ] Railway auto-deploys from Dockerfile
  - [ ] Wait for build to complete
- [ ] **Step 6:** Test deployment
  - [ ] Health check: `https://your-app.railway.app/health`
  - [ ] Create test user
  - [ ] Test login

### Option B: Render.com

- [ ] **Step 1:** Sign up at https://render.com
- [ ] **Step 2:** Create Web Service from GitHub
- [ ] **Step 3:** Configure:
  - [ ] Environment: Docker
  - [ ] Instance Type: Free
- [ ] **Step 4:** Add database (PostgreSQL or external MySQL)
- [ ] **Step 5:** Set environment variables
- [ ] **Step 6:** Deploy and test

### Option C: Fly.io

- [ ] **Step 1:** Install flyctl
- [ ] **Step 2:** Login: `flyctl auth login`
- [ ] **Step 3:** Launch: `flyctl launch`
- [ ] **Step 4:** Set up external MySQL (PlanetScale)
- [ ] **Step 5:** Set secrets: `flyctl secrets set KEY=value`
- [ ] **Step 6:** Deploy: `flyctl deploy`
- [ ] **Step 7:** Test deployment

---

## 🧪 Post-Deployment Testing

### API Testing
- [ ] Health endpoint works
- [ ] User signup works
- [ ] User login works
- [ ] JWT authentication works
- [ ] All CRUD operations work
- [ ] CORS configured correctly
- [ ] Error handling works

### Database Testing
- [ ] Database connection successful
- [ ] Migrations ran successfully
- [ ] Can create records
- [ ] Can read records
- [ ] Can update records
- [ ] Can delete records
- [ ] Foreign keys working

### Performance Testing
- [ ] Response times acceptable
- [ ] No memory leaks
- [ ] Database queries optimized
- [ ] Health checks passing

---

## 🔒 Security Verification

- [ ] HTTPS enabled (automatic on Railway/Render)
- [ ] Environment variables not exposed
- [ ] Database not publicly accessible
- [ ] CORS properly configured
- [ ] JWT secret is strong and unique
- [ ] Passwords hashed (bcrypt)
- [ ] No sensitive data in logs
- [ ] Rate limiting considered (if needed)

---

## 📊 Monitoring Setup

- [ ] Health checks configured
- [ ] Logging enabled
- [ ] Error tracking set up
- [ ] Uptime monitoring (optional)
- [ ] Database backup strategy (if needed)

---

## 🎯 Frontend Integration

- [ ] Frontend updated with production API URL
- [ ] CORS origins include frontend domain
- [ ] API calls tested from frontend
- [ ] Authentication flow works
- [ ] Error handling works
- [ ] Loading states implemented

---

## 📝 Documentation

- [ ] API documentation updated
- [ ] Environment variables documented
- [ ] Deployment process documented
- [ ] Team members have access
- [ ] Credentials stored securely (password manager)

---

## 🚨 Rollback Plan

In case something goes wrong:

- [ ] Know how to rollback deployment
- [ ] Have database backup (if needed)
- [ ] Can quickly revert to previous version
- [ ] Team knows emergency procedures

### Railway Rollback
```bash
# In Railway dashboard:
# Deployments → Select previous deployment → Redeploy
```

### Docker Rollback
```bash
# Locally:
git revert HEAD
git push
# Railway auto-deploys the reverted version
```

---

## ✅ Final Verification

- [ ] All endpoints working
- [ ] Frontend connected successfully
- [ ] Users can sign up and login
- [ ] Data persists correctly
- [ ] No errors in logs
- [ ] Performance acceptable
- [ ] Team notified of deployment
- [ ] Documentation updated

---

## 🎉 Success Criteria

Your deployment is successful when:

✅ Health check returns 200 OK  
✅ Users can sign up and login  
✅ Frontend can communicate with backend  
✅ Data persists in database  
✅ No critical errors in logs  
✅ HTTPS working  
✅ CORS configured correctly  

---

## 📞 Support Resources

- **Railway:** https://railway.app/help
- **Render:** https://render.com/docs
- **Fly.io:** https://fly.io/docs
- **Docker:** https://docs.docker.com/

---

**Congratulations on your deployment! 🚀**

