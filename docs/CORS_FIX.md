# 🔧 CORS Error Fix Guide

## Problem
```
Access to XMLHttpRequest at 'http://localhost:8080/api/v1/auth/login' from origin 'http://localhost:5173' 
has been blocked by CORS policy: Response to preflight request doesn't pass access control check: 
No 'Access-Control-Allow-Origin' header is present on the requested resource.
```

## What is CORS?

**CORS (Cross-Origin Resource Sharing)** is a security feature that prevents websites from making requests to a different domain than the one that served the web page.

- **Frontend:** `http://localhost:5173` (React/Vite)
- **Backend:** `http://localhost:8080` (Go API)
- **Problem:** Different ports = different origins = CORS blocks the request

---

## ✅ Solution (Already Implemented!)

Your backend already has CORS middleware! You just need to configure it properly.

### Step 1: Update `.env` File

Add this line to your `.env` file:

```env
ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000
```

**Full `.env` example:**
```env
# Server Configuration
PORT=8080
ENV=development

# Database Configuration
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=""
DB_NAME=sp_accounts_sales
DB_SSLMODE=disable

# JWT Configuration
JWT_SECRET=your-secret-key-change-this-in-production
JWT_EXPIRY=24h

# CORS Configuration
ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000
```

### Step 2: Restart Your Server

**IMPORTANT:** You must restart the server for the changes to take effect!

```bash
# Stop the current server (Ctrl+C)
# Then restart it
go run main.go
```

---

## 🧪 Test CORS is Working

### Method 1: Check Browser Console

After restarting the server, try your login again from the frontend. The CORS error should be gone!

### Method 2: Test with curl

```bash
# Test preflight request (OPTIONS)
curl -X OPTIONS http://localhost:8080/api/v1/auth/login \
  -H "Origin: http://localhost:5173" \
  -H "Access-Control-Request-Method: POST" \
  -H "Access-Control-Request-Headers: Content-Type" \
  -v
```

You should see these headers in the response:
```
Access-Control-Allow-Origin: http://localhost:5173
Access-Control-Allow-Methods: POST, OPTIONS, GET, PUT, DELETE, PATCH
Access-Control-Allow-Headers: Content-Type, ...
```

### Method 3: Test actual login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Origin: http://localhost:5173" \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"password123"}' \
  -v
```

---

## 🔒 Production Configuration

For production, **NEVER use `*`** as allowed origin. Always specify exact domains:

```env
# Development
ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000

# Production
ALLOWED_ORIGINS=https://yourdomain.com,https://www.yourdomain.com
```

---

## 📝 How CORS Middleware Works

The CORS middleware in `middleware/cors.go` does the following:

1. **Checks the Origin header** from the incoming request
2. **Compares it** against `ALLOWED_ORIGINS` from `.env`
3. **Sets CORS headers** if origin is allowed:
   - `Access-Control-Allow-Origin`
   - `Access-Control-Allow-Methods`
   - `Access-Control-Allow-Headers`
   - `Access-Control-Allow-Credentials`
4. **Handles OPTIONS requests** (preflight) automatically

---

## 🐛 Troubleshooting

### Issue 1: Still getting CORS error after restart

**Check:**
1. Did you restart the server? (Ctrl+C and `go run main.go`)
2. Is the `.env` file in the project root?
3. Is `ALLOWED_ORIGINS` spelled correctly?
4. Does the origin match exactly? (check http vs https, port number)

**Debug:**
```bash
# Check what the server loaded
grep ALLOWED_ORIGINS .env
```

### Issue 2: CORS works but still getting Network Error

This means CORS is fixed, but there's another issue:
- Is the backend server running?
- Is it on the correct port (8080)?
- Check backend logs for errors

### Issue 3: Need to allow multiple origins

Use comma-separated values:
```env
ALLOWED_ORIGINS=http://localhost:5173,http://localhost:3000,http://localhost:8080
```

### Issue 4: Allow all origins (Development ONLY!)

```env
ALLOWED_ORIGINS=*
```

⚠️ **WARNING:** Never use `*` in production!

---

## 📋 Quick Checklist

- [x] CORS middleware exists (`middleware/cors.go`)
- [x] CORS middleware is applied in routes (`routes/routes.go`)
- [ ] `.env` file has `ALLOWED_ORIGINS` configured
- [ ] Server has been restarted
- [ ] Frontend origin matches exactly (including port)

---

## 🎯 Next Steps

After fixing CORS:

1. **Test login from frontend** - Should work now!
2. **Create a user** - Use the signup endpoint
3. **Verify in database** - Run `go run cmd/check-users/main.go`

---

## 💡 Additional Tips

### For React/Vite Frontend

If you're using Vite, you can also configure a proxy in `vite.config.ts` as an alternative:

```typescript
export default defineConfig({
  server: {
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true,
      }
    }
  }
})
```

Then use `/api/v1/auth/login` instead of `http://localhost:8080/api/v1/auth/login`.

### For Production Deployment

When deploying:
1. Update `ALLOWED_ORIGINS` with your production domain
2. Set `ENV=production` in `.env`
3. Use HTTPS for both frontend and backend
4. Consider using environment-specific `.env` files

---

## ✅ Verification

After restarting the server, you should see this in the logs when a request comes in:

```
[POST] /api/v1/auth/login ::1 | Status: 200 | Duration: 15ms
```

No CORS errors in browser console! 🎉

